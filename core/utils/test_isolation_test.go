package utils

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestInitConfigIsDefault fails if a test binary loaded the developer's config
// or points its state, cache or config dirs outside the temp dir.
func TestInitConfigIsDefault(t *testing.T) {
	if !reflect.DeepEqual(GetConfig(), DefaultConfig()) {
		t.Fatalf("package-init config is not the default config: %+v", GetConfig())
	}
	for _, d := range []string{ConfigDir(), os.Getenv("XDG_STATE_HOME"), os.Getenv("XDG_CACHE_HOME")} {
		if !strings.HasPrefix(d, os.TempDir()) {
			t.Fatalf("%q is outside the temp dir", d)
		}
	}
}

// TestTestBinaryIgnoresUserConfig runs the guard in a subprocess whose
// XDG_CONFIG_HOME holds a non-default config.
func TestTestBinaryIgnoresUserConfig(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns go test")
	}
	xdg := t.TempDir()
	dir := filepath.Join(xdg, "crazyspotify")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "log_level: DEBUG\nlyrics: {enabled: true, layout: wide}\ntheme: {name: gruvbox}\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-count=1", "-run", "^TestInitConfigIsDefault$", ".")
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+xdg)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("test binary picked up user config: %v\n%s", err, out)
	}
}

// TestTestBinaryClearsSkinsDir runs the guard in a subprocess that inherits SKINS_DIR.
func TestTestBinaryClearsSkinsDir(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns go test")
	}
	cmd := exec.Command("go", "test", "-count=1", "-run", "^TestSkinsEnvCleared$", ".")
	cmd.Env = append(os.Environ(), "SKINS_DIR=/home/someone/skins")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("test binary kept SKINS_DIR: %v\n%s", err, out)
	}
}

func TestSkinsEnvCleared(t *testing.T) {
	if v := os.Getenv("SKINS_DIR"); v != "" {
		t.Fatalf("SKINS_DIR = %q", v)
	}
	if !strings.HasPrefix(SkinsDir(), os.TempDir()) {
		t.Fatalf("skins dir %q is outside the temp dir", SkinsDir())
	}
}
