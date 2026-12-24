package skins

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/settings"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const comfy = `# my config
auth:
  client_id: abc   # keep me
theme:
  name: mono
  colors:
    accent: "#112233"
ui:
  panel_width: wide
  art_file: cd
lyrics:
  enabled: true
`

func setConfig(t *testing.T, mut func(*utils.AppConfig)) {
	t.Helper()
	cfg := utils.GetConfig()
	mut(&cfg)
	utils.SetConfig(cfg)
}

func TestApplyWritesAllKeysOnce(t *testing.T) {
	p := setup(t, comfy)
	setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile, c.UI.PanelWidth = "cd", "wide" }) // as config.yml says
	writeSkin(t, "loud", "skin: 1\ntheme: {name: nord}\nui: {cassette: minimal}\nvisualizer: {enabled: false, color: height}\nlyrics: {layout: wrap, max_lines: 4}\n")
	if _, err := Apply("loud"); err != nil {
		t.Fatal(err)
	}
	body := read(t, p)
	for _, want := range []string{"# my config", "client_id: abc # keep me", "panel_width: wide", "enabled: true", "name: nord", "cassette: minimal", "color: height", "layout: wrap", "max_lines: 4"} {
		if !strings.Contains(body, want) {
			t.Errorf("config.yml lacks %q:\n%s", want, body)
		}
	}
	// Exception 1: a theme without colours clears the old overrides.
	if strings.Contains(body, "colors") || strings.Contains(body, "#112233") {
		t.Errorf("old colours stayed:\n%s", body)
	}
	if strings.Contains(body, "enabled: false\n  color") && !strings.Contains(body, "visualizer") {
		t.Error("visualizer lost")
	}
	cfg := utils.GetConfig()
	if cfg.Theme.Name != "nord" || cfg.Theme.Colors != nil || cfg.UI.Cassette != "minimal" || cfg.Visualizer.Enabled || cfg.Lyrics.MaxLines != 4 {
		t.Fatalf("memory: %+v", cfg)
	}
	if cfg.UI.ArtFile != "" || cfg.UI.PanelWidth != "wide" { // a cassette clears art it ignores; personal keys stay
		t.Fatalf("keys the skin leaves out changed: %+v", cfg.UI)
	}
	if st := Current(); st.Label() != "loud" {
		t.Fatalf("%+v", st)
	}
}

func TestApplyColorsAndArtExceptions(t *testing.T) {
	p := setup(t, comfy)
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Colors = map[string]string{"accent": "#112233"}; c.UI.ArtFile = "cd" })
	writeSkin(t, "tint", "theme: {name: gruvbox, colors: {text: \"#ffffff\"}}\n")
	Apply("tint")
	if c := utils.GetConfig().Theme.Colors; !reflect.DeepEqual(c, map[string]string{"text": "#ffffff"}) {
		t.Fatalf("colours are replaced as a whole: %v", c)
	}
	if body := read(t, p); strings.Contains(body, "112233") || !strings.Contains(body, `text: '#ffffff'`) {
		t.Fatalf("config.yml:\n%s", body)
	}
	// Exception 2: the art cassette without art clears ui.art_file.
	writeSkin(t, "covers", "ui: {cassette: art}\n")
	Apply("covers")
	if utils.GetConfig().UI.ArtFile != "" || strings.Contains(read(t, p), "art_file") {
		t.Fatalf("art_file stayed:\n%s", read(t, p))
	}
	// So does any other cassette; the old value stays in your look.
	setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile = "cd" })
	writeSkin(t, "calm", "ui: {cassette: minimal}\n")
	Apply("calm")
	if utils.GetConfig().UI.ArtFile != "" {
		t.Fatal("art_file stayed under a cassette that ignores it")
	}
	// A skin without a cassette leaves it.
	setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile = "cd" })
	writeSkin(t, "mute", "theme: {name: nord}\n")
	Apply("mute")
	if utils.GetConfig().UI.ArtFile != "cd" {
		t.Fatal("art_file cleared by a skin without a cassette")
	}
}

func TestApplyArtReferences(t *testing.T) {
	p := setup(t, "")
	art := b64(pngBytes(t, 4, 4))
	writeSkin(t, "packed", "ui: {cassette: art}\nart: {type: png, data: "+art+"}\n")
	writeSkin(t, "piece", "ui: {cassette: art, art_file: vinyl}\n")
	Apply("packed")
	if got := utils.GetConfig().UI.ArtFile; got != "skin:packed" || !strings.Contains(read(t, p), "art_file: skin:packed") {
		t.Fatalf("art_file %q:\n%s", got, read(t, p))
	}
	if f, err := ResolveArt("skin:packed"); err != nil || f.Image == nil {
		t.Fatalf("%v", err)
	}
	if st := Current(); st.Label() != "packed" {
		t.Fatalf("%+v", st)
	}
	Apply("piece")
	if got := utils.GetConfig().UI.ArtFile; got != "vinyl" {
		t.Fatalf("art_file %q", got)
	}
	// Saving the look that uses the reference packs the art again.
	Apply("packed")
	if err := Save("copy", FromConfig(utils.GetConfig())); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("copy"); s.Art == nil || s.ArtFile != nil {
		t.Fatalf("%+v", s.Look)
	}
	if _, err := ResolveArt("/etc/passwd"); err == nil {
		t.Fatal("resolved a path")
	}
}

func TestApplyFailedWriteKeepsMemory(t *testing.T) {
	p := setup(t, "")
	os.MkdirAll(p, 0o755) // config.yml is a directory: the write fails
	writeSkin(t, "x", "theme: {name: nord}\n")
	_, err := Apply("x")
	if err == nil {
		t.Fatal("no error")
	}
	if utils.GetConfig().Theme.Name != "nord" {
		t.Fatal("memory not updated")
	}
	if Current().Label() != "x" {
		t.Fatalf("state not kept: %+v", Current())
	}
}

func TestApplyUnknownAndBrokenSkin(t *testing.T) {
	setup(t, "")
	if _, err := Apply("missing"); err == nil {
		t.Fatal("applied a missing skin")
	}
	writeSkin(t, "newer", "skin: 3\n")
	if _, err := Apply("newer"); err == nil {
		t.Fatal("applied a newer format")
	}
	if utils.GetConfig().Theme.Name != "default" || Current().Label() != "default" {
		t.Fatal("a failed apply changed things")
	}
}

func TestCurrentChangedAndYours(t *testing.T) {
	setup(t, "")
	writeSkin(t, "a", "theme: {name: nord}\nlyrics: {layout: wrap}\n")
	if Current().Label() != "default" {
		t.Fatalf("%+v", Current())
	}
	Apply("a")
	// Personal settings are not part of the look.
	setConfig(t, func(c *utils.AppConfig) { c.Lyrics.Enabled = true; c.UI.PanelWidth = "wide" })
	if Current().Label() != "a" {
		t.Fatalf("personal settings count as change: %+v", Current())
	}
	setConfig(t, func(c *utils.AppConfig) { c.Lyrics.Layout = "wide" })
	if got := Current().Label(); got != "a (changed)" {
		t.Fatal(got)
	}
	setConfig(t, func(c *utils.AppConfig) {
		c.Lyrics.Layout = "wrap"
		c.Theme.Colors = map[string]string{"accent": "#123456"}
	})
	if got := Current().Label(); got != "a (changed)" {
		t.Fatalf("colours on a skin without colours: %s", got)
	}
}

func TestFreshStateWithHandEditedConfigIsYours(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "dracula" })
	if st := Current(); !st.Yours || st.Label() != "your look" {
		t.Fatalf("%+v", st)
	}
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "default" })
	if Current().Label() != "default" {
		t.Fatal("equal to default is default")
	}
}

func TestSteppingOffStoresYourLook(t *testing.T) {
	p := setup(t, comfy)
	writeSkin(t, "b", "theme: {name: nord}\nui: {cassette: minimal}\n")
	setConfig(t, func(c *utils.AppConfig) {
		c.Theme.Name, c.Theme.Colors, c.UI.ArtFile = "mono", map[string]string{"accent": "#112233"}, "cd"
		c.Visualizer.Color, c.Lyrics.MaxLines = "rainbow", 7
	})
	before := FromConfig(utils.GetConfig())
	if _, err := Apply("b"); err != nil {
		t.Fatal(err)
	}
	if st := loadState(); st.Yours == nil || !reflect.DeepEqual(*st.Yours, before) {
		t.Fatalf("not stored: %+v", st.Yours)
	}
	if err := ApplyYours(); err != nil {
		t.Fatal(err)
	}
	if got := FromConfig(utils.GetConfig()); !reflect.DeepEqual(got, before) {
		t.Fatalf("not exact:\n%+v\n%+v", got, before)
	}
	if Current().Label() != "your look" {
		t.Fatalf("%+v", Current())
	}
	body := read(t, p)
	if !strings.Contains(body, "#112233") || !strings.Contains(body, "art_file: cd") {
		t.Fatalf("config.yml:\n%s", body)
	}
}

func TestYoursNewestWinsAndCleanSkinStoresNothing(t *testing.T) {
	setup(t, "")
	writeSkin(t, "b", "theme: {name: nord}\n")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "dracula" })
	Apply("b") // stores dracula
	Apply("default")
	if st := loadState(); *st.Yours.ThemeName != "dracula" {
		t.Fatalf("a clean skin replaced your look: %v", *st.Yours.ThemeName)
	}
	Apply("b")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "mono"; c.Lyrics.MaxLines = 9 }) // b (changed)
	Apply("default")
	if st := loadState(); *st.Yours.ThemeName != "mono" || *st.Yours.LyricsMaxLines != 9 {
		t.Fatalf("newest look not stored: %+v", st.Yours)
	}
}

func TestYoursClearsKeysItDidNotHave(t *testing.T) {
	p := setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "dracula" }) // no colours, no art_file
	writeSkin(t, "c", "theme: {name: nord, colors: {accent: \"#000001\"}}\nui: {cassette: art, art_file: cd}\n")
	Apply("c")
	if err := ApplyYours(); err != nil {
		t.Fatal(err)
	}
	cfg := utils.GetConfig()
	if cfg.Theme.Colors != nil || cfg.UI.ArtFile != "" || cfg.UI.Cassette != "classic" {
		t.Fatalf("%+v", cfg)
	}
	if body := read(t, p); strings.Contains(body, "colors") || strings.Contains(body, "art_file") {
		t.Fatalf("config.yml:\n%s", body)
	}
}

func TestApplyYoursWithoutOne(t *testing.T) {
	setup(t, "")
	// Current is the default, so nothing is stored and nothing can be restored.
	if err := ApplyYours(); err == nil {
		t.Fatal("restored a look that does not exist")
	}
}

func TestYoursSurvivesRestart(t *testing.T) {
	setup(t, "")
	writeSkin(t, "b", "theme: {name: nord}\n")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "dracula" })
	Apply("b")
	utils.SetConfig(utils.DefaultConfig()) // a restart reads config.yml; here the skin's values are lost
	if st := loadState(); st.Yours == nil || *st.Yours.ThemeName != "dracula" {
		t.Fatalf("%+v", st.Yours)
	}
}

func TestStep(t *testing.T) {
	setup(t, "")
	writeSkin(t, "a", "theme: {name: nord}\n")
	writeSkin(t, "broken", "skin: 9\n")
	label := func() string { return Current().Label() }
	if label() != "default" {
		t.Fatal(label())
	}
	for range builtinOrder { // past the built-in skins to the first of the user's
		Step(1)
	}
	if label() != "a" {
		t.Fatal(label())
	}
	Step(1) // wraps; no look of yours yet
	if label() != "default" {
		t.Fatal(label())
	}
	Step(-1)
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "mono" })
	if label() != "a (changed)" {
		t.Fatal(label())
	}
	Step(1) // a (changed) is not saved: it becomes your look, which is last
	if label() != "your look" {
		t.Fatal(label())
	}
	Step(1)
	if label() != "default" {
		t.Fatal(label())
	}
	Step(-1)
	if label() != "your look" || utils.GetConfig().Theme.Name != "mono" {
		t.Fatal(label())
	}
}

func TestColorsFromSkin(t *testing.T) {
	p := setup(t, "")
	writeSkin(t, "tint", "theme: {name: nord, colors: {accent: \"#aabbcc\"}}\n")
	if ColorsFromSkin() {
		t.Fatal("no skin applied")
	}
	Apply("tint")
	if !ColorsFromSkin() {
		t.Fatal("colours of the applied skin not recognised")
	}
	// The user adds their own colour: now they are not the skin's.
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Colors = map[string]string{"accent": "#aabbcc", "text": "#000000"} })
	if ColorsFromSkin() {
		t.Fatal("hand-written colours taken for the skin's")
	}
	if dropped, _ := DropSkinColors(); dropped {
		t.Fatal("dropped hand-written colours")
	}
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Colors = map[string]string{"accent": "#aabbcc"} })
	if dropped, err := DropSkinColors(); !dropped || err != nil {
		t.Fatalf("%v %v", dropped, err)
	}
	if utils.GetConfig().Theme.Colors != nil || strings.Contains(read(t, p), "aabbcc") {
		t.Fatalf("colours stayed:\n%s", read(t, p))
	}
}

func TestResetAllKeepsYourLook(t *testing.T) {
	p := setup(t, comfy)
	setConfig(t, func(c *utils.AppConfig) {
		c.Theme.Name, c.Theme.Colors, c.UI.ArtFile = "mono", map[string]string{"accent": "#112233"}, "cd"
	})
	old := FromConfig(utils.GetConfig())
	if err := settings.ResetAll(); err != nil {
		t.Fatal(err)
	}
	if body := read(t, p); strings.Contains(body, "colors") || strings.Contains(body, "art_file") {
		t.Fatalf("config.yml:\n%s", body)
	}
	if st := loadState(); st.Yours == nil || !reflect.DeepEqual(*st.Yours, old) {
		t.Fatalf("old look not kept: %+v", st.Yours)
	}
	if Current().Label() != "default" {
		t.Fatalf("%+v", Current())
	}
	if err := ApplyYours(); err != nil || utils.GetConfig().Theme.Name != "mono" || utils.GetConfig().UI.ArtFile != "cd" {
		t.Fatalf("%v %+v", err, utils.GetConfig().UI)
	}
}

func TestAdoptAfterSave(t *testing.T) {
	setup(t, "")
	pic := filepath.Join(t.TempDir(), "p.png")
	os.WriteFile(pic, pngBytes(t, 4, 4), 0o644)
	setConfig(t, func(c *utils.AppConfig) { c.UI.Cassette, c.UI.ArtFile, c.Theme.Name = "art", pic, "nord" })
	if err := Save("mine", FromConfig(utils.GetConfig())); err != nil {
		t.Fatal(err)
	}
	if err := Adopt("mine"); err != nil {
		t.Fatal(err)
	}
	if utils.GetConfig().UI.ArtFile != "skin:mine" || Current().Label() != "mine" {
		t.Fatalf("%q %+v", utils.GetConfig().UI.ArtFile, Current())
	}
}
