package visualizer

import (
	"image/color"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// sgr is the escape sequence that starts foreground colour c.
func sgr(c color.Color) string {
	return strings.Split(lipgloss.NewStyle().Foreground(c).Render("x"), "x")[0]
}

var cellRE = regexp.MustCompile(`((?:\x1b\[[0-9;]*m)+)█`)

// fullColours renders bars under the named theme and mode and returns the
// colour sequence in front of each full block, in order.
func fullColours(t *testing.T, themeName, mode string, bars []int) []string {
	t.Helper()
	cfg := utils.GetConfig()
	cfg.Visualizer.Enabled = true
	cfg.Visualizer.Color = mode
	cfg.Theme = utils.ThemeConfig{Name: themeName}
	t.Cleanup(utils.SetConfig(cfg))
	m := &Model{available: true, bars: bars}
	var out []string
	for _, c := range cellRE.FindAllStringSubmatch(m.View(80, 4), -1) {
		out = append(out, c[1])
	}
	return out
}

func TestSolidUsesVisualizerSlot(t *testing.T) {
	th := theme.Gruvbox()
	got := fullColours(t, utils.ThemeGruvbox, utils.VizSolid, []int{16, 16, 16})
	if len(got) != 2 || got[0] != sgr(th.Viz) || got[1] != sgr(th.Viz) {
		t.Fatalf("solid colours = %q, want %q", got, sgr(th.Viz))
	}
}

func TestAccentUsesAccentSlot(t *testing.T) {
	th := theme.Gruvbox()
	got := fullColours(t, utils.ThemeGruvbox, utils.VizAccent, []int{16, 16})
	if got[0] != sgr(th.Accent) {
		t.Fatalf("accent colour = %q, want %q", got[0], sgr(th.Accent))
	}
}

func TestHeightColoursByAmplitude(t *testing.T) {
	th := theme.Gruvbox()
	// Blocks come row by row: top of bar 0, then bottom of bars 0 and 1.
	got := fullColours(t, utils.ThemeGruvbox, utils.VizHeight, []int{16, 8, 4})
	if len(got) != 3 || got[0] != sgr(th.Error) {
		t.Fatalf("full blocks = %q, want a first bar of %q", got, sgr(th.Error))
	}
	if got[2] == got[0] {
		t.Fatalf("bars of height 16 and 8 share a colour: %q", got)
	}
	low := fullColours(t, utils.ThemeDefault, utils.VizHeight, []int{8})
	high := fullColours(t, utils.ThemeDefault, utils.VizHeight, []int{16})
	if low[0] == high[0] {
		t.Fatalf("default theme: heights 8 and 16 share %q", low[0])
	}
}

func TestGradientRunsAccentToTitle(t *testing.T) {
	th := theme.Gruvbox()
	got := fullColours(t, utils.ThemeGruvbox, utils.VizGradient, []int{16, 16, 16, 16, 16})
	if len(got) != 10 {
		t.Fatalf("full blocks = %d, want 10", len(got))
	}
	// Row by row: the top row is got[0:5], the bottom row got[5:10].
	if got[0] != sgr(th.Accent) || got[4] != sgr(th.Title) {
		t.Fatalf("ends = %q and %q, want %q and %q", got[0], got[4], sgr(th.Accent), sgr(th.Title))
	}
	if got[2] == got[0] || got[2] == got[4] {
		t.Fatalf("middle bar is not a blend: %q", got[2])
	}
	if got[2] != got[7] {
		t.Fatalf("both rows of a bar should match: %q %q", got[2], got[7])
	}
}

func TestRainbowVariesByPosition(t *testing.T) {
	got := fullColours(t, utils.ThemeGruvbox, utils.VizRainbow, []int{16, 16, 16, 16, 16, 16})
	seen := map[string]bool{}
	for _, c := range got {
		seen[c] = true
	}
	if len(seen) != 6 {
		t.Fatalf("distinct colours = %d, want 6: %q", len(seen), got)
	}
	if got[0] != sgr(color.RGBA{R: 255, G: 0, B: 0, A: 255}) {
		t.Fatalf("first hue = %q, want red", got[0])
	}
}

func TestMonoFallsBackToSolid(t *testing.T) {
	for _, mode := range utils.VisualizerColors {
		got := fullColours(t, utils.ThemeMono, mode, []int{16, 16, 12, 16})
		for _, c := range got {
			if c != sgr(theme.Mono().Viz) {
				t.Fatalf("mono %s: colour %q, want %q", mode, c, sgr(theme.Mono().Viz))
			}
		}
	}
}

func TestPaletteIsCached(t *testing.T) {
	th := theme.Gruvbox()
	p := paletteFor(nil, utils.VizGradient, th, 10)
	if q := paletteFor(p, utils.VizGradient, th, 10); q != p {
		t.Fatal("same inputs rebuilt the palette")
	}
	for name, q := range map[string]*palette{
		"mode":  paletteFor(p, utils.VizRainbow, th, 10),
		"bars":  paletteFor(p, utils.VizGradient, th, 11),
		"theme": paletteFor(p, utils.VizGradient, theme.Default(), 10),
	} {
		if q == p {
			t.Fatalf("a change of %s kept the old palette", name)
		}
	}
}

// Blends and rainbow hues stay readable on a theme's own background.
func TestComputedColoursReadable(t *testing.T) {
	for _, name := range utils.ThemeNames() {
		th := theme.Builtin(name)
		if th.Background == nil {
			continue
		}
		for _, mode := range []string{utils.VizHeight, utils.VizGradient, utils.VizRainbow} {
			p := paletteFor(nil, mode, th, maxBars)
			for i := range maxBars {
				h := i % (maxLevel + 1)
				if r := theme.Contrast(p.style(i, h).GetForeground(), th.Background); r < 3 {
					t.Fatalf("%s %s: bar %d height %d is %.2f:1", name, mode, i, h, r)
				}
			}
		}
	}
}
