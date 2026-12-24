package skins

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/utils"
)

// setup points config, state and skins at temp dirs. It returns config.yml's path.
func setup(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state"))
	t.Cleanup(utils.SetConfig(utils.DefaultConfig()))
	p := utils.ConfigPath()
	if config != "" {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func b64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// writeSkin writes a skin file; a body without a `skin:` line gets `skin: 1`.
func writeSkin(t *testing.T, name, body string) string {
	t.Helper()
	if !strings.HasPrefix(body, "skin:") {
		body = "skin: 1\n" + body
	}
	p := filepath.Join(Dir(), name+".yml")
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustContain(t *testing.T, list []string, sub string) {
	t.Helper()
	if !strings.Contains(strings.Join(list, "\n"), sub) {
		t.Fatalf("%q not named in %q", sub, list)
	}
}
