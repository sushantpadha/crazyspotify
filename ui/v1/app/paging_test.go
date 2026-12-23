package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// numberedPlaylists is 1100 editable playlists, "Mix 0001" on, with pl01 (the first
// row of the Playlists tab) as number pos.
func numberedPlaylists(pos int) []models.LibraryPlaylist {
	out := make([]models.LibraryPlaylist, 1100)
	for i := range out {
		out[i] = models.LibraryPlaylist{URI: fmt.Sprintf("spotify:playlist:m%04d", i+1), Name: fmt.Sprintf("Mix %04d", i+1), CanEdit: true}
	}
	if pos > 0 {
		out[pos-1] = models.LibraryPlaylist{URI: pl01, Name: "Playlist 01", CanEdit: true}
	}
	return out
}

func pagedHarness(t *testing.T, pos int) *harness {
	t.Helper()
	h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) { h.daemon.SetPlaylists(numberedPlaylists(pos)) })
	h.Emit(testSongEvent())
	h.daemon.Reset()
	return h
}

func TestPickerListsEveryPage(t *testing.T) {
	h := pagedHarness(t, 0)
	h.Key("+")
	typeText(h, "Mix 1100")
	h.Key("enter")
	if got := h.daemon.PlaylistTracks("spotify:playlist:m1100"); len(got) != 1 {
		t.Fatalf("last playlist not in the picker:\n%s", h.View())
	}
	var offsets []string
	for _, r := range h.daemon.Requests() {
		if r.Path == "/library/playlists" {
			offsets = append(offsets, r.Query.Get("offset"))
		}
	}
	if got := strings.Join(offsets, ","); got != "0,500,1000" {
		t.Fatalf("offsets = %s", got)
	}
}

func TestRenameAndPinPastTheFirstPage(t *testing.T) {
	for _, pos := range []int{551, 1050} {
		t.Run(fmt.Sprint(pos), func(t *testing.T) {
			h := pagedHarness(t, pos)
			h.Key("P")
			h.Key("e")
			if h.m.overlay == nil {
				t.Fatalf("no rename prompt:\n%s", h.View())
			}
			h.Key("!")
			h.Key("enter")
			if got := h.daemon.Playlists()[pos-1].Name; got != "Playlist 01!" {
				t.Fatalf("name = %q", got)
			}
			h.Key("t")
			if uri, _ := h.m.mediaCenter.Pinned(); uri != pl01 {
				t.Fatalf("not pinned:\n%s", h.View())
			}
		})
	}
}

// A failed second page fails the whole load: no partial list.
func TestFailedSecondPageShowsError(t *testing.T) {
	for _, tc := range []struct{ key, notice string }{
		{"+", "Load playlists"},
		{"t", "Pin playlist"},
		{"e", "Load playlists"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			// pl01 is on the first page, so a partial list would succeed
			h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) {
				h.daemon.SetPlaylists(numberedPlaylists(1))
				h.daemon.SetStatus("/library/playlists", 500) // the prefetch fails, so e loads
			})
			h.Emit(testSongEvent())
			if tc.key != "+" {
				h.Key("P")
			}
			h.daemon.Reset()
			h.daemon.SetStatusAfter("/library/playlists", 1, 500)
			h.Key(tc.key)
			if v := h.View(); !strings.Contains(v, tc.notice) {
				t.Fatalf("no error:\n%s", v)
			}
			if uri, _ := h.m.mediaCenter.Pinned(); h.m.overlay != nil || uri != "" {
				t.Fatalf("acted on a partial list:\n%s", h.View())
			}
		})
	}
}
