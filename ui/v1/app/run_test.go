package app

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sushantpadha/crazyspotify/core/history"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// runHarness has Echo, Delta, Charlie, ~ Bravo, Alpha in Played (newest
// first), with the cursor on Echo.
func runHarness(t *testing.T, w, ht int) (*harness, *fakeClock) {
	t.Helper()
	h := newHarness(t, w, ht)
	c := useFakeClock(t, h)
	h.playSong(c, "a", "Alpha", playedAlbum)
	h.playSong(c, "b", "Bravo", playedStation)
	h.playSong(c, "c", "Charlie", playedAlbum)
	h.playSong(c, "d", "Delta", playedAlbum)
	h.playSong(c, "e", "Echo", playedAlbum)
	h.openRecent()
	h.Key("R")
	h.Key("R")
	return h, c
}

func (h *harness) keys(keys ...string) {
	h.t.Helper()
	for _, k := range keys {
		h.Key(k)
	}
}

// wantRun checks the songs H04 would get, and the title's count.
func wantRun(t *testing.T, h *harness, names ...string) {
	t.Helper()
	var got []string
	for _, e := range h.m.mediaCenter.Run() {
		got = append(got, strings.TrimSuffix(strings.Fields(e.Name)[0], ","))
	}
	if !h.m.mediaCenter.RunActive() || !slices.Equal(got, names) {
		t.Fatalf("run (active=%v) = %v, want %v\n%s", h.m.mediaCenter.RunActive(), got, names, h.View())
	}
}

func wantNoRun(t *testing.T, h *harness) {
	t.Helper()
	v := h.View()
	if h.m.mediaCenter.RunActive() || len(h.m.mediaCenter.Run()) != 0 || strings.Contains(v, "selected") || strings.Contains(v, "▌") {
		t.Fatalf("run still there: %v\n%s", h.m.mediaCenter.Run(), v)
	}
}

func TestRunExtendShrinkFix(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.keys("down", "m")
	wantRun(t, h, "Delta")
	h.keys("down", "j")
	wantRun(t, h, "Delta", "Charlie", "Bravo")
	h.keys("up")
	wantRun(t, h, "Delta", "Charlie")
	h.keys("up", "k") // past the anchor, upwards
	wantRun(t, h, "Echo", "Delta")
	if v := h.View(); !strings.Contains(v, "Played, 2 selected") {
		t.Fatalf("title:\n%s", v)
	}
	h.keys("m", "down", "down", "down") // fixed: the cursor moves free
	wantRun(t, h, "Echo", "Delta")
	h.keys("m") // a new run at the cursor
	wantRun(t, h, "Bravo")
}

func TestRunDropAndRestore(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.keys("m", "down", "down", "m", "up", "x")
	wantRun(t, h, "Echo", "Charlie")
	v := h.View()
	if !strings.Contains(v, "Played, 2 selected") || !strings.Contains(v, "-   Delta") || !strings.Contains(v, "▌   Echo") {
		t.Fatalf("dropped row:\n%s", v)
	}
	h.keys("x")
	wantRun(t, h, "Echo", "Delta", "Charlie")
	h.keys("down", "down", "x") // outside the run
	wantRun(t, h, "Echo", "Delta", "Charlie")

	h.keys("m", "x") // every row of a run dropped: the run stays
	if !h.m.mediaCenter.RunActive() || len(h.m.mediaCenter.Run()) != 0 || !strings.Contains(h.View(), "Played, 0 selected") {
		t.Fatalf("empty run:\n%s", h.View())
	}
	h.keys("x")
	wantRun(t, h, "Bravo")
}

func TestRunEsc(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.keys("m", "down", "i", "esc") // the info strip closes first
	wantRun(t, h, "Echo", "Delta")
	h.keys("esc")
	wantNoRun(t, h)
	if !strings.Contains(h.View(), "Played") {
		t.Fatalf("title:\n%s", h.View())
	}
	h.keys("down", "down")
	wantNoRun(t, h)
}

func TestRunKeptWhenAPlayArrives(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		h, c := runHarness(t, 120, 40)
		h.keys("m", "down") // the newest row is in the run
		if fixed {
			h.keys("m", "down")
		}
		h.playSong(c, "f", "Foxtrot", "")
		wantRun(t, h, "Echo", "Delta")
		if v := h.View(); !strings.Contains(v, "Played, 2 selected") || !strings.Contains(v, "▌   Echo") {
			t.Fatalf("fixed=%v: marks or title lost on refresh:\n%s", fixed, v)
		}
		if !fixed {
			h.keys("down") // still live
			wantRun(t, h, "Echo", "Delta", "Charlie")
		}
	}
}

func TestRunShrinksWithTheHistoryCap(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	tr, err := history.New(true, 3, c.now)
	if err != nil {
		t.Fatal(err)
	}
	h.m.history = tr
	for _, n := range []string{"one", "two", "three"} {
		h.playSong(c, n, n, "")
	}
	h.openRecent()
	h.keys("R", "R", "down", "m", "down") // two, one
	wantRun(t, h, "two", "one")
	h.playSong(c, "four", "four", "")
	wantRun(t, h, "two")
	h.playSong(c, "five", "five", "")
	h.playSong(c, "six", "six", "")
	wantNoRun(t, h)
}

func TestRunClearedOnLeaving(t *testing.T) {
	for name, leave := range map[string][]string{
		"next view":   {"R"},
		"next tab":    {"tab"},
		"search":      {"/", "x", "enter"},
		"panel close": {"P", "P"},
		"enter plays": {"enter"},
		"filter":      {"f"},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := runHarness(t, 120, 40)
			h.keys("m", "down")
			h.keys(leave...)
			wantNoRun(t, h)
		})
	}
}

// Going to full screen keeps the run, as do the pinned column and enter there.
func TestRunKeptInFullScreen(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.daemon.SetPlaylists(testPlaylists())
	h.m.mediaCenter.Pin(plMine, "Mine")
	h.keys("m", "down", "P")
	wantRun(t, h, "Echo", "Delta")
	h.keys("tab", "m", "x", "esc", "down", "tab")
	wantRun(t, h, "Echo", "Delta")
	h.keys("enter")
	wantRun(t, h, "Echo", "Delta")

	h.Send(tea.KeyPressMsg(tea.Key{Code: tea.KeyTab, Mod: tea.ModShift}))
	if h.m.mediaCenter.RunActive() {
		t.Fatal("shift+tab to another tab kept the run")
	}
}

// While a run is live no key may wrap, or one press would select everything.
func TestRunNeverWraps(t *testing.T) {
	h, _ := runHarness(t, 80, 24) // two pages of rows
	h.keys("m")
	move := func(keys ...rune) {
		for _, k := range keys {
			key := tea.Key{Code: k}
			if k < 128 {
				key.Text = string(k)
			}
			h.Send(tea.KeyPressMsg(key))
		}
	}
	for _, k := range []rune{tea.KeyUp, 'k', tea.KeyPgUp, 'b', 'u', tea.KeyHome, 'g'} {
		move(k)
		wantRun(t, h, "Echo")
	}
	all := []string{"Echo", "Delta", "Charlie", "Bravo", "Alpha"}
	for _, k := range []rune{tea.KeyEnd, 'G'} {
		move(k)
		wantRun(t, h, all...)
		for _, on := range []rune{tea.KeyDown, 'j', tea.KeyPgDown, 'd', tea.KeyEnd, 'G'} {
			move(on)
			wantRun(t, h, all...)
		}
		move(tea.KeyHome)
		wantRun(t, h, "Echo")
	}
	h.keys("esc", "up") // without a run the list wraps as before
	if e, _, _ := h.m.mediaCenter.Selection(); e.ID != "spotify:track:a" {
		t.Fatalf("no wrap after esc: %+v", e)
	}
}

func TestRunAndTheFilter(t *testing.T) {
	h, _ := runHarness(t, 160, 48)
	cfg := utils.GetConfig()
	cfg.UI.PanelWidth = utils.PanelWide
	t.Cleanup(utils.SetConfig(cfg))
	h.keys("f", "m") // typed into the filter
	if v := h.View(); !strings.Contains(v, "Filter: m") || h.m.mediaCenter.RunActive() {
		t.Fatalf("m did not reach the filter:\n%s", v)
	}
	h.keys("esc")
	h.keys("P", "f", "a", "enter") // full screen: enter leaves the panel open
	// Update alone: running the status message's cmd would wait it out.
	h.m.Update(tea.KeyPressMsg(tea.Key{Code: 'm', Text: "m"}))
	if v := h.View(); !strings.Contains(v, "Clear the filter to select") {
		t.Fatalf("notice:\n%s", v)
	}
	wantNoRun(t, h)
}

func TestRunKeyTypesIntoSearchAndOverlays(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.keys("/", "m")
	if v := h.View(); !strings.Contains(v, "Search: m") {
		t.Fatalf("m did not reach search:\n%s", v)
	}
	wantNoRun(t, h)
	h.keys("esc", "c", "m") // the new-playlist name prompt
	if h.m.overlay == nil || !strings.Contains(h.View(), "Name: m") {
		t.Fatalf("m did not reach the overlay:\n%s", h.View())
	}
	wantNoRun(t, h)
}

func TestRunOnlyInPlayed(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	for _, k := range []string{"R", "R"} { // tracks, contexts
		h.keys(k, "m")
		wantNoRun(t, h)
	}
	h.keys("tab", "m")
	wantNoRun(t, h)
	h.keys("P", "P", "m") // panel closed
	wantNoRun(t, h)
}

func TestXInPlayedNeverEditsAPlaylist(t *testing.T) {
	h, c := runHarness(t, 120, 40)
	h.daemon.SetPlaylists(testPlaylists())
	h.daemon.SetPlaylistTracks(plMine, "spotify:track:one", "spotify:track:two")
	h.playSong(c, "one", "One", "spotify:playlist:"+strings.TrimPrefix(plMine, "spotify:playlist:"))
	h.m.mediaCenter.Pin(plMine, "Mine")
	h.run(loadPinnedCmd(h.m, plMine))
	h.keys("P")
	h.daemon.Reset()
	h.keys("x", "m", "x", "down", "x")
	for _, r := range h.daemon.Requests() {
		if strings.Contains(r.Path, "playlist") {
			t.Fatalf("x in Played sent %s %v", r.Path, r.Body)
		}
	}
	h.keys("tab", "x") // the pinned column still removes songs
	want := []string{"spotify:track:two"}
	if got := h.daemon.PlaylistTracks(plMine); !slices.Equal(got, want) {
		t.Fatalf("pinned x: tracks = %v, want %v", got, want)
	}
}

func TestRunGoldens(t *testing.T) {
	drive := func(h *harness, c *fakeClock) {
		h.keys("down", "m", "down", "down", "m", "up", "x")
		h.listen(c, noticeDuration)
	}
	h, c := runHarness(t, 120, 40)
	drive(h, c)
	v := h.View()
	assertOrder(t, v, "Played, 2 selected", "  Echo", "▌   Delta", "-   Charlie", "▌ ~ Bravo")
	assertGolden(t, "run_120x40", v)

	h, c = runHarness(t, 120, 40)
	drive(h, c)
	assertGolden(t, "run_120x40.ansi", h.rawView())
}

// The help line is no taller for the new key, so it fits where it did.
func TestRunHelp(t *testing.T) {
	h, _ := runHarness(t, 120, 40)
	h.keys("?")
	if v := h.View(); !strings.Contains(v, "select run") || strings.Contains(v, "too small") {
		t.Fatalf("help:\n%s", v)
	}
	rows := h.m.keys.WithMediaPanelOpen(true).FullHelp()
	for _, col := range rows {
		if len(col) > 7 {
			t.Fatalf("help column of %d rows", len(col))
		}
	}
}
