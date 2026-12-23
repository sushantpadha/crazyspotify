package player

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// drawDisc samples a round piece on square pixels, two to a cell. With few
// colours it uses one character per cell instead. partAt takes (x, y) from the
// centre in radii.
func drawDisc(cols, rows int, ramp bool, partAt func(x, y float64) discPart, colors map[discPart]color.Color, chars map[discPart]string) string {
	radius := float64(min(cols, 2*rows)) / 2
	at := func(px, py float64) discPart {
		return partAt((px-float64(cols)/2)/radius, (py-float64(2*rows)/2)/radius)
	}

	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		for col := range cols {
			x := float64(col) + 0.5
			if ramp {
				if p := at(x, float64(2*row)+1); p == discNone {
					b.WriteByte(' ')
				} else {
					b.WriteString(chars[p])
				}
				continue
			}
			top, bottom := at(x, float64(2*row)+0.5), at(x, float64(2*row)+1.5)
			s := lipgloss.NewStyle()
			switch {
			case top != discNone && bottom != discNone:
				b.WriteString(s.Foreground(colors[top]).Background(colors[bottom]).Render("▀"))
			case top != discNone:
				b.WriteString(s.Foreground(colors[top]).Render("▀"))
			case bottom != discNone:
				b.WriteString(s.Foreground(colors[bottom]).Render("▄"))
			default:
				b.WriteByte(' ')
			}
		}
	}
	return b.String()
}
