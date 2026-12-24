package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/settings"
	"github.com/sushantpadha/crazyspotify/core/state"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

func readConfigYML(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(utils.ConfigPath())
	if err != nil {
		t.Fatalf("config.yml not written: %v", err)
	}
	return string(b)
}

func TestSettingsOpenAndClose(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key(",")
	assertGolden(t, "settings_overlay", h.View())
	h.Key("esc")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu still open after esc:\n%s", h.View())
	}
}

func TestSettingsNotOpenedWhileTyping(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("/")
	h.typeText("a,b")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu opened from the search input:\n%s", h.View())
	}
	if !strings.Contains(h.View(), "a,b") {
		t.Fatalf("comma not typed into search:\n%s", h.View())
	}
	h.Key("esc")
	h.Key("f") // list filter
	h.typeText(",")
	if strings.Contains(h.View(), "Settings") {
		t.Fatalf("menu opened from the filter:\n%s", h.View())
	}
}

func TestSettingsRowKinds(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.openSettings()
	h.Key("down") // lyrics
	h.Key("down") // lyrics layout
	h.Key("down") // lyrics lines
	h.Key("down") // visualizer
	h.Key("down") // visualizer colours
	h.Key("down") // cassette
	h.Key("down") // cover images
	h.Key("down") // panel width
	h.Key("down") // resume
	h.Key("down") // history
	if !utils.GetConfig().History.Enabled {
		t.Fatal("history should start on")
	}
	h.Key("enter") // bool toggles
	if utils.GetConfig().History.Enabled {
		t.Fatal("enter did not toggle history")
	}
	h.Key("down") // seek step
	h.Key("l")
	h.Key("right")
	h.Key("h")
	if got := utils.GetConfig().Librespot.SeekStepMs; got != 6000 {
		t.Fatalf("seek step = %d, want 6000", got)
	}
	h.Key("down") // volume step
	h.Key("space")
	if got := utils.GetConfig().Librespot.VolumeStep; got != 25 {
		t.Fatalf("volume step = %d, want 25", got)
	}
	if !strings.Contains(h.View(), "‹ 25 ›") || !strings.Contains(h.View(), "off") {
		t.Fatalf("menu did not re-render:\n%s", h.View())
	}
	yml := readConfigYML(t)
	for _, want := range []string{"history:\n  enabled: false", "seek-step-ms: 6000", "volume-step: 25"} {
		if !strings.Contains(yml, want) {
			t.Fatalf("config.yml missing %q:\n%s", want, yml)
		}
	}
}

func TestSettingsStepsApplyToTransport(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.openSettings()
	for range 12 {
		h.Key("down")
	}
	h.Key("l") // volume step 20 -> 25
	h.Key("esc")
	if got := utils.GetConfig().Librespot.VolumeStep; got != 25 {
		t.Fatalf("volume step = %d", got)
	}
}

func TestSettingsThemeAppliesLive(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	h.Key("P") // panel open: lists and search get restyled too
	before := h.rawView()
	h.openSettings()
	h.Key("l") // theme: default -> gruvbox
	h.Key("esc")
	assertGolden(t, "settings_theme_gruvbox_120x40.ansi", h.rawView())
	if h.rawView() == before {
		t.Fatal("screen did not change")
	}
	h.openSettings()
	h.Key("h") // back to default: byte-identical to before
	h.Key("esc")
	if h.rawView() != before {
		t.Fatal("default theme not restored after switching back")
	}
	if !strings.Contains(readConfigYML(t), "name: default") {
		t.Fatalf("theme not saved:\n%s", readConfigYML(t))
	}
}

// Every theme can be reached with , and l, and its name fits the row at 80x24.
func TestSettingsChoosesEveryTheme(t *testing.T) {
	for _, wd := range []string{utils.PanelNarrow, utils.PanelWide} {
		t.Run(wd, func(t *testing.T) {
			withUI(t, utils.CassetteClassic, wd)
			h := newHarness(t, 80, 24)
			h.Emit(testSongEvent())
			h.Key("P")
			h.openSettings()
			names := utils.ThemeNames()
			for i := 1; i <= len(names); i++ {
				h.Key("l")
				want := names[i%len(names)] // the last step wraps to default
				v := h.View()
				if !strings.Contains(v, "‹ "+want+" ›") {
					t.Fatalf("row does not show %q in full:\n%s", want, v)
				}
				if lipgloss.Width(v) > 80 || lipgloss.Height(v) > 24 {
					t.Fatalf("%s: %dx%d", want, lipgloss.Width(v), lipgloss.Height(v))
				}
				if got := theme.Current().Name; got != want {
					t.Fatalf("applied theme %q, want %q", got, want)
				}
				if !strings.Contains(readConfigYML(t), "name: "+want) {
					t.Fatalf("%q not saved:\n%s", want, readConfigYML(t))
				}
			}
			h.Key("h") // backwards wraps too
			if got := theme.Current().Name; got != names[len(names)-1] {
				t.Fatalf("h from default gave %q", got)
			}
		})
	}
}

func TestSettingsKeepComments(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config", "crazyspotify", "config.yml")
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("# mine\nauth:\n  client_id: abc\nhistory:\n  enabled: true # why not\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newHarnessIn(t, dir, 120, 40)
	h.openSettings()
	for range 10 {
		h.Key("down")
	}
	h.Key("enter") // history off
	assertGolden(t, "settings_config_yml", readConfigYML(t))
}

func TestSettingsResetAll(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.openSettings()
	h.Key("l") // theme gruvbox
	h.Key("down")
	h.Key("enter") // lyrics on
	if !utils.GetConfig().Lyrics.Enabled {
		t.Fatal("lyrics not on")
	}
	for range 14 {
		h.Key("down")
	}
	h.Key("enter") // reset row asks
	if !strings.Contains(h.View(), "Reset all settings to defaults? y/n") {
		t.Fatalf("no confirm:\n%s", h.View())
	}
	h.Key("n")
	if utils.GetConfig().Theme.Name != "gruvbox" {
		t.Fatal("n reset anyway")
	}
	h.Key("enter")
	h.Key("y")
	cfg := utils.GetConfig()
	if cfg.Theme.Name != "default" || cfg.Lyrics.Enabled {
		t.Fatalf("not reset: %+v", cfg)
	}
	if yml := readConfigYML(t); strings.Contains(yml, "name:") || strings.Contains(yml, "enabled:") {
		t.Fatalf("keys still in config.yml:\n%s", yml)
	}
}

func TestSettingsActionRowHook(t *testing.T) {
	ran := false
	settings.ResetActions() // the app adds its own rows (Clear cache) after this test's
	settings.RegisterAction(settings.Action{ID: "test", Label: "Run test action", Run: func() (string, bool) { ran = true; return "done", false }})
	t.Cleanup(settings.ResetActions)
	h := newHarness(t, 120, 40)
	h.openSettings()
	for range 13 {
		h.Key("down")
	}
	if !strings.Contains(h.View(), "Run test action") {
		t.Fatalf("action row missing:\n%s", h.View())
	}
	h.Key("enter")
	if !ran {
		t.Fatal("action did not run")
	}
}

func TestVisualizerAndLyricsKeysWithPanelOpen(t *testing.T) {
	useFakeCava(t)
	useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("v")
	if utils.GetConfig().Visualizer.Enabled || h.m.visualizer.On() {
		t.Fatal("v did nothing with the panel open")
	}
	h.Key("y")
	if utils.GetConfig().Lyrics.Enabled {
		t.Fatal("y did nothing with the panel open")
	}
	yml := readConfigYML(t)
	for _, want := range []string{"visualizer:\n  enabled: false", "lyrics:\n  enabled: false"} {
		if !strings.Contains(yml, want) {
			t.Fatalf("config.yml missing %q:\n%s", want, yml)
		}
	}
	h.Key("y")
	if !utils.GetConfig().Lyrics.Enabled {
		t.Fatal("second y did not turn lyrics back on")
	}
}

func TestSettingsMigrateLegacyOnStart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state", "crazyspotify"))
	off := false
	if err := state.Save("lyrics.json", struct {
		Off *bool `json:"off"`
	}{&off}); err != nil {
		t.Fatal(err)
	}
	newHarnessIn(t, dir, 120, 40)
	if !strings.Contains(readConfigYML(t), "lyrics:\n  enabled: true") {
		t.Fatalf("legacy lyrics choice not migrated:\n%s", readConfigYML(t))
	}
}

func TestSettingsLyricsNoteShown(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.openSettings()
	h.Key("down")
	if !strings.Contains(h.View(), "lrclib.net") {
		t.Fatalf("lyrics note missing:\n%s", h.View())
	}
}

func TestSettingsInFullHelp(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("?")
	if !strings.Contains(h.View(), ",      settings") {
		t.Fatalf("full help missing the settings key:\n%s", h.View())
	}
}
