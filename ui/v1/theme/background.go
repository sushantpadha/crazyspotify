package theme

import (
	"image/color"
	"math"

	tea "charm.land/bubbletea/v2"
)

// minContrast is the floor for coloured text and marks on a theme's background.
const minContrast = 3

var (
	black = color.RGBA{A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)

// Paint sets the terminal's background and foreground for a theme that has its
// own background. Bubble Tea resets both when a view stops setting them and on
// exit.
func (t Theme) Paint(v tea.View) tea.View {
	if t.Background != nil {
		v.BackgroundColor, v.ForegroundColor = t.Background, t.Text
	}
	return v
}

// Light reports whether the theme paints a light background.
func (t Theme) Light() bool {
	return t.Background != nil && Contrast(t.Background, black) > Contrast(t.Background, white)
}

// Readable is c, or for a colour computed outside the palette that would be
// faint on the theme's background, c moved towards black or white until it is
// not. Themes without a background leave c alone.
func (t Theme) Readable(c color.Color) color.Color {
	if t.Background == nil || Contrast(c, t.Background) >= minContrast {
		return c
	}
	to := white
	if t.Light() {
		to = black
	}
	r, g, b, _ := c.RGBA()
	for step := 0.05; step < 1; step += 0.05 {
		mix := func(x uint32, y uint8) uint8 {
			return uint8(math.Round(float64(x>>8)*(1-step) + float64(y)*step))
		}
		out := color.RGBA{R: mix(r, to.R), G: mix(g, to.G), B: mix(b, to.B), A: 255}
		if Contrast(out, t.Background) >= minContrast {
			return out
		}
	}
	return to
}

// Contrast is the WCAG 2 contrast ratio of two colours, 1 to 21.
func Contrast(a, b color.Color) float64 {
	lum := func(c color.Color) float64 {
		r, g, bl, _ := c.RGBA()
		lin := func(v uint32) float64 {
			s := float64(v) / 0xffff
			if s <= 0.04045 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(bl)
	}
	la, lb := lum(a), lum(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}
