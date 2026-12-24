package player

import (
	"image/color"
	"strings"
	"testing"
)

func TestBlockArtIsOurOwn24x24(t *testing.T) {
	if len(blockRows) != blockSize {
		t.Fatalf("%d rows", len(blockRows))
	}
	for y, row := range blockRows {
		if len(row) != blockSize {
			t.Errorf("row %d has %d pixels", y, len(row))
		}
		for _, c := range row {
			if _, ok := blockColours[byte(c)]; !ok {
				t.Errorf("row %d: %q is not in the palette", y, c)
			}
		}
	}
}

// The reels are round and sit evenly in the window.
func TestBlockReels(t *testing.T) {
	var gold [][2]int
	for y, row := range blockRows {
		for x := range len(row) {
			if row[x] == 'Y' {
				gold = append(gold, [2]int{x, y})
			}
		}
	}
	if len(gold) != 2*28 { // 32 pixels round a 2x2 hub, twice
		t.Fatalf("%d gold pixels", len(gold))
	}
	for _, p := range gold {
		x, y := p[0], p[1]
		if blockRows[y][blockSize-1-x] != 'Y' {
			t.Errorf("(%d,%d) has no mirror", x, y)
		}
		// the reel looks the same flipped over its diagonal
		cx := 6.5
		if x > 11 {
			cx = 16.5
		}
		dx, dy := float64(x)-cx, float64(y)-13.5
		if blockRows[int(13.5+dx)][int(cx+dy)] != 'Y' {
			t.Errorf("(%d,%d) has no turn", x, y)
		}
	}
}

func TestBlockArtIsCrispForKitty(t *testing.T) {
	img := BlockArt().Image
	if b := img.Bounds(); b.Dx() != b.Dy() || b.Dx()%blockSize != 0 || b.Dx() < 4*blockSize {
		t.Fatalf("bounds %v", b)
	}
	k := img.Bounds().Dx() / blockSize
	// every source pixel is a solid k x k square
	for y, row := range blockRows {
		for x := range len(row) {
			want := blockColours[row[x]]
			for _, p := range [][2]int{{0, 0}, {k - 1, 0}, {0, k - 1}, {k - 1, k - 1}, {k / 2, k / 2}} {
				if got := color.RGBAModel.Convert(img.At(x*k+p[0], y*k+p[1])); got != color.RGBAModel.Convert(want) {
					t.Fatalf("(%d,%d) is %v, want %v", x, y, got, want)
				}
			}
		}
	}
	if BlockArt() != BlockArt() {
		t.Error("not the same picture twice")
	}
}

// Half blocks give one pixel per cell column and two per cell row, so the
// picture needs no scaling in the 24x12 slot.
func TestBlockDrawsEachPixelOnce(t *testing.T) {
	out := BlockArt().Draw(ArtCols, ArtRows, false)
	lines := strings.Split(out, "\n")
	if len(lines) != ArtRows {
		t.Fatalf("%d lines", len(lines))
	}
	for i, l := range lines {
		if n := strings.Count(l, "▀"); n != ArtCols {
			t.Errorf("line %d has %d half blocks", i, n)
		}
	}
	if !strings.Contains(out, "38;2;143;203;104") { // grass #8fcb68
		t.Error("no grass")
	}
	ascii := BlockArt().Draw(ArtCols, ArtRows, true)
	if strings.ContainsAny(ascii, "▀▄\x1b") || strings.Count(ascii, "\n") != ArtRows-1 {
		t.Errorf("ramp is not plain:\n%q", ascii)
	}
}
