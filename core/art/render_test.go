package art

import (
	"flag"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

var update = flag.Bool("update", false, "rewrite golden files")

// testImage is w by h: red rises to the right, green downwards, and the lower
// right quarter is transparent.
func testImage(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			a := uint8(255)
			if x >= w/2 && y >= h/2 {
				a = 0
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(x * 255 / w), uint8(y * 255 / h), 128, a})
		}
	}
	return img
}

func solid(w, h int, c color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	return img
}

func assertGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("%s differs:\ngot:\n%q\nwant:\n%q", name, got, want)
	}
}

func TestBlocksGolden(t *testing.T) {
	// Wider than the slot, so rows are padded above and below.
	got := Blocks(testImage(96, 64), 12, 6, color.RGBA{0, 0, 40, 255})
	assertGolden(t, "blocks.golden", got)
}

func TestRampGolden(t *testing.T) {
	assertGolden(t, "ramp.golden", Ramp(testImage(96, 64), 12, 6, nil))
}

// painted returns the plain rows with every drawn cell as '#'.
func painted(s string) []string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.NewReplacer("▀", "#", "▄", "#", "@", "#").Replace(l)
	}
	return lines
}

func TestFitDoesNotStretch(t *testing.T) {
	white := color.White
	tests := []struct {
		name string
		w, h int
		want []string
	}{
		{"square", 50, 50, []string{"####", "####"}},
		{"tall", 40, 80, []string{" ## ", " ## "}},
		{"very wide", 400, 4, []string{"####", "    "}},
		{"very tall", 4, 400, []string{" #  ", " #  "}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 4x2 cells are 4x4 pixels.
			for name, out := range map[string]string{
				"blocks": Blocks(solid(tt.w, tt.h, white), 4, 2, nil),
				"ramp":   Ramp(solid(tt.w, tt.h, white), 4, 2, nil),
			} {
				if got := painted(out); strings.Join(got, "|") != strings.Join(tt.want, "|") {
					t.Errorf("%s = %q, want %q", name, got, tt.want)
				}
			}
		})
	}
	// 2:1 in a 4x2 slot covers the middle two pixel rows: the lower half of
	// the first cell row and the upper half of the second.
	got := ansi.Strip(Blocks(solid(80, 40, white), 4, 2, nil))
	if got != "▄▄▄▄\n▀▀▀▀" {
		t.Errorf("wide = %q", got)
	}
}

func TestBlocksLines(t *testing.T) {
	for _, size := range [][2]int{{24, 12}, {40, 12}, {12, 20}, {1, 1}} {
		for _, img := range []image.Image{testImage(300, 300), testImage(3, 2), testImage(30, 200)} {
			lines := strings.Split(Blocks(img, size[0], size[1], nil), "\n")
			if len(lines) != size[1] {
				t.Fatalf("%v: %d lines", size, len(lines))
			}
			for _, l := range lines {
				if w := ansi.StringWidth(l); w != size[0] {
					t.Fatalf("%v: width %d in %q", size, w, l)
				}
				if !strings.HasSuffix(l, "\x1b[0m") {
					t.Fatalf("%v: no reset at the end of %q", size, l)
				}
			}
		}
	}
}

func TestAlphaIsCompositedOverBackground(t *testing.T) {
	half := solid(4, 8, color.NRGBA{255, 0, 0, 128})
	if got, want := Blocks(half, 1, 1, color.RGBA{0, 0, 255, 255}), "\x1b[0;38;2;128;0;127;48;2;128;0;127m▀\x1b[0m"; got != want {
		t.Errorf("over blue = %q, want %q", got, want)
	}
	if got, want := Blocks(half, 1, 1, nil), "\x1b[0;38;2;128;0;0;48;2;128;0;0m▀\x1b[0m"; got != want {
		t.Errorf("over black = %q, want %q", got, want)
	}
}

func TestBoxFilterAverages(t *testing.T) {
	img := image.NewGray(image.Rect(10, 10, 14, 18)) // bounds need not start at 0
	for y := 10; y < 18; y++ {
		for x := 10; x < 14; x++ {
			img.SetGray(x, y, color.Gray{uint8((x + y) % 2 * 200)})
		}
	}
	if got, want := Blocks(img, 1, 1, nil), "\x1b[0;38;2;100;100;100;48;2;100;100;100m▀\x1b[0m"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRampIsPlainASCII(t *testing.T) {
	if got := Ramp(solid(4, 4, color.Black), 2, 1, nil); got != "  " {
		t.Errorf("black = %q", got)
	}
	if got := Ramp(solid(4, 4, color.White), 2, 1, nil); got != "@@" {
		t.Errorf("white = %q", got)
	}
	for _, r := range Ramp(testImage(300, 300), 24, 12, nil) {
		if r != '\n' && (r < ' ' || r > '~') {
			t.Fatalf("non-ASCII or control rune %q", r)
		}
	}
}

func TestNothingToDraw(t *testing.T) {
	img := testImage(4, 4)
	for _, got := range []string{
		Blocks(nil, 4, 4, nil),
		Blocks(img, 0, 4, nil),
		Blocks(img, 4, -1, nil),
		Blocks(image.NewRGBA(image.Rectangle{}), 4, 4, nil),
		Ramp(nil, 4, 4, nil),
	} {
		if got != "" {
			t.Errorf("got %q, want empty", got)
		}
	}
}

func BenchmarkBlocks(b *testing.B) {
	img := image.NewYCbCr(image.Rect(0, 0, 300, 300), image.YCbCrSubsampleRatio420)
	for b.Loop() {
		Blocks(img, 24, 12, nil)
	}
}

func TestInvertedRampMakesDarkDense(t *testing.T) {
	for _, tc := range []struct {
		c    color.Color
		want string
	}{{color.Black, "@"}, {color.White, " "}} {
		img := image.NewRGBA(image.Rect(0, 0, 2, 4))
		draw.Draw(img, img.Rect, image.NewUniform(tc.c), image.Point{}, draw.Src)
		if got := InvertedRamp(img, 2, 2, nil); got != tc.want+tc.want+"\n"+tc.want+tc.want {
			t.Errorf("%v: %q", tc.c, got)
		}
	}
}
