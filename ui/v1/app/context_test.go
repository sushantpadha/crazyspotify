package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/session"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// The fake daemon, like the real one, names the context in will_play only.

func TestContextFromWillPlayReachesHistoryRecentSessionAndQueue(t *testing.T) {
	const alb = "spotify:album:alb1"
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c2", "Context Two", "context")})

	h.Emit(trackMeta("spotify:track:one", "First Song", alb))
	h.Emit(playingIn(alb))
	h.listen(clk, 30*time.Second)

	if got := h.m.history.Tracks(); len(got) != 1 || got[0].ContextURI != alb || got[0].ContextName != "Some Album" {
		t.Fatalf("history = %+v, want one entry in %s", got, alb)
	}
	if got := h.m.history.Contexts(); len(got) != 1 || got[0].URI != alb {
		t.Fatalf("recent contexts = %+v, want %s", got, alb)
	}
	want := session.Snapshot{URI: "spotify:track:one", ContextURI: alb, PositionMs: 30000}
	if got := savedSession(t); got != want {
		t.Fatalf("session = %+v, want %+v", got, want)
	}
	h.Key("Q")
	if v := h.View(); !strings.Contains(v, "Up next from Some Album") {
		t.Fatalf("queue header without the context:\n%s", v)
	}
}

func TestStationContextIsNotKeptAndDoesNotLeak(t *testing.T) {
	const (
		station  = "spotify:station:playlist:pl1"
		playlist = "spotify:playlist:pl1"
	)
	h := newHarness(t, 120, 40)
	clk := useFakeClock(t, h)
	h.daemon.SetQueue([]models.QueueTrack{qt("spotify:track:c2", "Context Two", "context")})

	play := func(uri, ctx string, want string) {
		t.Helper()
		h.Emit(trackMeta(uri, uri, ctx))
		h.Emit(playingIn(ctx))
		h.listen(clk, 30*time.Second)
		if e := h.m.history.Tracks()[0]; e.URI != uri || e.ContextURI != want {
			t.Fatalf("history[0] = %+v, want %s with context %q", e, uri, want)
		}
		if got := savedSession(t); got.URI != uri || got.ContextURI != want {
			t.Fatalf("session = %+v, want %s with context %q", got, uri, want)
		}
	}
	play("spotify:track:a", station, "")
	h.Key("Q")
	if v := h.View(); !strings.Contains(v, "Up next from context") {
		t.Fatalf("station named as a context:\n%s", v)
	}
	h.Key("esc")
	play("spotify:track:b", playlist, playlist)
	play("spotify:track:c", "", "") // no context: the playlist must not carry over
	if got := h.m.history.Contexts(); len(got) != 1 || got[0].URI != playlist {
		t.Fatalf("recent contexts = %+v, want only %s", got, playlist)
	}
}
