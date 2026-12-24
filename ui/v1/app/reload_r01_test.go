package app

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// lostSession reports a lost session and returns the reload's cmd, not yet run.
func lostSession(h *harness) func() {
	h.t.Helper()
	_, cmd := h.m.Update(playerEventMsg{event: playbackError("session", "network", "lost the session")})
	return func() { h.run(cmd) }
}

// The settings come back even when the track load is dropped while the reload
// still waits for the daemon.
func TestDroppedLoadStillRestoresSettings(t *testing.T) {
	for name, drop := range map[string]func(*harness){
		"user play":  func(h *harness) { playRequest(h) },
		"queue skip": func(h *harness) { h.m.reload.cancelInFlight(h.m) },
		"metadata":   func(h *harness) { h.Emit(metaAt("spotify:track:two", 0)) },
	} {
		t.Run(name, func(t *testing.T) {
			h := restoredHarness(t)
			h.daemon.Reset()
			reload := lostSession(h)
			drop(h)
			reload()
			got := playerRequests(h.daemon.Requests())
			for _, want := range []string{restoreOutput, restoreRepeat} {
				if !slices.Contains(got, want) {
					t.Fatalf("requests = %v, lack %s", got, want)
				}
			}
			if playRequests(h) != 0 {
				t.Fatalf("the dropped track loaded: %v", got)
			}
			if h.m.reload.job != nil {
				t.Fatal("the reload stays in flight")
			}
		})
	}
}

// The daemon dies with a play request unanswered: the reload waits out the
// request's window, then loads the last track.
func TestReloadRetriesAfterThePickWindow(t *testing.T) {
	h, c := reloadHarness(t)
	playRequest(h)()
	lostDaemon(h)
	h.reconnect()
	wantNoPlayerRequests(t, h)
	c.t = c.t.Add(pickTimeout + time.Second)
	h.Send(ticker.TickMsg{})
	assertRequests(t, "after the window", playerRequests(h.daemon.Requests()), []string{reloadPlay})
	h.daemon.Reset()
	c.t = c.t.Add(time.Second)
	h.Send(ticker.TickMsg{})
	wantNoPlayerRequests(t, h)
}

// A restarted daemon has shuffle off; with no track load to carry it back the
// app must not show it on.
func TestRestartWithoutReloadShowsShuffleOff(t *testing.T) {
	t.Run("resume off", func(t *testing.T) {
		cfg := utils.GetConfig()
		cfg.Session.Resume = false
		t.Cleanup(utils.SetConfig(cfg))
		h, _ := reloadHarness(t)
		h.Key("s")
		lostDaemon(h)
		h.reconnect()
		if h.m.player.Shuffled() {
			t.Fatal("shuffle still shown on")
		}
	})
	t.Run("pick lands on the restarted daemon", func(t *testing.T) {
		h, _ := reloadHarness(t)
		h.Key("s")
		playRequest(h)()
		lostDaemon(h)
		h.reconnect()
		h.Emit(metaAt("spotify:track:two", 0))
		if h.m.player.Shuffled() {
			t.Fatal("shuffle still shown on")
		}
	})
}

// A session lost while a reload is in flight starts a new one.
func TestSessionLostDuringReloadReloadsAgain(t *testing.T) {
	h, _ := reloadHarness(t)
	lostDaemon(h)
	h.reconnect()
	h.daemon.Reset()
	h.daemon.SetStatus("/", http.StatusServiceUnavailable)
	time.AfterFunc(300*time.Millisecond, func() { h.daemon.ClearStatus("/") })
	h.Emit(playbackError("session", "network", "lost the session"))
	assertRequests(t, "second reload", playerRequests(h.daemon.Requests()), []string{reloadPlay})
}
