package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/history"
)

const (
	playedAlbum   = "spotify:album:alb1"
	playedStation = "spotify:station:playlist:pl01"
)

// playSong records one play of the track in ctx.
func (h *harness) playSong(c *fakeClock, id, name, ctx string) {
	h.t.Helper()
	h.Emit(trackMeta("spotify:track:"+id, name, ctx))
	h.Emit(playingEvent)
	h.listen(c, 31*time.Second)
}

// playedHarness has "Alpha" heard twice, with an autoplayed "Bravo" between,
// and the library open on Played (newest first: Alpha, Bravo, Alpha).
func playedHarness(t *testing.T, w, ht int) (*harness, *fakeClock) {
	t.Helper()
	h := newHarness(t, w, ht)
	c := useFakeClock(t, h)
	h.playSong(c, "a", "Alpha", playedAlbum)
	h.playSong(c, "b", "Bravo", playedStation)
	h.playSong(c, "a", "Alpha", playedAlbum)
	h.openRecent()
	h.Key("R")
	h.Key("R")
	return h, c
}

func selectedKey(t *testing.T, h *harness) string {
	t.Helper()
	e, _, ok := h.m.mediaCenter.Selection()
	if !ok || e.Key == "" {
		t.Fatalf("no Played row selected: %+v\n%s", e, h.View())
	}
	return e.Key
}

func TestRecentViewCycle(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	h.playSong(c, "a", "Alpha", playedAlbum)
	h.openRecent()
	for _, want := range []string{"Recent contexts", "Played", "Recent tracks", "Recent contexts"} {
		h.Key("R")
		if v := h.View(); !strings.Contains(v, want) {
			t.Fatalf("want %q:\n%s", want, v)
		}
	}
}

func TestPlayedKeepsRepeatsAndMarksAutoplay(t *testing.T) {
	for _, tc := range []struct {
		golden string
		w, h   int
		full   bool
	}{
		{"recent_played_80x24", 80, 24, false},
		{"recent_played_120x40", 120, 40, false},
		{"recent_played_full_120x40", 120, 40, true},
	} {
		h, c := playedHarness(t, tc.w, tc.h)
		if tc.full {
			h.Key("P")
		}
		h.listen(c, noticeDuration)
		v := h.View()
		if !tc.full && tc.h == 40 {
			assertOrder(t, v, "Played", "  Alpha", "~ Bravo", "  Alpha")
		}
		if !strings.Contains(v, "~ Bravo") || strings.Contains(v, "~ Alpha") {
			t.Fatalf("marks wrong:\n%s", v)
		}
		assertGolden(t, tc.golden, v)
	}
}

// The same track twice: a new play must not move the cursor to the other copy.
func TestPlayedCursorStaysOnItsCopy(t *testing.T) {
	h, c := playedHarness(t, 120, 40)
	h.Key("down")
	h.Key("down") // the older Alpha
	key := selectedKey(t, h)
	h.playSong(c, "c", "Charlie", "")
	if got := selectedKey(t, h); got != key {
		t.Fatalf("cursor moved from %q to %q:\n%s", key, got, h.View())
	}
	assertOrder(t, h.View(), "Charlie", "Alpha", "Bravo", "Alpha")
}

func TestPlayedFilterKeepsTheCopy(t *testing.T) {
	h, c := playedHarness(t, 120, 40)
	h.Key("down")
	h.Key("down")
	older := selectedKey(t, h)

	h.Key("f") // opening and closing a filter leaves the cursor on the same copy
	h.Key("esc")
	if got := selectedKey(t, h); got != older {
		t.Fatalf("esc on empty filter moved to %q, want %q", got, older)
	}

	h.Key("f")
	for _, r := range "alpha" {
		h.Key(string(r))
	}
	h.Key("down") // the older of the two matches
	if got := selectedKey(t, h); got != older {
		t.Fatalf("filtered cursor on %q, want %q", got, older)
	}
	h.playSong(c, "c", "Charlie", "")
	if got := selectedKey(t, h); got != older {
		t.Fatalf("a play under a filter moved the cursor to %q, want %q:\n%s", got, older, h.View())
	}
	h.Key("esc")
	if got := selectedKey(t, h); got != older {
		t.Fatalf("clearing the filter moved the cursor to %q, want %q:\n%s", got, older, h.View())
	}
}

// The "~" mark is decoration: the filter does not match it.
func TestPlayedFilterIgnoresMark(t *testing.T) {
	h, _ := playedHarness(t, 120, 40)
	h.Key("f")
	h.Key("~")
	if v := h.View(); strings.Contains(v, "Bravo") {
		t.Fatalf("filter matched the mark:\n%s", v)
	}
}

func TestPlayedDroppedRowFallsBackToIndex(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	tr, err := history.New(true, 3, c.now)
	if err != nil {
		t.Fatal(err)
	}
	h.m.history = tr
	for _, n := range []string{"one", "two", "three"} {
		h.playSong(c, n, "Song "+n, "")
	}
	h.openRecent()
	h.Key("R")
	h.Key("R")
	h.Key("down")
	h.Key("down") // "Song one", about to fall off the log
	h.playSong(c, "four", "Song four", "")
	if e, _, _ := h.m.mediaCenter.Selection(); e.ID != "spotify:track:two" {
		t.Fatalf("selected %+v, want Song two at the old index", e)
	}
}

func TestPlayedEnter(t *testing.T) {
	h, _ := playedHarness(t, 120, 40)
	h.daemon.Reset()
	h.Key("down")
	h.Key("enter") // autoplayed: no context, plays alone
	h.Key("P")
	h.Key("up")
	h.Key("enter")
	assertPlayBodies(t, h, [][2]string{
		{"spotify:track:b", ""},
		{playedAlbum, "spotify:track:a"},
	})
}

func TestPlayedQueueAndLike(t *testing.T) {
	h, _ := playedHarness(t, 120, 40)
	h.Key("down") // Bravo
	h.daemon.Reset()
	h.Key("a")
	reqs := queueReqs(h, "/player/add_to_queue")
	if len(reqs) != 1 || reqs[0].Body["uri"] != "spotify:track:b" {
		t.Fatalf("add_to_queue = %+v", reqs)
	}
	if v := h.View(); !strings.Contains(v, "Queued: Bravo") || strings.Contains(v, "Queued: ~") {
		t.Fatalf("queue notice:\n%s", v)
	}
	h.Key("L")
	if !h.daemon.IsLiked("spotify:track:b") {
		t.Fatal("not liked")
	}
}

func TestPlayedPlusAddsOneSong(t *testing.T) {
	h, _ := playedHarness(t, 120, 40)
	h.daemon.SetPlaylists(testPlaylists())
	h.Key("down") // Bravo
	h.Key("+")
	h.Key("enter")
	if got := h.daemon.PlaylistTracks(plMine); !slices.Equal(got, []string{"spotify:track:b"}) {
		t.Fatalf("playlist tracks = %v", got)
	}
}
