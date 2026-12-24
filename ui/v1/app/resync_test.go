package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// reconnect drops the event socket and delivers the events that follow, up to
// the reconnect notice.
func (h *harness) reconnect() {
	h.t.Helper()
	h.reconnectAfter(func() {})
}

func statusReads(h *harness) (n int) {
	for _, r := range h.daemon.Requests() {
		if r.Path == "/status" {
			n++
		}
	}
	return n
}

func TestReconnectReadsStatusOnce(t *testing.T) {
	h, c := playingHarness(t)
	h.daemon.SetPlayerStatus(models.Status{Paused: true, Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "Test Song", Position: 90000, Duration: 200000,
	}})
	h.daemon.Reset()
	h.reconnect()
	if n := statusReads(h); n != 1 {
		t.Fatalf("/status read %d times, want 1", n)
	}
	h.wantPosition(90000)
	h.frame(c, time.Second) // paused, as the daemon said
	h.wantPosition(90000)

	// A track change lost in the gap, and playing again.
	h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{
		URI: "spotify:track:two", Name: "Next Song", ArtistNames: []string{"Other Artist"}, Position: 3000, Duration: 100000,
	}})
	h.reconnect()
	h.frame(c, time.Second)
	h.wantPosition(4000)
	if v := h.View(); !strings.Contains(v, "Next Song") {
		t.Fatalf("new track not shown:\n%s", v)
	}
}

// A song at 40 s, a reconnect whose status reads fail, and a full screen that
// goes on counting.
func failedResync(t *testing.T, code int) (*harness, *fakeClock) {
	t.Helper()
	h, c := playingHarness(t)
	h.frame(c, 10*time.Second)
	h.listen(c, 0)
	h.frame(c, 30*time.Second)
	h.daemon.Reset()
	h.daemon.SetStatus("/status", code)
	h.reconnect()
	return h, c
}

// pass lets d go by with both tickers running.
func (h *harness) pass(c *fakeClock, d time.Duration) {
	h.t.Helper()
	for range int(d / time.Second) {
		h.frame(c, time.Second)
		h.listen(c, 0)
	}
}

func (h *harness) savedPosition() int {
	h.t.Helper()
	h.m.session.Save(false)
	return savedSession(h.t).PositionMs
}

func TestReconnectRetriesAFailedStatusRead(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.daemon.Reset()
	h.daemon.SetPlayerStatus(oneStatus("", 90000))
	h.pass(c, resyncPause)
	if n := statusReads(h); n != 1 {
		t.Fatalf("/status read %d times after the pause, want 1", n)
	}
	h.wantPosition(90000)
	h.pass(c, time.Minute)
	if n := statusReads(h); n != 1 {
		t.Fatalf("/status read again after it succeeded: %d", n)
	}
	if got := h.savedPosition(); got != 150000 {
		t.Fatalf("saved position = %d, want 150000", got)
	}
}

func TestReconnectGivesUpAndRestartsTheClocks(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.pass(c, (resyncTries-1)*resyncPause)
	if n := statusReads(h); n != resyncTries {
		t.Fatalf("/status read %d times, want %d", n, resyncTries)
	}
	before, _ := h.m.history.Listened()
	if before.Listened != 40*time.Second {
		t.Fatalf("listened = %s, want the 40 s before the drop", before.Listened)
	}
	h.pass(c, 100*time.Second)
	if n := statusReads(h); n != resyncTries {
		t.Fatalf("/status read %d times after giving up", n)
	}
	after, _ := h.m.history.Listened()
	if got := after.Listened - before.Listened; got != 100*time.Second {
		t.Fatalf("listened after giving up = %s, want 100s", got)
	}
	if got, want := h.savedPosition(), h.m.songInfo.Position; got != want || want < 140000 {
		t.Fatalf("saved position = %d, shown %d", got, want)
	}
}

func TestReconnectGivingUpLeavesPausedClocksStopped(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, 10*time.Second)
	h.Send(playPauseOkMsg{playing: false})
	h.daemon.SetStatus("/status", http.StatusBadRequest)
	h.reconnect()
	h.pass(c, time.Minute)
	if got := h.savedPosition(); got != 10000 {
		t.Fatalf("saved position = %d, want 10000", got)
	}
}

// No session means nothing plays, whatever the screen still says.
func TestReconnectWithNoSessionDoesNotRestartTheClocks(t *testing.T) {
	h, c := failedResync(t, http.StatusNoContent)
	h.pass(c, time.Minute)
	if n := statusReads(h); n != resyncTries {
		t.Fatalf("/status read %d times, want %d", n, resyncTries)
	}
	if got := h.savedPosition(); got != 40000 {
		t.Fatalf("saved position = %d, want 40000", got)
	}
}

// The play-state events do not name the track, so the reads go on.
func TestPlayerStateEventKeepsTheStatusRetries(t *testing.T) {
	for name, ev := range map[string]models.PlayerEvent{"playing": playingEvent, "paused": pausedEvent} {
		t.Run(name, func(t *testing.T) {
			h, c := failedResync(t, http.StatusBadRequest)
			h.daemon.Reset()
			h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{
				URI: "spotify:track:two", Name: "Next Song", Position: 5000, Duration: 100000,
			}})
			h.Emit(ev)
			h.pass(c, resyncPause)
			if n := statusReads(h); n != 1 {
				t.Fatalf("/status read %d times, want 1", n)
			}
			if v := h.View(); !strings.Contains(v, "Next Song") {
				t.Fatalf("new track not shown:\n%s", v)
			}
		})
	}
}

func TestMetadataAndPlayingEventsEndTheStatusRetries(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:two", 0))
	h.Emit(playingEvent)
	h.pass(c, time.Minute)
	if n := statusReads(h); n != 0 {
		t.Fatalf("/status read %d times", n)
	}
}

// The daemon can send metadata again in the middle of a song, with no playing
// event after it. The clocks still need to be started.
func TestMetadataEventAloneKeepsTheStatusRetries(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.Emit(metaAt("spotify:track:one", 60000))
	h.pass(c, time.Minute)
	if n := statusReads(h); n != resyncTries {
		t.Fatalf("/status read %d times, want %d", n, resyncTries)
	}
}

func TestPlayStateEventCancelsOnlyTheClockRestart(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.Emit(pausedEvent)
	h.pass(c, time.Minute)
	if n := statusReads(h); n != resyncTries {
		t.Fatalf("/status read %d times, want %d", n, resyncTries)
	}
	if got := h.savedPosition(); got != 40000 {
		t.Fatalf("saved position = %d, want 40000", got)
	}
}

func (h *harness) resync() *resyncFeature {
	h.t.Helper()
	for _, f := range h.m.features {
		if r, ok := f.(*resyncFeature); ok {
			return r
		}
	}
	h.t.Fatal("no resync feature")
	return nil
}

// answer is a read started now, delivered after what h does next.
func (h *harness) answerAfter(st models.Status, event models.PlayerEvent) {
	h.t.Helper()
	r := h.resync()
	msg := resyncMsg{gen: r.gen, meta: r.meta, state: r.state, status: &st}
	h.Emit(event)
	h.Send(msg)
}

func TestAnswerOlderThanAMetadataEventIsDropped(t *testing.T) {
	h, _ := playingHarness(t)
	st := models.Status{Track: &models.StatusTrack{URI: "spotify:track:one", Name: "Test Song", Position: 150000, Duration: 200000}}
	h.answerAfter(st, metaAt("spotify:track:two", 0))
	if h.m.songInfo.URI != "spotify:track:two" {
		t.Fatalf("track = %s", h.m.songInfo.URI)
	}
	h.wantPosition(0)
}

func TestAnswerOlderThanAPlayStateEventKeepsTheNewState(t *testing.T) {
	h, _ := playingHarness(t)
	st := models.Status{Paused: true, Track: &models.StatusTrack{URI: "spotify:track:one", Name: "Test Song", Position: 90000, Duration: 200000}}
	h.answerAfter(st, playingEvent)
	h.wantPosition(90000)
	if !h.m.playing {
		t.Fatal("the older answer paused the player")
	}
}

func TestReconnectGivingUpWithNoSessionStopsTheScreen(t *testing.T) {
	h, c := failedResync(t, http.StatusNoContent)
	h.pass(c, time.Minute)
	if h.m.playing {
		t.Fatal("still playing with no session")
	}
	h.Emit(playingEvent)
	if !h.m.playing {
		t.Fatal("a later event did not set playing")
	}
}

func TestDisconnectEndsTheStatusRetries(t *testing.T) {
	h, c := failedResync(t, http.StatusBadRequest)
	h.daemon.Reset()
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeDisconnected}})
	h.pass(c, time.Minute)
	if n := statusReads(h); n != 0 {
		t.Fatalf("/status read %d times", n)
	}
	if got := h.savedPosition(); got != 40000 {
		t.Fatalf("saved position = %d, want 40000", got)
	}
}

func TestOlderReconnectAnswerIsDropped(t *testing.T) {
	h, _ := playingHarness(t)
	h.daemon.SetPlayerStatus(oneStatus("", 1000))
	h.reconnect()
	st := oneStatus("", 150000)
	for _, f := range h.m.features {
		if r, ok := f.(*resyncFeature); ok {
			h.Send(resyncMsg{gen: r.gen - 1, status: &st})
		}
	}
	h.wantPosition(1000)
}
