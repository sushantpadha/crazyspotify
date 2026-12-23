package player

import (
	"image/color"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// Vinyl is a record in the theme's colours, shown when there is no picture.
type Vinyl struct{}

type vinylPart int

const (
	vinylNone vinylPart = iota // outside the record, and the spindle hole
	vinylDisc
	vinylGroove
	vinylSheen
	vinylLabel
)

// vinylAt is the part under (x, y), measured from the centre in radii.
func vinylAt(x, y float64) vinylPart {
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

// Draw samples the record on square pixels, two to a cell. With few colours it
// uses one character per cell instead.
func (Vinyl) Draw(cols, rows int, ramp bool) string {
	radius := float64(min(cols, 2*rows)) / 2
	at := func(px, py float64) vinylPart {
		return vinylAt((px-float64(cols)/2)/radius, (py-float64(2*rows)/2)/radius)
	}
	t := theme.Current()
	colors := map[vinylPart]color.Color{vinylDisc: t.Muted, vinylGroove: t.LabelBg, vinylSheen: t.Text, vinylLabel: t.Title}
	chars := map[vinylPart]string{vinylNone: " ", vinylDisc: "#", vinylGroove: "=", vinylSheen: "/", vinylLabel: "o"}

	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		for col := range cols {
			x := float64(col) + 0.5
			if ramp {
				b.WriteString(chars[at(x, float64(2*row)+1)])
				continue
			}
			top, bottom := at(x, float64(2*row)+0.5), at(x, float64(2*row)+1.5)
			s := lipgloss.NewStyle()
			switch {
			case top != vinylNone && bottom != vinylNone:
				b.WriteString(s.Foreground(colors[top]).Background(colors[bottom]).Render("▀"))
			case top != vinylNone:
				b.WriteString(s.Foreground(colors[top]).Render("▀"))
			case bottom != vinylNone:
				b.WriteString(s.Foreground(colors[bottom]).Render("▄"))
			default:
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}
