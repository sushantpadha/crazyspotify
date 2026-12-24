package app

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/settingsmenu"
)

func sp(s string) *string { return &s }

// saveSkin writes a skin file straight to the skins directory.
func saveSkin(t *testing.T, name string, l skins.Look) {
	t.Helper()
	if err := skins.Save(name, l); err != nil {
		t.Fatal(err)
	}
}

// selectRow moves the settings cursor to the row with this ID.
func selectRow(t *testing.T, h *harness, id string) {
	t.Helper()
	for range 40 {
		if row, _ := h.m.overlay.Selected(); row.ID == id {
			return
		}
		h.Key("down")
	}
	t.Fatalf("no row %q:\n%s", id, h.View())
}

func skinRow(t *testing.T, h *harness) string {
	t.Helper()
	return settingsmenu.Sections()[0].Rows[0].Label
}

func wantSkinRow(t *testing.T, h *harness, label string) {
	t.Helper()
	if got := skinRow(t, h); !strings.Contains(got, "‹ "+label+" ›") {
		t.Fatalf("skin row = %q, want %q", got, label)
	}
}

// stepTo presses key until the Skin row shows name, as many times as there are
// skins at most. The built-in skins come first, so a skin of the user's is
// several steps away.
func stepTo(t *testing.T, h *harness, key, name string) {
	t.Helper()
	for range len(skins.Builtins()) + 8 {
		if strings.Contains(skinRow(t, h), "‹ "+name+" ›") {
			return
		}
		h.Key(key)
	}
	t.Fatalf("no step reaches %q: row = %q", name, skinRow(t, h))
}

func TestSkinRowIsFirstAndSteps(t *testing.T) {
	h := newHarness(t, 80, 24)
	saveSkin(t, "mine", skins.Look{ThemeName: sp(utils.ThemeGruvbox)})
	h.Key(",")
	if row, _ := h.m.overlay.Selected(); row.ID != settingsmenu.SkinRowID {
		t.Fatalf("first row = %q", row.ID)
	}
	wantSkinRow(t, h, "default")
	assertGolden(t, "settings_skin_80x24", h.View())
	h.Key("l") // the built-in skins come first
	wantSkinRow(t, h, skins.Builtins()[1])
	stepTo(t, h, "l", "mine") // an import made while the app runs is listed
	if utils.GetConfig().Theme.Name != utils.ThemeGruvbox {
		t.Fatalf("theme = %q, not applied live", utils.GetConfig().Theme.Name)
	}
	if !strings.Contains(readConfigYML(t), "name: gruvbox") {
		t.Fatalf("not written:\n%s", readConfigYML(t))
	}
	h.Key("space")
	wantSkinRow(t, h, "default")
	if utils.GetConfig().Theme.Name != utils.ThemeDefault {
		t.Fatal("default skin not applied")
	}
	h.Key("h")
	wantSkinRow(t, h, "mine")
	h.Key("enter")
	wantSkinRow(t, h, "default")
	h.Key("right")
	wantSkinRow(t, h, skins.Builtins()[1])
	h.Key("left")
	wantSkinRow(t, h, "default")
}

func TestSkinChangedAndYourLook(t *testing.T) {
	h := newHarness(t, 80, 24)
	on := true
	saveSkin(t, "mine", skins.Look{ThemeName: sp(utils.ThemeGruvbox), VizEnabled: &on})
	h.Key(",")
	stepTo(t, h, "l", "mine")
	h.Key("esc")
	h.Key("v") // visualizer: a look setting
	h.Key(",")
	wantSkinRow(t, h, "mine (changed)")
	h.Key("l") // leaving a changed look stores it as your look
	wantSkinRow(t, h, "your look")
	if utils.GetConfig().Visualizer.Enabled || utils.GetConfig().Theme.Name != utils.ThemeGruvbox {
		t.Fatal("the look changed on the way")
	}
	h.Key("l")
	wantSkinRow(t, h, "default")
	h.Key("h")
	wantSkinRow(t, h, "your look")
	h.Key("h")
	wantSkinRow(t, h, "mine")
	if !utils.GetConfig().Visualizer.Enabled {
		t.Fatal("mine not applied")
	}
	// a toggle inside the menu refreshes the row
	selectRow(t, h, "visualizer.enabled")
	h.Key("enter")
	wantSkinRow(t, h, "mine (changed)")
}

func TestSkinSkippedAndErrorNotices(t *testing.T) {
	h := newHarness(t, 120, 40)
	if err := os.MkdirAll(skins.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "skin: 1\ntheme: {name: gruvbox}\nbogus: 1\nlyrics: {layout: nope}\n"
	if err := os.WriteFile(filepath.Join(skins.Dir(), "odd.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	h.Key(",")
	stepTo(t, h, "l", "odd")
	n := h.m.mediaCenter.Notice()
	if !strings.Contains(n, "Skipped") || !strings.Contains(n, "bogus") {
		t.Fatalf("notice = %q", n)
	}
	if got := utils.GetConfig().Theme.Name; got != utils.ThemeGruvbox {
		t.Fatalf("the rest of the skin should apply, theme = %q", got)
	}
	if v := h.View(); !strings.Contains(v, "Skipped unknown key") {
		t.Fatalf("the open menu hides the notice:\n%s", v)
	}
	h.Key("j")
	if v := h.View(); strings.Contains(v, "Skipped unknown key") {
		t.Fatalf("the notice stays after a key:\n%s", v)
	}
	h.Key("k")

	// a failed write is an error notice
	useTheme(t, utils.ThemeMono)
	saveSkin(t, "zed", skins.Look{ThemeName: sp(utils.ThemeGruvbox)})
	if err := os.WriteFile(utils.ConfigPath(), []byte("a: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.Key("l")
	h.Key("l")
	h.Key("esc")
	v := h.rawView()
	if reversed(v) == "" || !strings.Contains(ansi.Strip(v), "Couldn't") {
		t.Fatalf("no error notice (%q):\n%s", h.m.mediaCenter.Notice(), ansi.Strip(v))
	}
}

func TestSaveAsSkinTypingTakesEveryKey(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Key(",")
	selectRow(t, h, settingsmenu.SaveSkinRow)
	h.Key("enter")
	if !h.m.textInputFocused() {
		t.Fatal("the name prompt should own the keyboard")
	}
	before := utils.GetConfig()
	for _, k := range []string{"a", "L", "+", "Q", "v", ",", "space", "P", "y", "x", "/", "r"} {
		h.Key(k)
	}
	if h.m.overlay == nil || h.m.overlay.ID() != skinNameOverlayID {
		t.Fatalf("prompt closed by a key:\n%s", h.View())
	}
	if !strings.Contains(h.View(), "aL+Qv, Pyx/r") {
		t.Fatalf("keys not typed:\n%s", h.View())
	}
	if !reflect.DeepEqual(utils.GetConfig(), before) {
		t.Fatal("a key reached the app")
	}
	h.Key("enter") // "," is not a name character
	if h.m.overlay == nil || h.m.overlay.ID() != skinNameOverlayID {
		t.Fatal("an invalid name closed the prompt")
	}
	if !strings.Contains(h.m.mediaCenter.Notice(), "name") {
		t.Fatalf("notice = %q", h.m.mediaCenter.Notice())
	}
	h.Key("ctrl+u")
	h.typeText("default") // built in
	h.Key("enter")
	if h.m.overlay == nil || !strings.Contains(h.m.mediaCenter.Notice(), "built-in") {
		t.Fatalf("built-in name: notice %q", h.m.mediaCenter.Notice())
	}
	h.Key("ctrl+u")
	h.Key("enter") // empty
	if h.m.overlay == nil {
		t.Fatal("empty name closed the prompt")
	}
	h.typeText("My look")
	h.Key("enter")
	if !skins.Exists("my-look") {
		t.Fatalf("not saved; notice %q", h.m.mediaCenter.Notice())
	}
	if n := h.m.mediaCenter.Notice(); n != "Saved skin my-look" {
		t.Fatalf("notice = %q", n)
	}
	if !h.m.overlayOpen(settingsmenu.ID) {
		t.Fatal("not back in the settings menu")
	}
	wantSkinRow(t, h, "my-look")
}

func TestSaveAsSkinEscReturnsToSettings(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Key(",")
	selectRow(t, h, settingsmenu.SaveSkinRow)
	h.Key("enter")
	h.typeText("abc")
	h.Key("esc")
	if !h.m.overlayOpen(settingsmenu.ID) {
		t.Fatalf("esc did not return to the menu:\n%s", h.View())
	}
	if skins.Exists("abc") {
		t.Fatal("saved on esc")
	}
	h.Key("esc")
	if h.m.overlay != nil {
		t.Fatal("menu still open")
	}
}

func TestSaveAsSkinAsksBeforeReplacing(t *testing.T) {
	h := newHarness(t, 80, 24)
	saveSkin(t, "mine", skins.Look{ThemeName: sp(utils.ThemeGruvbox)})
	h.Key(",")
	selectRow(t, h, "theme.name")
	h.Key("l") // the theme is now not gruvbox's neighbour: default -> next
	want := utils.GetConfig().Theme.Name
	selectRow(t, h, settingsmenu.SaveSkinRow)
	h.Key("enter")
	h.typeText("Mine")
	h.Key("enter")
	wantView(t, h, "y/n")
	h.Key("n")
	if h.m.overlay == nil || h.m.overlay.ID() != skinNameOverlayID {
		t.Fatal("n should keep the prompt")
	}
	if s, _ := skins.Load("mine"); *s.ThemeName != utils.ThemeGruvbox {
		t.Fatal("replaced on n")
	}
	h.Key("enter")
	h.Key("y")
	if s, _ := skins.Load("mine"); *s.ThemeName != want {
		t.Fatalf("theme = %q, want %q", *s.ThemeName, want)
	}
	if !h.m.overlayOpen(settingsmenu.ID) || h.m.mediaCenter.Notice() != "Saved skin mine" {
		t.Fatalf("notice %q", h.m.mediaCenter.Notice())
	}
}

func TestSaveAsSkinPersistsAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 80, 24)
	h.Key(",")
	selectRow(t, h, "visualizer.color")
	h.Key("l")
	selectRow(t, h, settingsmenu.SaveSkinRow)
	h.Key("enter")
	h.typeText("kept")
	h.Key("enter")
	want := utils.GetConfig().Visualizer.Color

	h = newHarnessIn(t, dir, 80, 24)
	h.Key(",")
	wantSkinRow(t, h, "kept")
	if utils.GetConfig().Visualizer.Color != want {
		t.Fatal("look lost")
	}
	h.Key("l")
	h.Key("h")
	wantSkinRow(t, h, "kept")
}

func TestSkinNoteShowsDirectory(t *testing.T) {
	h := newHarness(t, 80, 24)
	home, _ := os.UserHomeDir()
	cfg := utils.GetConfig()
	cfg.Skins.Dir = filepath.Join(home, ".config", "crazyspotify", "skins")
	t.Cleanup(utils.SetConfig(cfg))
	h.Key(",")
	selectRow(t, h, settingsmenu.SaveSkinRow)
	if !strings.Contains(h.View(), "Saves to ~/.config/crazyspotify/skins") {
		t.Fatalf("no directory note:\n%s", h.View())
	}
	if strings.Contains(h.View(), home) {
		t.Fatalf("home not shortened:\n%s", h.View())
	}
	assertGolden(t, "settings_skin_save_80x24", h.View())
}

func TestSkinArtFileReference(t *testing.T) {
	h := newHarness(t, 80, 24)
	saveSkin(t, "a", skins.Look{Cassette: sp(utils.CassetteArt), Art: &skins.Art{Type: "txt", Data: []byte("AAA-ONE")}})
	saveSkin(t, "b", skins.Look{Cassette: sp(utils.CassetteArt), Art: &skins.Art{Type: "txt", Data: []byte("BBB-TWO")}})
	h.Emit(coverSong("spotify:track:a", coverA))
	h.Key(",")
	stepTo(t, h, "l", "a")
	h.Key("esc")
	if !strings.Contains(h.View(), "AAA-ONE") || utils.GetConfig().UI.ArtFile != "skin:a" {
		t.Fatalf("skin a art missing (%q):\n%s", utils.GetConfig().UI.ArtFile, h.View())
	}
	h.Key(",")
	h.Key("l")
	h.Key("esc")
	if !strings.Contains(h.View(), "BBB-TWO") || strings.Contains(h.View(), "AAA-ONE") {
		t.Fatalf("skin b art missing:\n%s", h.View())
	}
	// the same name saved again with new art reloads
	saveSkin(t, "b", skins.Look{Cassette: sp(utils.CassetteArt), Art: &skins.Art{Type: "txt", Data: []byte("CCC-THREE")}})
	h.Key(",")
	selectRow(t, h, settingsmenu.SaveSkinRow)
	h.Key("enter")
	h.typeText("b")
	h.Key("enter")
	h.Key("y")
	h.Key("esc")
	if !strings.Contains(h.View(), "CCC-THREE") || strings.Contains(h.View(), "BBB-TWO") {
		t.Fatalf("re-saved art not reloaded:\n%s", h.View())
	}
}

func TestSkinArtFileBadReferenceNotice(t *testing.T) {
	withArtFile(t, "skin:ghost")
	h := newHarness(t, 80, 24)
	n := h.m.mediaCenter.Notice()
	if !strings.Contains(n, "skin") || strings.Contains(n, "ui.art_file") {
		t.Fatalf("notice = %q", n)
	}
}

func TestThemeRowDropsSkinColoursOnly(t *testing.T) {
	h := newHarness(t, 80, 24)
	saveSkin(t, "tint", skins.Look{ThemeName: sp(utils.ThemeGruvbox), ThemeColors: map[string]string{"accent": "#112233"}})
	h.Key(",")
	stepTo(t, h, "l", "tint")
	if utils.GetConfig().Theme.Colors["accent"] != "#112233" {
		t.Fatal("skin colours not applied")
	}
	selectRow(t, h, "theme.name")
	h.Key("l")
	if len(utils.GetConfig().Theme.Colors) != 0 || strings.Contains(readConfigYML(t), "#112233") {
		t.Fatalf("skin colours left:\n%s", readConfigYML(t))
	}
	wantSkinRow(t, h, "tint (changed)")

	// colours the user wrote stay
	h = newHarness(t, 80, 24)
	cfg := utils.GetConfig()
	cfg.Theme.Colors = map[string]string{"accent": "#445566"}
	t.Cleanup(utils.SetConfig(cfg))
	h.Key(",")
	selectRow(t, h, "theme.name")
	h.Key("l")
	if utils.GetConfig().Theme.Colors["accent"] != "#445566" {
		t.Fatal("hand-written colours dropped")
	}
}

func TestResetShowsDefaultSkin(t *testing.T) {
	h := newHarness(t, 80, 24)
	saveSkin(t, "mine", skins.Look{ThemeName: sp(utils.ThemeGruvbox)})
	h.Key(",")
	stepTo(t, h, "l", "mine")
	h.Key("esc")
	h.Key("v") // the look changes, so reset keeps it as your look
	h.Key(",")
	wantSkinRow(t, h, "mine (changed)")
	selectRow(t, h, settingsmenu.ResetRowID)
	h.Key("enter")
	wantView(t, h, "Reset all settings to defaults? y/n")
	h.Key("y")
	wantSkinRow(t, h, "default")
	if utils.GetConfig().Theme.Name != utils.ThemeDefault {
		t.Fatal("not reset")
	}
	for range 30 {
		h.Key("up")
	}
	h.Key("h") // the old look is kept as your look
	wantSkinRow(t, h, "your look")
	if utils.GetConfig().Theme.Name != utils.ThemeGruvbox {
		t.Fatal("your look not restored after reset")
	}
}

// openSettings opens the , menu and moves off the Skin row onto Theme, where
// the rows other tests count from start.
func (h *harness) openSettings() {
	h.t.Helper()
	h.Key(",")
	h.Key("down")
}

func TestSkinNoticeHasNoControlCharacters(t *testing.T) {
	h := newHarness(t, 120, 40)
	if err := os.MkdirAll(skins.Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "skin: 1\ntheme: {name: gruvbox}\n\"bo\\e]0;pwn\\a\\e[2Jgus\": 1\n"
	if err := os.WriteFile(filepath.Join(skins.Dir(), "evil.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	h.Key(",")
	stepTo(t, h, "l", "evil")
	n := h.m.mediaCenter.Notice()
	if !strings.Contains(n, "Skipped") || !strings.Contains(n, "bogus") && !strings.Contains(n, "bo") {
		t.Fatalf("notice = %q", n)
	}
	for _, r := range n {
		if r < ' ' || r == 0x7f {
			t.Fatalf("control character in notice %q", n)
		}
	}
	if strings.Contains(n, "\x1b") || strings.Contains(h.rawView(), "pwn\x07") {
		t.Fatalf("escape reached the screen: %q", n)
	}
}
