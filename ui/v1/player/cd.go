package player

import (
	"image/color"
	"math"

	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// CD is a compact disc in the theme's colours.
type CD struct{}

const (
	cdFace discPart = iota + 1
	cdShineA
	cdShineB
	cdShineC
	cdHub
)

// cdAt is the part under (x, y): a wide clear hub, then a face with two fans
// of reflected light opposite each other.
func cdAt(x, y float64) discPart {
	r := math.Hypot(x, y)
	switch {
	case r > 1 || r < 0.14:
		return discNone
	case r < 0.36:
		return cdHub
	}
	// The angle from the upper right diagonal, the same on both halves.
	a := math.Mod(math.Atan2(y, x)+math.Pi/4+2*math.Pi, math.Pi)
	if a > math.Pi/2 {
		a -= math.Pi
	}
	switch {
	case a >= -0.55 && a < -0.18:
		return cdShineA
	case a >= -0.18 && a < 0.18:
		return cdShineB
	case a >= 0.18 && a < 0.55:
		return cdShineC
	}
	return cdFace
}

func (CD) Draw(cols, rows int, ramp bool) string {
	t := theme.Current()
	return drawDisc(cols, rows, ramp, cdAt,
		map[discPart]color.Color{cdFace: t.Muted, cdShineA: t.Link, cdShineB: t.Accent, cdShineC: t.Reel, cdHub: t.Text},
		map[discPart]string{cdFace: ":", cdShineA: "-", cdShineB: "=", cdShineC: "+", cdHub: "@"})
}
