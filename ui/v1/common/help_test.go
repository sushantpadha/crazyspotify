package common

import (
	"strings"
	"testing"
)

func helpKeys(k AppKeyMap) []string {
	var out []string
	for _, row := range k.FullHelp() {
		for _, b := range row {
			out = append(out, b.Help().Key)
		}
	}
	return out
}

func contains(keys []string, k string) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}

func TestShortHelpIsHelpQuitAndPanel(t *testing.T) {
	var got []string
	for _, b := range NewAppKeyMap().ShortHelp() {
		got = append(got, b.Help().Key)
	}
	if strings.Join(got, ",") != "?,ctrl+c,P" {
		t.Fatalf("short help = %v", got)
	}
}

func TestFullHelpShowsPlayerKeysWhilePanelIsClosed(t *testing.T) {
	keys := helpKeys(NewAppKeyMap())
	if !contains(keys, "space/p") || !contains(keys, "right/l/]") {
		t.Fatalf("player keys missing: %v", keys)
	}
	if contains(keys, "/") {
		t.Fatalf("search key should not show with the panel closed: %v", keys)
	}
}

func TestFullHelpShowsBrowserKeysWhilePanelIsOpen(t *testing.T) {
	keys := helpKeys(NewAppKeyMap().WithMediaPanelOpen(true))
	for _, want := range []string{"/", "enter", "del", "i"} {
		if !contains(keys, want) {
			t.Errorf("%q missing: %v", want, keys)
		}
	}
	if contains(keys, "space/p") {
		t.Fatalf("play/pause should not show over the browser: %v", keys)
	}
}

func TestFullHelpShowsInfoKeysWhileInfoIsOpen(t *testing.T) {
	keys := helpKeys(NewAppKeyMap().WithMediaPanelOpen(true).WithInfoOpen(true))
	for _, want := range []string{"i/esc/del", "ctrl+u/d"} {
		if !contains(keys, want) {
			t.Errorf("%q missing: %v", want, keys)
		}
	}
	if contains(keys, "space/p") || contains(keys, "del") {
		t.Fatalf("browser-only keys should not show over info: %v", keys)
	}
}

func TestListKindMappings(t *testing.T) {
	type row struct {
		kind  ListKind
		title string
		abbr  string
	}
	for _, r := range []row{
		{Playlists, "Playlists", "PL"}, {Tracks, "Tracks", "TR"}, {Albums, "Albums", "AL"}, {Artists, "Artists", "AR"},
		{Shows, "Shows", "SH"}, {Episodes, "Episodes", "EP"}, {AudioBooks, "Audiobooks", "AB"}, {Recent, "Recent", "RE"},
	} {
		if got := ListTitle(r.kind); got != r.title {
			t.Errorf("ListTitle(%v) = %q", r.kind, got)
		}
		if got := ListTitleAbbr(r.kind); got != r.abbr {
			t.Errorf("ListTitleAbbr(%v) = %q", r.kind, got)
		}
	}
	if ListTitle(ListKind(99)) != "Media" || ListTitleAbbr(ListKind(99)) != "Media" {
		t.Error("unknown kind should fall back to Media")
	}
}

func TestKindForRequestKind(t *testing.T) {
	for k, want := range map[MediaRequestKind]ListKind{
		GetUserPlaylists: Playlists, SearchPlaylists: Playlists,
		GetSavedTracks: Tracks, SearchTracks: Tracks, GetPlaylistTracks: Tracks, GetAlbumTracks: Tracks,
		GetSavedAlbums: Albums, SearchAlbums: Albums, GetArtistAlbums: Albums,
		GetFollowedArtists: Artists, SearchArtists: Artists,
		GetRecentTracks: Recent, GetRecentContexts: Recent,
	} {
		if got := KindForRequestKind(k); got != want {
			t.Errorf("KindForRequestKind(%v) = %v, want %v", k, got, want)
		}
	}
}

func TestRecentIsNeverSearched(t *testing.T) {
	if got := SearchRequestKindForListKind(Recent); got != GetRecentTracks {
		t.Fatalf("got %v", got)
	}
}

func TestNewEntityAndMapSlice(t *testing.T) {
	e := NewEntity("Name", "Desc", "spotify:track:1", "img")
	if e.Name != "Name" || e.Desc != "Desc" || e.ID != "spotify:track:1" || e.Img != "img" {
		t.Fatalf("entity = %+v", e)
	}
	got := MapSlice([]int{1, 2, 3}, func(i int) string { return strings.Repeat("x", i) })
	if strings.Join(got, ",") != "x,xx,xxx" {
		t.Fatalf("got %v", got)
	}
	if got := MapSlice[int, int](nil, nil); got == nil || len(got) != 0 {
		t.Fatalf("empty input should give an empty slice, got %v", got)
	}
}
