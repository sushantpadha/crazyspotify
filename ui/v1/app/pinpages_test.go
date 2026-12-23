package app

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/ticker"
)

const resolvePath = "/resolver/tracks"

func pinURIs(n int) []string {
	uris := make([]string, n)
	for i := range uris {
		uris[i] = fmt.Sprintf("spotify:track:n%03d", i)
	}
	return uris
}

// longPin pins a playlist of n songs, named by their URIs, in the focused
// right column of the full-screen view.
func longPin(t *testing.T, n int) *harness {
	t.Helper()
	h := newHarnessWith(t, t.TempDir(), 160, 48, func(h *harness) {
		wsDaemon(h)
		h.daemon.SetPlaylistTracks(pl01, pinURIs(n)...)
	})
	h.keys("P", "t", "P", "tab")
	if !h.m.mediaCenter.RightFocused() {
		t.Fatal("pinned column not focused")
	}
	return h
}

// pages are the "offset+limit" of the pin's requests since the last Reset.
func pages(h *harness) (out []string) {
	for _, r := range requests(h, resolvePath) {
		out = append(out, r.Query.Get("offset")+"+"+r.Query.Get("limit"))
	}
	return out
}

func wantPages(t *testing.T, h *harness, want ...string) {
	t.Helper()
	if got := pages(h); !slices.Equal(got, want) {
		t.Fatalf("pages = %v, want %v", got, want)
	}
}

func cursor(t *testing.T, h *harness) (string, int) {
	t.Helper()
	e, _, ok := h.m.mediaCenter.Selection()
	if !ok {
		t.Fatal("no selected row")
	}
	return e.ID, e.Pos
}

func wantCursor(t *testing.T, h *harness, i int) {
	t.Helper()
	if uri, pos := cursor(t, h); uri != pinURIs(i + 1)[i] || pos != i {
		t.Fatalf("cursor on %s at %d, want row %d", uri, pos, i)
	}
}

func downTo(t *testing.T, h *harness, i int) {
	t.Helper()
	for _, pos := cursor(t, h); pos < i; _, pos = cursor(t, h) {
		h.Key("j")
		if _, now := cursor(t, h); now == pos {
			t.Fatalf("stuck at row %d", pos)
		}
	}
}

// press sends a key and returns its cmd without running it.
func press(h *harness, k rune) tea.Cmd {
	_, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: k, Text: string(k)}))
	return cmd
}

func TestPinnedPagesLoadInOrder(t *testing.T) {
	h := longPin(t, 250)
	wantPages(t, h, "0+100")
	h.daemon.Reset()
	downTo(t, h, 79)
	wantPages(t, h)
	h.Key("j") // row 80 of 100: near the end
	wantPages(t, h, "100+100")
	wantCursor(t, h, 80)

	// appending moves neither the cursor nor what is on screen
	h.daemon.Reset()
	downTo(t, h, 179)
	cmd := press(h, 'j')
	before := h.View()
	h.run(cmd)
	wantPages(t, h, "200+100")
	wantCursor(t, h, 180)
	if after := h.View(); after != before {
		t.Fatalf("view changed:\n%s\n%s", before, after)
	}

	h.daemon.Reset()
	downTo(t, h, 249) // no gap or duplicate: every row is where its number says
	wantCursor(t, h, 249)
	wantPages(t, h)
	h.Key("j") // everything loaded: wraps as before
	wantCursor(t, h, 0)
}

func TestPinnedEditKeysUsePlaylistPositions(t *testing.T) {
	for k, path := range map[string]string{"x": "/remove_track", "J": "/move_track", "K": "/move_track"} {
		h := longPin(t, 250)
		downTo(t, h, 150)
		h.daemon.Reset()
		h.Key(k)
		w := writes(h)
		if len(w) != 1 || w[0].Path != "/library/playlists"+path {
			t.Fatalf("%s: writes %+v", k, w)
		}
		field, to := "position", -1
		switch k {
		case "J":
			field, to = "from", 151
		case "K":
			field, to = "from", 149
		}
		if got := w[0].Body[field]; got != float64(150) {
			t.Fatalf("%s: body %v", k, w[0].Body)
		}
		if to >= 0 && w[0].Body["to"] != float64(to) {
			t.Fatalf("%s: body %v", k, w[0].Body)
		}
		// the reload fetches as many rows as were loaded, and the cursor stays
		wantPages(t, h, "0+100", "100+100")
		want := 150
		if to >= 0 {
			want = to
		}
		if _, pos := cursor(t, h); pos != want {
			t.Fatalf("%s: cursor at %d, want %d", k, pos, want)
		}
	}
}

// With the next page not there yet, J on the last loaded row moves nothing.
func TestPinnedMoveAtLastLoadedRow(t *testing.T) {
	h := longPin(t, 250)
	downTo(t, h, 79)
	tail := press(h, 'j')
	h.Key("G")
	h.daemon.Reset()
	h.Key("J")
	wantView(t, h, "Can't move there")
	if len(writes(h)) != 0 {
		t.Fatalf("writes: %+v", writes(h))
	}
	h.run(tail)
	h.Key("J")
	if _, pos := cursor(t, h); len(writes(h)) != 1 || pos != 100 {
		t.Fatalf("after the page: cursor %d, writes %+v", pos, writes(h))
	}
}

func TestPinnedLatePageIsDropped(t *testing.T) {
	for name, then := range map[string]func(*harness){
		"another pin": func(h *harness) {
			h.m.mediaCenter.Pin(pl02, "Playlist 02")
			h.daemon.SetPlaylistTracks(pl02, pinURIs(3)...)
			h.run(loadPinnedCmd(h.m, pl02))
		},
		"a reload": func(h *harness) { h.run(h.m.reloadPinned(pl01)) },
	} {
		h := longPin(t, 250)
		downTo(t, h, 79)
		tail := press(h, 'j')
		then(h)
		rows := h.m.mediaCenter.PinnedRowsBelow()
		h.daemon.Reset()
		h.run(tail)
		wantPages(t, h, "100+100")
		if got := h.m.mediaCenter.PinnedRowsBelow(); got != rows {
			t.Fatalf("%s: %d rows below, was %d", name, got, rows)
		}
	}
}

func TestPinnedOnePageInFlight(t *testing.T) {
	h := longPin(t, 250)
	downTo(t, h, 79)
	tail := press(h, 'j')
	h.daemon.Reset()
	h.Key("j")
	h.Key("j")
	wantPages(t, h)
	h.run(tail)
	wantPages(t, h, "100+100")
}

func TestPinnedFailedPageIsRetried(t *testing.T) {
	h := longPin(t, 250)
	downTo(t, h, 79)
	h.daemon.Reset()
	h.daemon.SetStatus(resolvePath, http.StatusBadRequest)
	h.Key("j")
	wantView(t, h, "Load pinned playlist")
	wantPages(t, h, "100+100")
	endNotice(h)
	h.Send(ticker.TickMsg{})
	h.Key("space")
	wantPages(t, h, "100+100") // neither a tick nor another key retries

	downTo(t, h, 99)
	h.Key("j") // the last loaded row does not wrap while there is more
	wantCursor(t, h, 99)

	h.daemon.Reset()
	h.Key("j")
	wantPages(t, h, "100+100")
	downTo(t, h, 150)
}

func TestPinnedReloadIsAllOrNothing(t *testing.T) {
	h := longPin(t, 250)
	downTo(t, h, 150)
	below := h.m.mediaCenter.PinnedRowsBelow()
	h.daemon.Reset()
	h.daemon.SetStatusAfter(resolvePath, 1, http.StatusBadRequest)
	h.run(h.m.reloadPinned(pl01))
	wantView(t, h, "Load pinned playlist")
	wantCursor(t, h, 150)
	if got := h.m.mediaCenter.PinnedRowsBelow(); got != below {
		t.Fatalf("%d rows below, was %d", got, below)
	}
	// the next move near the end reloads instead of appending to old rows
	h.daemon.Reset()
	downTo(t, h, 179)
	h.Key("j")
	wantPages(t, h, "0+100", "100+100")
}

func TestPinnedReloadAfterAdd(t *testing.T) {
	// partly loaded: the new song is not fetched until scrolled to
	h := longPin(t, 250)
	h.daemon.Reset()
	h.daemon.SetPlaylistTracks(pl01, pinURIs(251)...)
	h.run(h.m.reloadPinned(pl01))
	wantPages(t, h, "0+100")

	// all loaded: it shows at the end, past a page boundary too
	for _, n := range []int{90, 100, 150} {
		h = longPin(t, n)
		h.Key("G")
		h.Key("G")
		h.daemon.SetPlaylistTracks(pl01, pinURIs(n+1)...)
		h.run(h.m.reloadPinned(pl01))
		h.Key("G")
		wantCursor(t, h, n)
	}
}

// A reload that answers while moves are still being sent holds the old order.
func TestPinnedReloadWaitsForMoves(t *testing.T) {
	h := longPin(t, 5)
	move := press(h, 'J')
	h.run(h.m.reloadPinned(pl01))
	if uri, pos := cursor(t, h); uri != pinURIs(1)[0] || pos != 1 {
		t.Fatalf("moved row lost: %s at %d", uri, pos)
	}
	h.run(move)
	if uri, pos := cursor(t, h); uri != pinURIs(1)[0] || pos != 1 {
		t.Fatalf("after the move: %s at %d", uri, pos)
	}
}
