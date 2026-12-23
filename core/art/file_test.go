package art

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func write(t *testing.T, name string, body []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, body, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestReadFile(t *testing.T) {
	f, err := ReadFile(write(t, "a.PNG", pngOf(t, 4, 4)))
	if err != nil || f.Image == nil || f.Text != nil {
		t.Fatalf("png: %v %+v", err, f)
	}
	for _, name := range []string{"a.txt", "a.ans"} {
		f, err = ReadFile(write(t, name, []byte("hi")))
		if err != nil || f.Text == nil || f.Image != nil {
			t.Fatalf("%s: %v %+v", name, err, f)
		}
	}
}

func TestReadFileExpandsTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "a.txt"), []byte("hi"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile("~/a.txt"); err != nil {
		t.Fatal(err)
	}
}

func TestReadFileRefuses(t *testing.T) {
	dir := t.TempDir()
	sparse := func(name string) string {
		p := filepath.Join(dir, name)
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := f.Truncate(1 << 30); err != nil {
			t.Fatal(err)
		}
		return p
	}
	sub := filepath.Join(dir, "d.txt")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "f.txt")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "z.txt")
	if err := os.Symlink("/dev/zero", link); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing":        filepath.Join(dir, "none.txt"),
		"directory":      sub,
		"FIFO":           fifo,
		"device":         link,
		"sparse text":    sparse("big.txt"),
		"sparse image":   sparse("big.png"),
		"long text":      write(t, "l.ans", []byte(strings.Repeat("x", maxTextBytes+1))),
		"wide image":     write(t, "w.png", pngOf(t, maxSide+1, 1)),
		"not an image":   write(t, "n.png", []byte("hello")),
		"other type":     write(t, "a.gif", []byte("GIF89a")),
		"no extension":   write(t, "art", []byte("hi")),
		"nothing to see": write(t, "e.txt", []byte("\x1b]0;x\x07\n")),
	} {
		if f, err := ReadFile(path); err == nil || f.Image != nil || f.Text != nil {
			t.Errorf("%s: accepted (%v)", name, err)
		}
	}
	if _, err := ReadFile(write(t, "ok.txt", []byte(strings.Repeat("x", maxTextBytes)))); err != nil {
		t.Errorf("a file at the cap: %v", err)
	}
}
