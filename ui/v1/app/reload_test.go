package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

const reloadPlay = `/player/play {"uri":"spotify:track:one","skip_to_uri":"","paused":true}`

// reloadHarness has track one playing for 20 s.
func reloadHarness(t *testing.T) (*harness, *fakeClock) {
	t.Helper()
	h, c := playingHarness(t)
	h.frame(c, 20*time.Second)
	h.wantPosition(20000)
	return h, c
}

// loaded is what the restarted daemon sends once the reloaded track is up.
func (h *harness) loaded() {
	h.t.Helper()
	h.Emit(metaAt("spotify:track:one", 0))
	h.Emit(models.PlayerEvent{Type: models.EventTypePaused})
}

func wantReloaded(t *testing.T, h *harness) {
	t.Helper()
	assertRequests(t, "requests before the track loads", playerRequests(h.daemon.Requests()), []string{reloadPlay})
	h.daemon.Reset()
	h.loaded()
	assertRequests(t, "requests after the track loads", playerRequests(h.daemon.Requests()), []string{
		`/player/seek {"position":20000,"relative":false}`,
	})
	h.Emit(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{
		URI: "spotify:track:one", Position: 20000, Duration: 200000,
	}})
}

// p continues the reloaded track and starts the timer.
func wantPlayContinues(t *testing.T, h *harness, c *fakeClock) {
	t.Helper()
	h.frame(c, 5*time.Second) // paused: no movement
	h.wantPosition(20000)
	h.daemon.Reset()
	h.Key("p")
	if !h.m.playing {
		t.Fatal("p did not continue the reloaded track")
	}
	assertRequests(t, "p", playerRequests(h.daemon.Requests()), []string{"/player/playpause "})
}

func TestRestartedDaemonReloadsLastTrackPaused(t *testing.T) {
	for name, set := range map[string]func(*harness){
		"no session": func(h *harness) { h.daemon.SetStatus("/status", http.StatusNoContent) },
		"no track":   func(h *harness) { h.daemon.SetPlayerStatus(models.Status{Stopped: true}) },
	} {
		t.Run(name, func(t *testing.T) {
			h, c := reloadHarness(t)
			set(h)
			h.daemon.Reset()
			h.reconnect()
			h.wantPosition(20000)
			if h.m.playing {
				t.Fatal("still counting after the daemon lost its track")
			}
			wantReloaded(t, h)
			if v := h.View(); !strings.Contains(v, "Test Song") {
				t.Fatalf("the song left the screen:\n%s", v)
			}
			// the daemon does not play by itself
			h.daemon.SetStatus("/status", 0)
			wantPlayContinues(t, h, c)
		})
	}
}

func TestRestartedDaemonRestoresShuffle(t *testing.T) {
	h, _ := reloadHarness(t)
	h.Key("s")
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	h.loaded()
	assertRequests(t, "requests", playerRequests(h.daemon.Requests()), []string{
		reloadPlay,
		`/player/seek {"position":20000,"relative":false}`,
		`/player/shuffle_context {"shuffle_context":true}`,
	})
}

func TestReconnectGapKeepingTheTrackReloadsNothing(t *testing.T) {
	h, c := reloadHarness(t)
	h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "Test Song", Position: 20000, Duration: 200000,
	}})
	h.daemon.Reset()
	h.reconnect()
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("a connection gap sent %v", got)
	}
	if !h.m.playing {
		t.Fatal("the gap stopped the song")
	}
	h.frame(c, time.Second)
	h.wantPosition(21000)
}

func TestRestartedDaemonWithResumeOffReloadsNothing(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Session.Resume = false
	t.Cleanup(utils.SetConfig(cfg))

	h, c := reloadHarness(t)
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("resume off still sent %v", got)
	}
	h.Key("p") // nothing is loaded: no timer
	if h.m.playing {
		t.Fatal("p started the timer with nothing loaded")
	}
	h.frame(c, 10*time.Second)
	h.wantPosition(20000)
}

func TestSongStartedBeforeTheReloadWins(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:other", 0))
	h.Emit(trackMeta("spotify:track:one", "First Song", ""))
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("seek sent over the user's own song: %v", got)
	}
}

// A second crash before the first reload's track has loaded reloads again.
func TestRepeatedRestartsReloadEachTime(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	h.daemon.Reset()
	h.reconnect() // no metadata event came: the daemon died again
	assertRequests(t, "second reload", playerRequests(h.daemon.Requests()), []string{reloadPlay})
	h.daemon.Reset()
	h.loaded()
	assertRequests(t, "seek", playerRequests(h.daemon.Requests()), []string{
		`/player/seek {"position":20000,"relative":false}`,
	})
}

func TestCrashScreenRestartReloadsLastTrackPaused(t *testing.T) {
	h, c := reloadHarness(t)
	h.daemon.Reset()
	h.Send(crashMsg())
	h.wantPosition(20000)
	if h.m.playing {
		t.Fatal("still counting on the crash screen")
	}
	h.Key("r")
	wantReloaded(t, h)
	wantPlayContinues(t, h, c)
}

func TestCrashScreenRestartWithResumeOffReloadsNothing(t *testing.T) {
	cfg := utils.GetConfig()
	cfg.Session.Resume = false
	t.Cleanup(utils.SetConfig(cfg))

	h, _ := reloadHarness(t)
	h.daemon.Reset()
	h.Send(crashMsg())
	h.Key("r")
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("resume off still sent %v", got)
	}
	h.Key("p")
	if h.m.playing {
		t.Fatal("p started the timer with nothing loaded")
	}
}

// Both routes meet when the crash screen's restart is followed by the socket's
// reconnect: one load, not two.
func TestCrashScreenRestartAndReconnectLoadOnce(t *testing.T) {
	h, _ := reloadHarness(t)
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeDisconnected}})
	h.Send(crashMsg())
	h.Key("r")
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeReconnected}})
	var plays int
	for _, r := range playerRequests(h.daemon.Requests()) {
		if strings.HasPrefix(r, "/player/play ") {
			plays++
		}
	}
	if plays != 1 {
		t.Fatalf("%d loads, want 1", plays)
	}
}
