package visualizer

import (
	"image/color"
	"math"

	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// palette holds the styles for one mode, theme and bar count. It is rebuilt
// only when one of those changes, not on every frame.
type palette struct {
	mode  string
	th    theme.Theme
	bars  int
	solid *lipgloss.Style  // one style for the whole strip
	pos   []lipgloss.Style // by bar position (gradient, rainbow)
	level []lipgloss.Style // by bar height 0..maxLevel (height)
}

// effectiveMode is the configured mode, or solid under the mono theme.
func effectiveMode(mode string, th theme.Theme) string {
	if th.Name == utils.ThemeMono {
		return utils.VizSolid
	}
	return mode
}

// paletteFor returns p when it still matches, else a new palette.
func paletteFor(p *palette, mode string, th theme.Theme, bars int) *palette {
	mode = effectiveMode(mode, th)
	if p != nil && p.mode == mode && p.th == th && p.bars == bars {
		return p
	}
	p = &palette{mode: mode, th: th, bars: bars}
	fg := func(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }
	computed := func(c color.Color) lipgloss.Style { return fg(th.Readable(c)) }
	switch mode {
	case utils.VizAccent:
		s := fg(th.Accent)
		p.solid = &s
	case utils.VizHeight:
		p.level = make([]lipgloss.Style, maxLevel+1)
		for h := range p.level {
			t := float64(h) / maxLevel
			if t <= 0.5 {
				p.level[h] = computed(blend(th.OK, th.Title, t*2))
			} else {
				p.level[h] = computed(blend(th.Title, th.Error, (t-0.5)*2))
			}
		}
	case utils.VizGradient:
		p.pos = make([]lipgloss.Style, bars)
		for i := range p.pos {
			p.pos[i] = computed(blend(th.Accent, th.Title, frac(i, bars)))
		}
	case utils.VizRainbow:
		p.pos = make([]lipgloss.Style, bars)
		for i := range p.pos {
			p.pos[i] = computed(hue(360 * float64(i) / float64(max(bars, 1))))
		}
	default:
		s := fg(th.Viz)
		p.solid = &s
	}
	return p
}

// style is the style for bar i of height h.
func (p *palette) style(i, h int) lipgloss.Style {
	switch {
	case p.solid != nil:
		return *p.solid
	case p.level != nil:
		return p.level[h]
	}
	return p.pos[i]
}

func frac(i, n int) float64 {
	if n <= 1 {
		return 0
	}
	return float64(i) / float64(n-1)
}

func rgb8(c color.Color) (r, g, b float64) {
	r16, g16, b16, _ := c.RGBA()
	return float64(r16 >> 8), float64(g16 >> 8), float64(b16 >> 8)
}

// blend interpolates from a to b in sRGB, t in 0..1.
func blend(a, b color.Color, t float64) color.Color {
	ar, ag, ab := rgb8(a)
	br, bg, bb := rgb8(b)
	mix := func(x, y float64) uint8 { return uint8(math.Round(x + (y-x)*t)) }
	return color.RGBA{R: mix(ar, br), G: mix(ag, bg), B: mix(ab, bb), A: 255}
}

// hue returns the fully saturated colour at h degrees on the colour wheel.
func hue(h float64) color.Color {
	h = math.Mod(h, 360) / 60
	x := 1 - math.Abs(math.Mod(h, 2)-1)
	var r, g, b float64
	switch int(h) {
	case 0:
		r, g = 1, x
	case 1:
		r, g = x, 1
	case 2:
		g, b = 1, x
	case 3:
		g, b = x, 1
	case 4:
		r, b = x, 1
	default:
		r, b = 1, x
	}
	return color.RGBA{R: uint8(r * 255), G: uint8(g * 255), B: uint8(b * 255), A: 255}
}
