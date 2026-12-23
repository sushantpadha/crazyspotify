package art

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
)

// A terminal cell is taken as 1:2, so it holds two square pixels, one above
// the other.

// ramp goes from empty to dense: bright is dense, for a dark background.
const ramp = " .:-=+*#%@"

// Blocks draws img into cols by rows cells using half blocks and 24-bit
// colour. The image keeps its shape; cells around it are left in the
// terminal's own colour. Transparency is composited over bg, or black if nil.
// The result is rows lines joined by "\n", each cols cells wide and ending with
// a reset.
func Blocks(img image.Image, cols, rows int, bg color.Color) string {
	c, ok := fit(img, cols, rows, bg)
	if !ok {
		return ""
	}
	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		last := "0"
		for x := range cols {
			top, hasTop := c.at(x, 2*row)
			bottom, hasBottom := c.at(x, 2*row+1)
			style, char := "0", " "
			switch {
			case hasTop && hasBottom:
				style, char = fmt.Sprintf("0;38;2;%d;%d;%d;48;2;%d;%d;%d", top.R, top.G, top.B, bottom.R, bottom.G, bottom.B), "▀"
			case hasTop:
				style, char = fmt.Sprintf("0;38;2;%d;%d;%d", top.R, top.G, top.B), "▀"
			case hasBottom:
				style, char = fmt.Sprintf("0;38;2;%d;%d;%d", bottom.R, bottom.G, bottom.B), "▄"
			}
			if style != last {
				b.WriteString("\x1b[" + style + "m")
				last = style
			}
			b.WriteString(char)
		}
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// Ramp is Blocks for terminals with few colours: one ASCII character per cell
// by brightness, with no escape codes.
func Ramp(img image.Image, cols, rows int, bg color.Color) string {
	return asciiRamp(img, cols, rows, bg, false)
}

// InvertedRamp is Ramp for a light background, where dark is dense.
func InvertedRamp(img image.Image, cols, rows int, bg color.Color) string {
	return asciiRamp(img, cols, rows, bg, true)
}

func asciiRamp(img image.Image, cols, rows int, bg color.Color, invert bool) string {
	c, ok := fit(img, cols, rows, bg)
	if !ok {
		return ""
	}
	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		for x := range cols {
			sum, n := 0, 0
			for y := 2 * row; y < 2*row+2; y++ {
				if p, ok := c.at(x, y); ok {
					// Rec. 601 luma, 0-255.
					sum += (299*int(p.R) + 587*int(p.G) + 114*int(p.B)) / 1000
					n++
				}
			}
			level := 0
			if n > 0 {
				luma := sum / n
				if invert {
					luma = 255 - luma
				}
				level = luma * (len(ramp) - 1) / 255
			}
			b.WriteByte(ramp[level])
		}
	}
	return b.String()
}

// canvas is the scaled image and where it sits in the slot, in pixels.
type canvas struct {
	img    *image.RGBA
	offset image.Point
}

func (c canvas) at(x, y int) (color.RGBA, bool) {
	p := image.Pt(x, y).Sub(c.offset)
	if !p.In(c.img.Rect) {
		return color.RGBA{}, false
	}
	return c.img.RGBAAt(p.X, p.Y), true
}

// fit scales img to the largest size of the same shape that goes into cols by
// 2*rows pixels, and centres it.
func fit(img image.Image, cols, rows int, bg color.Color) (canvas, bool) {
	if img == nil || img.Bounds().Empty() || cols <= 0 || rows <= 0 {
		return canvas{}, false
	}
	sw, sh := img.Bounds().Dx(), img.Bounds().Dy()
	w, h := cols, 2*rows
	if sw*h > sh*w { // wider than the slot
		h = max(1, (sh*w+sw/2)/sw)
	} else {
		w = max(1, (sw*h+sh/2)/sh)
	}
	return canvas{
		img:    resize(img, w, h, bg),
		offset: image.Pt((cols-w)/2, (2*rows-h)/2),
	}, true
}

// resize is scale composited over bg, black if nil, so every pixel is opaque.
func resize(img image.Image, w, h int, bg color.Color) *image.RGBA {
	if bg == nil {
		bg = color.Black
	}
	br, bgG, bb, _ := bg.RGBA()
	back := [3]int{int(br >> 8), int(bgG >> 8), int(bb >> 8)}

	dst := scale(img, w, h)
	for i := 0; i < len(dst.Pix); i += 4 {
		clear := 255 - int(dst.Pix[i+3])
		for c := range back {
			dst.Pix[i+c] += uint8((back[c]*clear + 127) / 255)
		}
		dst.Pix[i+3] = 255
	}
	return dst
}

// scale is a box filter: each pixel is the mean of the source pixels it covers,
// alpha included (image.RGBA is premultiplied). Enlarging repeats pixels.
func scale(img image.Image, w, h int) *image.RGBA {
	// draw has fast paths for decoded JPEG and PNG; At per pixel does not.
	b := img.Bounds()
	src := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(src, src.Rect, img, b.Min, draw.Src)

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0 := y * b.Dy() / h
		y1 := max(y0+1, (y+1)*b.Dy()/h)
		for x := range w {
			x0 := x * b.Dx() / w
			x1 := max(x0+1, (x+1)*b.Dx()/w)
			var sum [4]int // premultiplied r, g, b, a
			for sy := y0; sy < y1; sy++ {
				row := src.Pix[src.PixOffset(x0, sy):src.PixOffset(x1, sy)]
				for i := 0; i < len(row); i += 4 {
					for c := range sum {
						sum[c] += int(row[i+c])
					}
				}
			}
			n := (x1 - x0) * (y1 - y0)
			out := dst.Pix[dst.PixOffset(x, y):]
			for c := range sum {
				out[c] = uint8((sum[c] + n/2) / n)
			}
		}
	}
	return dst
}
