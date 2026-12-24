package app

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

const (
	createPath = "/library/playlists/create"
	plNew      = "spotify:playlist:new1"
	trackTest  = "spotify:track:test"
)

// pickNew chooses "+ New playlist" in an open picker and types name.
func pickNew(t *testing.T, h *harness, name string) {
	t.Helper()
	h.keys("up", "enter")
	wantView(t, h, "Name:")
	typeText(h, name)
}

func wantNothingSent(t *testing.T, h *harness) {
	t.Helper()
	if n := len(requests(h, createPath)) + len(requests(h, addPath)); n != 0 {
		t.Fatalf("requests: %+v", h.daemon.Requests())
	}
}

func TestNewPlaylistForOneSong(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	wantView(t, h, "+ New playlist")
	if n := len(requests(h, containsPath)); n != 2 {
		t.Fatalf("%d lookups, want one per real playlist", n)
	}
	h.daemon.Reset()
	pickNew(t, h, " Night Mix ")
	if !h.m.textInputFocused() {
		t.Fatal("the name prompt should own the keyboard")
	}
	h.Key("enter")
	c := requests(h, createPath)
	if len(c) != 1 || c[0].Body["name"] != "Night Mix" {
		t.Fatalf("create = %+v", c)
	}
	if got := sent(t, h, plNew); len(got) != 1 || !slices.Equal(got[0], []string{trackTest}) {
		t.Fatalf("add = %v", got)
	}
	if n := len(requests(h, containsPath)); n != 0 {
		t.Fatalf("%d lookups for an empty playlist", n)
	}
	wantView(t, h, "Added to Night Mix")
	if h.m.overlay != nil {
		t.Fatal("overlay still open")
	}
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatalf("pinned %s", uri)
	}
	if gets(h, "/library/playlists") != 1 {
		t.Fatalf("listing not refetched: %+v", h.daemon.Requests())
	}
}

func TestNewPlaylistInFullScreenIsNotPinned(t *testing.T) {
	h, _ := addHarness(t)
	h.keys("P", "+") // full screen with no pin: the run goes to the picker
	pickNew(t, h, "Night Mix")
	h.Key("enter")
	if len(sent(t, h, plNew)) != 1 {
		t.Fatalf("requests: %+v", h.daemon.Requests())
	}
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatalf("pinned %s", uri)
	}
}

func TestNewPlaylistReloadsThePlaylistsTab(t *testing.T) {
	for name, status := range map[string]int{"added": 0, "add failed": http.StatusInternalServerError} {
		useCache(t)
		h := playlistHarness(t)
		h.Key("P")
		if len(cacheFiles(t, "playlists")) == 0 {
			t.Fatalf("%s: nothing cached", name)
		}
		before := webPaths(h, "/me/playlists")
		if status != 0 {
			h.daemon.SetStatus(addPath, status)
		}
		// the Playlists tab has no track under the cursor: open the picker directly
		h.run(h.picker().open(h.m, "Add to playlist", func(string, string, bool) tea.Cmd { return nil }))
		pickNew(t, h, "Night Mix")
		h.Key("enter")
		if n := webPaths(h, "/me/playlists"); n != before+1 {
			t.Fatalf("%s: %d fetches of the tab after %d", name, n, before)
		}
	}
}

func (h *harness) picker() *playlistFeature {
	for _, f := range h.m.features {
		if p, ok := f.(*playlistFeature); ok {
			return p
		}
	}
	h.t.Fatal("no picker")
	return nil
}

func TestNewPlaylistForARun(t *testing.T) {
	h, _ := addHarness(t)
	h.Key("+")
	pickNew(t, h, "Night Mix")
	h.Key("enter")
	if got, want := sent(t, h, plNew), [][]string{tracks("a", "b", "c")}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sent %v, want %v", got, want)
	}
	if n := len(requests(h, containsPath)); n != 0 {
		t.Fatalf("%d lookups for an empty playlist", n)
	}
	wantView(t, h, "Added 3 to Night Mix")
	wantNoRunNow(t, h)
}

func TestNewPlaylistEmptyNameAndEsc(t *testing.T) {
	h, _ := addHarness(t)
	h.Key("+")
	pickNew(t, h, "  ")
	h.Key("enter")
	wantView(t, h, "Name can't be empty")
	if h.m.overlay == nil {
		t.Fatal("prompt closed on an empty name")
	}
	h.Key("esc")
	if h.m.overlay != nil {
		t.Fatal("overlay still open")
	}
	wantNothingSent(t, h)
	endNotice(h)
	wantRun(t, h, "Song", "Song", "Song", "Song")
}

func TestNewPlaylistCreateFails(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetStatus(createPath, http.StatusInternalServerError)
	h.Key("+")
	pickNew(t, h, "Night Mix")
	h.Key("enter")
	wantView(t, h, "Create playlist: ")
	if n := len(requests(h, addPath)); n != 0 {
		t.Fatalf("%d adds", n)
	}
	endNotice(h)
	wantRun(t, h, "Song", "Song", "Song", "Song")
	h.keys("+", "enter") // the guard is off again
	wantNoRunNow(t, h)

	s := playlistHarness(t)
	s.daemon.SetStatus(createPath, http.StatusInternalServerError)
	s.Key("+")
	pickNew(t, s, "Night Mix")
	s.Key("enter")
	wantView(t, s, "Create playlist: ")
	if n := len(requests(s, addPath)); n != 0 {
		t.Fatalf("%d adds", n)
	}
}

func TestNewPlaylistAddFails(t *testing.T) {
	h, _ := addHarness(t)
	h.Key("+")
	h.daemon.Reset()
	h.daemon.SetStatus(addPath, http.StatusInternalServerError)
	pickNew(t, h, "Mix")
	h.Key("enter")
	wantView(t, h, "Created Mix, but couldn't add the songs")
	if gets(h, "/library/playlists") != 1 {
		t.Fatalf("listing not refetched: %+v", h.daemon.Requests())
	}
	endNotice(h)
	wantRun(t, h, "Song", "Song", "Song", "Song")

	s := playlistHarness(t)
	s.daemon.SetStatus(addPath, http.StatusInternalServerError)
	s.Key("+")
	pickNew(t, s, "Mix")
	s.Key("enter")
	wantView(t, s, "Created Mix, but couldn't add the song")
	if strings.Contains(s.View(), "add the songs") {
		t.Fatalf("plural for one song:\n%s", s.View())
	}
}

func TestNewPlaylistPartialRun(t *testing.T) {
	h, _ := manyHarness(t, 120)
	h.daemon.SetStatusAfter(addPath, 1, http.StatusInternalServerError)
	h.Key("+")
	pickNew(t, h, "Mix")
	h.Key("enter")
	wantView(t, h, "Added 50 of 120 to Mix")
	if n := len(h.m.mediaCenter.Run()); n != 120 {
		t.Fatalf("run = %d rows", n)
	}
}

// press sends one key and returns its cmd, not yet run.
func (h *harness) press(k tea.Key) tea.Cmd {
	_, cmd := h.m.Update(tea.KeyPressMsg(k))
	return cmd
}

func TestNewPlaylistDoubleEnterAndGuard(t *testing.T) {
	h, _ := addHarness(t)
	h.Key("+")
	pickNew(t, h, "Mix")
	enter := tea.Key{Code: tea.KeyEnter}
	first, second := h.press(enter), h.press(enter)
	_, create := h.m.Update(first())
	if second != nil {
		if _, again := h.m.Update(second()); again != nil {
			h.run(again)
		}
	}
	h.Key("+") // the create has not answered
	wantView(t, h, "Still adding")
	if h.m.overlay != nil {
		t.Fatal("picker opened during the create")
	}
	h.run(create)
	if n := len(requests(h, createPath)); n != 1 {
		t.Fatalf("%d creates", n)
	}
	wantView(t, h, "Added 3 to Mix")
}

// One song's picker has no run guard, but must not start a second create.
func TestNewPlaylistWhileCreating(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	pickNew(t, h, "Mix")
	_, create := h.m.Update(h.press(tea.Key{Code: tea.KeyEnter})())
	h.keys("+", "up", "enter")
	wantView(t, h, "Still adding")
	if h.m.overlay != nil {
		t.Fatal("a second prompt opened")
	}
	h.run(create)
	if n := len(requests(h, createPath)); n != 1 {
		t.Fatalf("%d creates", n)
	}
	wantView(t, h, "Added to Mix")
}

func TestNewPlaylistWithNoEditablePlaylists(t *testing.T) {
	h := playlistHarness(t)
	h.daemon.SetPlaylists(nil)
	h.keys("+", "enter")
	wantView(t, h, "Name:")
}

func TestNewPlaylistRowUnderAFilter(t *testing.T) {
	h := playlistHarness(t)
	h.Key("+")
	typeText(h, "par")
	wantView(t, h, "+ New playlist")
	if v := h.View(); !strings.Contains(v, "> ✓ Party Mix") {
		t.Fatalf("cursor not on the match:\n%s", v)
	}
	typeText(h, "zzz")
	if v := h.View(); !strings.Contains(v, ">   + New playlist") {
		t.Fatalf("cursor not on the new row:\n%s", v)
	}
	h.daemon.Reset()
	h.Key("enter")
	wantView(t, h, "Name:") // and no "Couldn't check" question
	if strings.Contains(h.View(), "Couldn't check") || len(h.daemon.Requests()) != 0 {
		t.Fatalf("requests %+v:\n%s", h.daemon.Requests(), h.View())
	}
}
