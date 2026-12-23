package main

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

// The demo's covers are drawn here, one per album. The scheme is one the real
// fetcher refuses, so they cannot turn into requests.
const coverScheme = "demo://cover/"

type coverProvider struct{}

// Each cover is a ground colour, an ink colour and a shape, which is inked
// where it returns true. x and y run from -1 to 1.
var coverDesigns = []struct {
	ground, ink color.RGBA
	shape       func(x, y float64) bool
}{
	{rgb(0x1d3557), rgb(0xf1c453), func(x, y float64) bool { return math.Hypot(x, y) < 0.62 }},                                            // moon
	{rgb(0x0b132b), rgb(0x5bc0be), func(x, y float64) bool { return math.Mod(math.Hypot(x, y)*3.2, 1) < 0.5 }},                            // rings
	{rgb(0xf77f00), rgb(0x6a040f), func(x, y float64) bool { return math.Mod(x+y+4, 0.8) < 0.4 }},                                         // stripes
	{rgb(0x7f5539), rgb(0xede0d4), func(x, y float64) bool { return math.Abs(x) < 0.18 || math.Abs(y) < 0.18 }},                           // cross
	{rgb(0x240046), rgb(0xff6d00), func(x, y float64) bool { return y > -0.6 && y < 0.6 && math.Abs(x) < (y+0.6)*0.62 }},                  // triangle
	{rgb(0xcaf0f8), rgb(0x0077b6), func(x, y float64) bool { return math.Abs(x)+math.Abs(y) < 0.8 }},                                      // diamond
	{rgb(0xfff3b0), rgb(0x9e2a2b), func(x, y float64) bool { return (x < 0) != (y < 0) }},                                                 // checks
	{rgb(0x2d6a4f), rgb(0xd8f3dc), func(x, y float64) bool { return y > 0.25*math.Sin(x*5) }},                                             // hills
	{rgb(0x495057), rgb(0xff8fa3), func(x, y float64) bool { return math.Hypot(x+0.4, y+0.3) < 0.3 || math.Hypot(x-0.3, y-0.35) < 0.42 }}, // pebbles
}

func rgb(v uint32) color.RGBA {
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

func (coverProvider) Fetch(_ context.Context, url string) (image.Image, error) {
	id, ok := strings.CutPrefix(url, coverScheme+"al")
	n, err := strconv.Atoi(id)
	if !ok || err != nil || n < 1 {
		return nil, fmt.Errorf("demo: no cover at %q", url)
	}
	d := coverDesigns[(n-1)%len(coverDesigns)]
	const side = 300
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for py := range side {
		for px := range side {
			c := d.ground
			if d.shape(2*float64(px)/side-1, 2*float64(py)/side-1) {
				c = d.ink
			}
			img.SetRGBA(px, py, c)
		}
	}
	return img, nil
}
