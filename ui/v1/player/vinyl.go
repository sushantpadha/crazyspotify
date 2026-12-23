package player

import (
	"image/color"
	"math"

	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// Vinyl is a record in the theme's colours, shown when there is no picture.
type Vinyl struct{}

// discPart is a part of a round piece; each piece numbers its own from 1.
type discPart int

const discNone discPart = 0 // outside it, and the spindle hole

const (
	vinylNone discPart = iota
	vinylDisc
	vinylGroove
	vinylSheen
	vinylLabel
)

// vinylAt is the part under (x, y), measured from the centre in radii.
func vinylAt(x, y float64) discPart {
	r := math.Hypot(x, y)
	switch {
	case r > 1 || r < 0.09:
		return vinylNone
	case r < 0.38:
		return vinylLabel
	}
	groove := math.Abs(r-0.7) < 0.05
	// Light catches the grooves at the upper left and the lower right.
	if a := math.Atan2(y, x); math.Abs(r-0.7) < 0.14 && math.Abs(math.Sin(a-math.Pi/4)) < 0.4 {
		return vinylSheen
	}
	if groove {
		return vinylGroove
	}
	return vinylDisc
}

func (Vinyl) Draw(cols, rows int, ramp bool) string {
	t := theme.Current()
	return drawDisc(cols, rows, ramp, vinylAt,
		map[discPart]color.Color{vinylDisc: t.Muted, vinylGroove: t.LabelBg, vinylSheen: t.Text, vinylLabel: t.Title},
		map[discPart]string{vinylDisc: "#", vinylGroove: "=", vinylSheen: "/", vinylLabel: "o"})
}
