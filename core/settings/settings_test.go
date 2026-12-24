package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/state"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// setup points the config and state dirs at temp dirs and returns config.yml's path.
func setup(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state"))
	t.Cleanup(utils.SetConfig(utils.DefaultConfig()))
	path := utils.ConfigPath()
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetKeepsCommentsAndOrder(t *testing.T) {
	path := setup(t, "# my config\nauth:\n  client_id: abc # keep me\ntheme:\n  name: default # pick one\n  colors:\n    accent: \"#112233\"\nlibrespot:\n  port: 4040\n")
	if err := Set("theme.name", "gruvbox"); err != nil {
		t.Fatal(err)
	}
	if err := Set("lyrics.enabled", true); err != nil { // parent map missing
		t.Fatal(err)
	}
	if err := Set("librespot.volume-step", 10); err != nil {
		t.Fatal(err)
	}
	want := "# my config\nauth:\n  client_id: abc # keep me\ntheme:\n  name: gruvbox # pick one\n  colors:\n    accent: \"#112233\"\nlibrespot:\n  port: 4040\n  volume-step: 10\nlyrics:\n  enabled: true\n"
	if got := read(t, path); got != want {
		t.Fatalf("config.yml:\n%s\nwant:\n%s", got, want)
	}
	if got := utils.GetConfig(); got.Theme.Name != "gruvbox" || !got.Lyrics.Enabled || got.Librespot.VolumeStep != 10 {
		t.Fatalf("in-memory config not updated: %+v", got)
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestSetCreatesMissingFile(t *testing.T) {
	path := setup(t, "")
	if err := Set("history.enabled", false); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "history:\n  enabled: false\n" {
		t.Fatalf("got %q", got)
	}
}

func TestSetWriteFailureKeepsMemory(t *testing.T) {
	path := setup(t, "")
	if err := os.MkdirAll(path, 0o755); err != nil { // config.yml is a directory
		t.Fatal(err)
	}
	if err := Set("session.resume", false); err == nil {
		t.Fatal("want a write error")
	}
	if utils.GetConfig().Session.Resume {
		t.Fatal("in-memory change lost")
	}
}

func TestResetAllRemovesKeys(t *testing.T) {
	path := setup(t, "# c\nauth:\n  client_id: abc\ntheme:\n  name: mono\n  colors:\n    accent: \"#112233\"\nui:\n  art_file: cd\nlyrics:\n  enabled: true\n  provider: lrclib\nsession:\n  resume: false\n")
	cfg := utils.GetConfig()
	cfg.Theme.Name, cfg.Lyrics.Enabled, cfg.Session.Resume = "mono", true, false
	cfg.Theme.Colors, cfg.UI.ArtFile = map[string]string{"accent": "#112233"}, "cd"
	utils.SetConfig(cfg)
	if err := ResetAll(); err != nil {
		t.Fatal(err)
	}
	want := "# c\nauth:\n  client_id: abc\nlyrics:\n  provider: lrclib\n"
	if got := read(t, path); got != want {
		t.Fatalf("config.yml:\n%s\nwant:\n%s", got, want)
	}
	if got := utils.GetConfig(); got.Theme.Name != "default" || got.Lyrics.Enabled || !got.Session.Resume || got.Theme.Colors != nil || got.UI.ArtFile != "" {
		t.Fatalf("not reset in memory: %+v", got)
	}
}

func TestNext(t *testing.T) {
	theme, _ := Find("theme.name")
	if got := theme.Next("green-screen", 1); got != "default" {
		t.Fatalf("wrap: %v", got)
	}
	if got := theme.Next("default", -1); got != "green-screen" {
		t.Fatalf("wrap back: %v", got)
	}
	seek, _ := Find("librespot.seek-step-ms")
	if got := seek.Next(30000, 1); got != 30000 {
		t.Fatalf("max: %v", got)
	}
	if got := seek.Next(5000, -1); got != 4000 {
		t.Fatalf("step: %v", got)
	}
}

func saveLegacy(t *testing.T, file string, off bool) {
	t.Helper()
	if err := state.Save(file, legacyState{Off: &off}); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateLegacy(t *testing.T) {
	t.Run("on with no config key", func(t *testing.T) {
		path := setup(t, "")
		saveLegacy(t, "lyrics.json", false)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(read(t, path), "lyrics:\n  enabled: true") || !utils.GetConfig().Lyrics.Enabled {
			t.Fatalf("lyrics not carried over:\n%s", read(t, path))
		}
		dir, _ := state.Dir()
		if _, err := os.Stat(filepath.Join(dir, "lyrics.json")); err == nil {
			t.Fatal("legacy file left behind")
		}
	})
	t.Run("off beats an explicit on", func(t *testing.T) {
		path := setup(t, "visualizer:\n  enabled: true # hi\n")
		cfg := utils.GetConfig()
		cfg.Visualizer.Enabled = true
		utils.SetConfig(cfg)
		saveLegacy(t, "visualizer.json", true)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != "visualizer:\n  enabled: false # hi\n" {
			t.Fatalf("got %q", got)
		}
	})
	t.Run("no legacy file", func(t *testing.T) {
		path := setup(t, "")
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); err == nil || utils.GetConfig().Lyrics.Enabled {
			t.Fatal("nothing should change")
		}
	})
	t.Run("config key wins over saved on", func(t *testing.T) {
		path := setup(t, "lyrics:\n  enabled: false\n")
		saveLegacy(t, "lyrics.json", false)
		if err := MigrateLegacy(); err != nil {
			t.Fatal(err)
		}
		if got := read(t, path); got != "lyrics:\n  enabled: false\n" {
			t.Fatalf("got %q", got)
		}
	})
}

func TestLyricsSettings(t *testing.T) {
	setup(t, "")
	layout, ok := Find("lyrics.layout")
	if !ok || layout.Kind != Choice || layout.Note == "" {
		t.Fatalf("layout setting = %+v", layout)
	}
	if got := layout.Next("truncate", 1); got != "wrap" {
		t.Fatalf("next = %v", got)
	}
	lines, ok := Find("lyrics.max_lines")
	if !ok || lines.Kind != Int {
		t.Fatalf("lines setting = %+v", lines)
	}
	if got := lines.Next(0, -1); got != 0 {
		t.Fatalf("min = %v", got)
	}
	if got := lines.Next(20, 1); got != 20 {
		t.Fatalf("max = %v", got)
	}
	if err := Set("lyrics.layout", "wrap"); err != nil {
		t.Fatal(err)
	}
	if err := Set("lyrics.max_lines", 4); err != nil {
		t.Fatal(err)
	}
	cfg := utils.GetConfig()
	if cfg.Lyrics.Layout != "wrap" || cfg.Lyrics.MaxLines != 4 || layout.Get(cfg) != "wrap" || lines.Get(cfg) != 4 {
		t.Fatalf("not applied: %+v", cfg.Lyrics)
	}
	if err := ResetAll(); err != nil {
		t.Fatal(err)
	}
	if cfg = utils.GetConfig(); cfg.Lyrics.Layout != "truncate" || cfg.Lyrics.MaxLines != 0 {
		t.Fatalf("not reset: %+v", cfg.Lyrics)
	}
}

func TestSaveThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "config.yml")
	link := filepath.Join(dir, "cfg", "config.yml")
	for _, d := range []string{filepath.Dir(target), filepath.Dir(link)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(target, []byte("a: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	set := func(n *node) { n.set("b", 2) }
	if err := editFile(link, set); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link replaced: %v %v", fi, err)
	}
	got, _ := os.ReadFile(target)
	if !strings.Contains(string(got), "b: 2") {
		t.Fatalf("target not updated: %q", got)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode changed: %v", fi.Mode())
	}

	// dangling link: the target is created
	target2 := filepath.Join(dir, "dotfiles", "new.yml")
	link2 := filepath.Join(dir, "cfg", "new.yml")
	if err := os.Symlink(target2, link2); err != nil {
		t.Fatal(err)
	}
	if err := editFile(link2, set); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link2); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("dangling link replaced: %v %v", fi, err)
	}
	if got, _ := os.ReadFile(target2); !strings.Contains(string(got), "b: 2") {
		t.Fatalf("dangling target not written: %q", got)
	}
}
