package art

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

func noise(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	n := uint32(1)
	for y := range h {
		for x := range w {
			n = n*1664525 + 1013904223
			img.SetRGBA(x, y, color.RGBA{uint8(n >> 24), uint8(n >> 16), uint8(n >> 8), 255})
		}
	}
	return img
}

// chunks splits a transmission into each command's options and payload.
func chunks(t *testing.T, seq string) (opts, payloads []string) {
	t.Helper()
	for _, part := range strings.SplitAfter(seq, "\x1b\\") {
		if part == "" {
			continue
		}
		body, ok := strings.CutPrefix(strings.TrimSuffix(part, "\x1b\\"), "\x1b_G")
		if !ok {
			t.Fatalf("not a graphics command: %q", part)
		}
		o, p, _ := strings.Cut(body, ";")
		opts, payloads = append(opts, o), append(payloads, p)
	}
	return opts, payloads
}

func TestTransmit(t *testing.T) {
	seq, err := Transmit(noise(64, 64), 181, 24, 12)
	if err != nil {
		t.Fatal(err)
	}
	opts, payloads := chunks(t, seq)
	if len(opts) < 2 {
		t.Fatalf("%d chunks", len(opts))
	}
	for _, want := range []string{"a=T", "U=1", "q=2", "i=181", "c=24", "r=12", "f=100", "m=1"} {
		if !strings.Contains(","+opts[0]+",", ","+want+",") {
			t.Errorf("first chunk %q lacks %s", opts[0], want)
		}
	}
	for i, p := range payloads {
		if p == "" || len(p) > 4096 {
			t.Fatalf("chunk %d has %d bytes", i, len(p))
		}
		if i > 0 && !strings.Contains(opts[i], "q=2") {
			t.Errorf("chunk %d is not quiet: %q", i, opts[i])
		}
	}
	if last := opts[len(opts)-1]; !strings.Contains(last, "m=0") {
		t.Errorf("last chunk %q", last)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.Join(payloads, ""))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("payload: %v", err)
	}
}

func TestTransmitDownscales(t *testing.T) {
	seq, err := Transmit(noise(1000, 500), 181, 24, 12)
	if err != nil {
		t.Fatal(err)
	}
	_, payloads := chunks(t, seq)
	raw, err := base64.StdEncoding.DecodeString(strings.Join(payloads, ""))
	if err != nil {
		t.Fatal(err)
	}
	c, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || c.Width != 480 || c.Height != 240 {
		t.Fatalf("sent %dx%d, %v", c.Width, c.Height, err)
	}
}

func TestDeleteSequence(t *testing.T) {
	if got, want := Delete(181), "\x1b_Ga=d,d=I,i=181,q=2\x1b\\"; got != want {
		t.Fatalf("got %q", got)
	}
}

// Each placeholder must be one cell, or the picture shears and the layout moves.
func TestPlaceholdersAreOneCellEach(t *testing.T) {
	got := Placeholders(181, 24, 12)
	lines := strings.Split(got, "\n")
	if len(lines) != 12 {
		t.Fatalf("%d lines", len(lines))
	}
	for row, line := range lines {
		for name, w := range map[string]int{"lipgloss": lipgloss.Width(line), "wc": ansi.StringWidthWc(line), "grapheme": ansi.StringWidth(line)} {
			if w != 24 {
				t.Fatalf("row %d: %s width %d", row, name, w)
			}
		}
		for _, method := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
			buf := uv.NewScreenBuffer(24, 1)
			buf.Method = method
			uv.NewStyledString(line).Draw(buf, buf.Bounds())
			for col := range 24 {
				c := buf.CellAt(col, 0)
				want := string([]rune{kitty.Placeholder, kitty.Diacritic(row), kitty.Diacritic(col)})
				if c.Content != want || c.Width != 1 || c.Style.Fg != ansi.IndexedColor(181) {
					t.Fatalf("%v row %d col %d: %q width %d fg %v", method, row, col, c.Content, c.Width, c.Style.Fg)
				}
			}
		}
	}
	// The compositor keeps them, also beside an overlay.
	out := lipgloss.NewCompositor(lipgloss.NewLayer(got), lipgloss.NewLayer("####").X(10).Y(0)).Render()
	first := strings.Split(out, "\n")[0]
	if n := strings.Count(first, string(kitty.Placeholder)); n != 20 || !strings.Contains(first, "38;5;181") {
		t.Fatalf("composited: %d placeholders in %q", n, first)
	}
}

// The terminal blends the picture with the cells behind it, so a downscaled one
// must keep its alpha, as a small one does.
func TestTransmitDownscaleKeepsAlpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 960, 320))
	for y := range 320 {
		for x := range 960 {
			a := []uint8{0, 128, 255}[x/320]
			img.SetNRGBA(x, y, color.NRGBA{200, 100, 50, a})
		}
	}
	seq, err := Transmit(img, 181, 24, 12)
	if err != nil {
		t.Fatal(err)
	}
	_, payloads := chunks(t, seq)
	raw, err := base64.StdEncoding.DecodeString(strings.Join(payloads, ""))
	if err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(bytes.NewReader(raw))
	if err != nil || got.Bounds().Dx() != 480 {
		t.Fatalf("payload: %v", err)
	}
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
	for x, want := range map[int]color.NRGBA{80: {}, 240: {200, 100, 50, 128}, 400: {200, 100, 50, 255}} {
		c := color.NRGBAModel.Convert(got.At(x, 80)).(color.NRGBA)
		if c.A != want.A || !near(c.R, want.R) || !near(c.G, want.G) || !near(c.B, want.B) {
			t.Errorf("x=%d: %v, want %v", x, c, want)
		}
	}
}
