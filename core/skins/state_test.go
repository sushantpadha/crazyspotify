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

func TestChangedCoversKeysTheSkinLeavesOut(t *testing.T) {
	setup(t, "")
	writeSkin(t, "a", "theme: {name: nord}\n")
	Apply("a")
	for name, mut := range map[string]func(*utils.AppConfig){
		"cassette": func(c *utils.AppConfig) { c.UI.Cassette = "minimal" },
		"viz":      func(c *utils.AppConfig) { c.Visualizer.Enabled = false },
		"colours":  func(c *utils.AppConfig) { c.Theme.Colors = map[string]string{"accent": "#123456"} },
		"art":      func(c *utils.AppConfig) { c.UI.ArtFile = "/x/y.png" },
	} {
		t.Run(name, func(t *testing.T) {
			defer utils.SetConfig(utils.GetConfig())()
			setConfig(t, mut)
			if got := Current().Label(); got != "a (changed)" {
				t.Fatal(got)
			}
		})
	}
	if got := Current().Label(); got != "a" {
		t.Fatal(got)
	}
}

func TestAppliedSkinFileGoneIsYourLook(t *testing.T) {
	setup(t, "")
	p := writeSkin(t, "a", "theme: {name: nord}\n")
	Apply("a")
	os.Remove(p)
	if got := Current().Label(); got != "your look" {
		t.Fatal(got)
	}
}

func TestNoAppliedSkinNeedsFullDefault(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile = "cd" }) // a key the default skin leaves out
	if got := Current().Label(); got != "your look" {
		t.Fatal(got)
	}
}

func TestResetKeepsYourLookOnSecondResetAndCleanSkin(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Name = "dracula" })
	if err := settings.ResetAll(); err != nil {
		t.Fatal(err)
	}
	if *loadState().Yours.ThemeName != "dracula" {
		t.Fatal("not kept")
	}
	if err := settings.ResetAll(); err != nil { // clean default: nothing to keep
		t.Fatal(err)
	}
	if st := loadState(); st.Yours == nil || *st.Yours.ThemeName != "dracula" {
		t.Fatalf("second reset overwrote your look: %+v", st.Yours)
	}
	Apply("grassland")
	if err := settings.ResetAll(); err != nil {
		t.Fatal(err)
	}
	if st := loadState(); *st.Yours.ThemeName != "dracula" {
		t.Fatalf("reset on a clean skin overwrote your look: %v", *st.Yours.ThemeName)
	}
	if Current().Label() != "default" {
		t.Fatal(Current().Label())
	}
}

func TestAnyCassetteWithoutArtClearsArtFile(t *testing.T) {
	p := setup(t, "")
	Apply("grassland")
	Apply("pastel")
	Apply("default")
	if got := utils.GetConfig().UI.ArtFile; got != "" || strings.Contains(read(t, p), "art_file") {
		t.Fatalf("art_file %q:\n%s", got, read(t, p))
	}
	if Current().Label() != "default" {
		t.Fatal(Current().Label())
	}
}

func TestOldArtFileSafeInYourLook(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile = "cd" })
	writeSkin(t, "calm", "ui: {cassette: minimal}\n")
	Apply("calm")
	if utils.GetConfig().UI.ArtFile != "" {
		t.Fatal("not cleared")
	}
	ApplyYours()
	if utils.GetConfig().UI.ArtFile != "cd" {
		t.Fatal("lost")
	}
}

func TestColorsFromSkinUsesTheRecord(t *testing.T) {
	setup(t, "")
	p := writeSkin(t, "tint", "theme: {name: nord, colors: {accent: \"#aabbcc\"}}\n")
	Apply("tint")
	os.WriteFile(p, []byte("skin: 1\ntheme: {name: nord, colors: {accent: \"#000001\"}}\n"), 0o644)
	if !ColorsFromSkin() {
		t.Fatal("the file changed, the record did not")
	}
	// the record goes through your look
	setConfig(t, func(c *utils.AppConfig) { c.Lyrics.MaxLines = 3 })
	Apply("default")
	if ColorsFromSkin() {
		t.Fatal("colours were cleared")
	}
	if err := ApplyYours(); err != nil {
		t.Fatal(err)
	}
	if !ColorsFromSkin() {
		t.Fatal("record lost through your look")
	}
}

func TestSaveAsSkinDoesNotMarkHandColours(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.Theme.Colors = map[string]string{"accent": "#445566"} })
	if err := Save("mine", FromConfig(utils.GetConfig())); err != nil {
		t.Fatal(err)
	}
	if err := Adopt("mine"); err != nil {
		t.Fatal(err)
	}
	if ColorsFromSkin() {
		t.Fatal("hand-written colours marked as the skin's")
	}
}

func TestAdoptWritesOnlyTheArtReference(t *testing.T) {
	p := setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.UI.Cassette, c.UI.ArtFile = "minimal", "/hidden/pic.png" })
	if err := Save("mine", FromConfig(utils.GetConfig())); err != nil {
		t.Fatal(err)
	}
	before := FromConfig(utils.GetConfig())
	if err := Adopt("mine"); err != nil {
		t.Fatal(err)
	}
	if got := FromConfig(utils.GetConfig()); !reflect.DeepEqual(got, before) {
		t.Fatalf("adopt changed the look: %+v", got)
	}
	if _, err := os.Stat(p); err == nil && strings.Contains(read(t, p), "art_file") {
		t.Fatalf("config.yml:\n%s", read(t, p))
	}
	if Current().Label() != "mine" {
		t.Fatal(Current().Label())
	}
	_ = filepath.Join
}

func TestPackArtRules(t *testing.T) {
	setup(t, "")
	png := pngBytes(t, 4, 4)
	cwd := t.TempDir()
	t.Chdir(cwd)
	os.WriteFile(filepath.Join(cwd, "pic.png"), png, 0o644)
	other := pngBytes(t, 8, 8)
	writeSkin(t, "x", "skin: 1\n") // a skin named pic would not matter; the skins dir holds a decoy
	os.WriteFile(filepath.Join(Dir(), "pic.png"), other, 0o644)

	l := func(cassette, art string) Look { return Look{Cassette: &cassette, ArtFile: &art} }
	// art cassette: a bare name is the working directory's, as the app reads it
	if err := Save("a", l("art", "pic.png")); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("a"); s.Art == nil || !reflect.DeepEqual(s.Art.Data, png) {
		t.Fatalf("bare name not read from the working directory: %+v", s.Look)
	}
	// art cassette, unreadable: an error
	if err := Save("b", l("art", "gone.png")); err == nil {
		t.Fatal("unreadable art saved")
	}
	// other cassette: a plain path is not packed
	if err := Save("c", l("minimal", filepath.Join(cwd, "pic.png"))); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("c"); s.Art != nil || s.ArtFile != nil {
		t.Fatalf("a hidden picture was packed: %+v", s.Look)
	}
	// other cassette: a skin: reference keeps its picture, also over itself
	if err := Save("d", l("minimal", "skin:a")); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("d"); s.Art == nil {
		t.Fatal("packed art dropped")
	}
	if err := Save("d", l("minimal", "skin:d")); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("d"); s.Art == nil {
		t.Fatal("saving over itself lost the picture")
	}
	// ... and an unreadable reference is dropped silently
	if err := Save("e", l("minimal", "skin:ghost")); err != nil {
		t.Fatal(err)
	}
	if s, _ := Load("e"); s.Art != nil || s.ArtFile != nil {
		t.Fatalf("%+v", s.Look)
	}
}

func TestAdoptPackedArtWritesReference(t *testing.T) {
	setup(t, "")
	setConfig(t, func(c *utils.AppConfig) { c.UI.Cassette, c.UI.ArtFile = "art", "/x.png" })
	if err := Save("mine", Look{Cassette: ptr("art"), Art: &Art{Type: "png", Data: pngBytes(t, 4, 4)}}); err != nil {
		t.Fatal(err)
	}
	if err := Adopt("mine"); err != nil {
		t.Fatal(err)
	}
	if utils.GetConfig().UI.ArtFile != "skin:mine" || Current().Label() != "mine" {
		t.Fatalf("%q %s", utils.GetConfig().UI.ArtFile, Current().Label())
	}
}

func TestColoursAreWrittenInSortedOrder(t *testing.T) {
	p := setup(t, "")
	writeSkin(t, "many", "theme: {name: nord, colors: {text: \"#000003\", accent: \"#000001\", muted: \"#000002\", link: \"#000004\"}}\n")
	for range 5 { // map order is random: one run would pass by luck
		os.Remove(p)
		if _, err := Apply("many"); err != nil {
			t.Fatal(err)
		}
		b := read(t, p)
		last := -1
		for _, k := range []string{"accent:", "link:", "muted:", "text:"} {
			i := strings.Index(b, k)
			if i < 0 || i < last {
				t.Fatalf("not sorted:\n%s", b)
			}
			last = i
		}
	}
}
