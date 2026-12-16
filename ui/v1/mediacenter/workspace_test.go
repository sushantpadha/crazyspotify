package mediacenter

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/player"
	"github.com/sushantpadha/crazyspotify/ui/v1/workspace"
)

func press(m *Model, s string) tea.Cmd {
	k := tea.Key{Text: s}
	switch s {
	case "tab":
		k = tea.Key{Code: tea.KeyTab}
	case "enter":
		k = tea.Key{Code: tea.KeyEnter}
	case "down":
		k = tea.Key{Code: tea.KeyDown}
	default:
		r := []rune(s)
		k = tea.Key{Text: s, Code: r[0]}
	}
	return m.Update(tea.KeyPressMsg(k))
}

func tracks(names ...string) []common.Entity {
	var out []common.Entity
	for i, n := range names {
		out = append(out, common.Entity{Name: n, ID: "spotify:track:" + n, Pos: i})
	}
	return out
}

func fullWithPin(t *testing.T) *Model {
	t.Helper()
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Full)
	m.Pin("spotify:playlist:p", "Road trip")
	m.SetPinnedContent(tracks("alpha", "beta", "gamma"))
	return &m
}

func TestTogglePanelCyclesClosedSideFull(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	want := []workspace.Mode{workspace.Side, workspace.Full, workspace.Closed}
	for _, w := range want {
		press(&m, "P")
		if m.Mode() != w {
			t.Fatalf("mode = %v, want %v", m.Mode(), w)
		}
	}
	if m.IsOpen() {
		t.Fatal("closed mode should not be open")
	}
}

func TestZenModeTakesFullBackToSideLayout(t *testing.T) {
	m := fullWithPin(t)
	if !m.Full() {
		t.Fatal("expected full")
	}
	press(m, "z")
	if m.Full() {
		t.Fatal("zen should leave the two-column layout")
	}
	if !strings.Contains(m.View(120, 40), "CRAZYSPOTIFY") {
		t.Fatal("zen view should show the cassette")
	}
}

func TestFullViewShowsHintWithoutPin(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Full)
	v := m.View(120, 30)
	if !strings.Contains(v, "Pinned playlist") || !strings.Contains(v, "pin it") {
		t.Fatalf("missing unpinned hint:\n%s", v)
	}
	if !strings.Contains(v, "Nothing playing") {
		t.Fatalf("missing idle bar:\n%s", v)
	}
}

func TestFullViewShowsPinnedTracksAndNowPlaying(t *testing.T) {
	m := fullWithPin(t)
	m.SetDisplayFromSong(common.SongInfo{Title: "Song X", Artist: "Artist Y"})
	m.UpdatePlayerStatus(player.Status{Playing: true, Position: 65000, Duration: 200000})
	v := m.View(140, 30)
	for _, want := range []string{"Road trip", "alpha", "gamma", "Song X", "Artist Y", "1:05 / 3:20"} {
		if !strings.Contains(v, want) {
			t.Errorf("view missing %q:\n%s", want, v)
		}
	}
}

func TestNoticeReplacesNowPlayingAndResetClearsIt(t *testing.T) {
	m := fullWithPin(t)
	m.SetDisplayFromSong(common.SongInfo{Title: "Song X", Artist: "A"})
	m.SetDisplay("Queued something")
	if v := m.View(140, 30); !strings.Contains(v, "Queued something") {
		t.Fatalf("notice not shown:\n%s", v)
	}
	m.ResetDisplay()
	if v := m.View(140, 30); !strings.Contains(v, "Nothing playing") {
		t.Fatalf("reset should clear the bar:\n%s", v)
	}
}

func TestTabMovesFocusToPinnedColumnAndEnterPlaysFromPlaylist(t *testing.T) {
	m := fullWithPin(t)
	if m.RightFocused() {
		t.Fatal("right column focused too early")
	}
	press(m, "tab")
	if !m.RightFocused() {
		t.Fatal("tab should focus the pinned column")
	}
	press(m, "down")
	e, kind, ok := m.Selection()
	if !ok || kind != common.Tracks || e.Name != "beta" {
		t.Fatalf("selection = %+v %v %v", e, kind, ok)
	}
	if uri, name := m.SongsOf(); uri != "spotify:playlist:p" || name != "Road trip" {
		t.Fatalf("SongsOf = %q %q", uri, name)
	}
	cmd := press(m, "enter")
	if cmd == nil {
		t.Fatal("enter should return a play request")
	}
	req, isReq := cmd().(common.MediaRequest)
	if !isReq {
		t.Fatalf("cmd gave %T", cmd())
	}
	if req.Kind != common.PlayTrack || req.EntityURI != "spotify:track:beta" || req.ContextURI != "spotify:playlist:p" || req.ContextName != "Road trip" {
		t.Fatalf("request = %+v", req)
	}
	press(m, "tab")
	if m.RightFocused() {
		t.Fatal("second tab should return to the browser")
	}
}

func TestTabDoesNothingToFocusWithoutPin(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Full)
	press(&m, "tab")
	if m.RightFocused() {
		t.Fatal("nothing pinned, right column must not take focus")
	}
}

func TestLeftColumnKeysIgnoredWhilePinnedColumnFocused(t *testing.T) {
	m := fullWithPin(t)
	press(m, "tab")
	if cmd := press(m, "x"); cmd != nil {
		t.Fatal("unrelated key should be swallowed")
	}
}

func TestPinnedColumnMoveSelected(t *testing.T) {
	m := fullWithPin(t)
	press(m, "tab")
	if !m.MoveSelected(1) {
		t.Fatal("expected move to succeed")
	}
	v := m.View(140, 30)
	if strings.Index(v, "beta") > strings.Index(v, "alpha") {
		t.Fatalf("alpha should now be listed after beta:\n%s", v)
	}
}

func TestUnpinClearsColumnAndFocus(t *testing.T) {
	m := fullWithPin(t)
	press(m, "tab")
	m.Unpin()
	if uri, _ := m.Pinned(); uri != "" || m.RightFocused() {
		t.Fatalf("still pinned: %q focused=%v", uri, m.RightFocused())
	}
}

func TestRenamePinnedOnlyFollowsTheTargetPlaylist(t *testing.T) {
	m := fullWithPin(t)
	m.RenamePinned("spotify:playlist:other", "Nope")
	if _, name := m.Pinned(); name != "Road trip" {
		t.Fatalf("name = %q", name)
	}
	m.RenamePinned("spotify:playlist:p", "Renamed")
	if _, name := m.Pinned(); name != "Renamed" {
		t.Fatalf("name = %q", name)
	}
	if v := m.View(140, 30); !strings.Contains(v, "Renamed") {
		t.Fatalf("title not updated:\n%s", v)
	}
}

func TestCloseLibraryClosesSideButKeepsFull(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Side)
	m.CloseLibrary()
	if m.IsOpen() {
		t.Fatal("side should close")
	}
	m.SetMode(workspace.Full)
	m.CloseLibrary()
	if m.Mode() != workspace.Full {
		t.Fatal("full should stay")
	}
}

func TestClosedPanelIgnoresKeysAndReportsNoTyping(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	if press(&m, "/") != nil {
		t.Fatal("closed panel should not react to keys")
	}
	if m.TypingActive() || m.SearchFocused() || m.InfoOpen() {
		t.Fatal("nothing should be active")
	}
	if _, ok := m.RefreshRequest(); ok {
		t.Fatal("closed panel has nothing to refresh")
	}
}

func TestSearchKeyFocusesSearchAndCountsAsTyping(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Side)
	press(&m, "/")
	if !m.SearchFocused() || !m.TypingActive() {
		t.Fatal("search should have the keyboard")
	}
	// Typed letters go to the input, not to the zen toggle.
	press(&m, "z")
	if m.IsZenMode() {
		t.Fatal("z typed into search must not toggle zen")
	}
}

func TestPanelWidthFollowsConfig(t *testing.T) {
	for _, tc := range []struct {
		width string
		want  int
	}{{utils.PanelNarrow, 22}, {utils.PanelMedium, 30}, {utils.PanelWide, 60}} {
		cfg := utils.GetConfig()
		cfg.UI.PanelWidth = tc.width
		t.Cleanup(utils.SetConfig(cfg))
		if got := panelCols(120, 40); got != tc.want {
			t.Errorf("%s = %d, want %d", tc.width, got, tc.want)
		}
	}
}

func TestSetContentShowsRowsInSidePanel(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.SetMode(workspace.Side)
	m.SetContent(tracks("one", "two"), common.Playlists, common.PaginationInfo{}, common.MediaRequest{Kind: common.GetUserPlaylists, PanelKind: common.Playlists})
	if v := m.View(120, 40); !strings.Contains(v, "one") {
		t.Fatalf("rows not shown:\n%s", v)
	}
}

func TestPlayerHelpersDoNotPanic(t *testing.T) {
	m := NewModel(common.NewAppKeyMap())
	m.UpdatePlayerStatus(player.Status{Playing: true, Volume: 30, MaxVolume: 100})
	m.TickPlayer(true)
	m.TickButtons()
	m.TickDisplay()
	m.ShowVolume()
	m.HideVolume()
	m.PressButton(player.PlayButton)
	m.Restyle()
	if v := m.View(120, 40); !strings.Contains(v, "CRAZYSPOTIFY") {
		t.Fatal("view broke")
	}
}
