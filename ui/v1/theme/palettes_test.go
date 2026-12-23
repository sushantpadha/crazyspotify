package theme

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/utils"
)

// utils validates theme.name, so it must list exactly the palettes here.
func TestNameListsMatch(t *testing.T) {
	got := []string{utils.ThemeDefault}
	for _, p := range palettes {
		got = append(got, p.name)
	}
	want := utils.ThemeNames()
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("palettes %v, config names %v", got, want)
	}
}

// contrast is the WCAG 2 contrast ratio of two colours.
func contrast(a, b color.Color) float64 {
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

// Themes with a background of their own must be readable on it. label_bg is
// itself a background, so it has no floor.
func TestContrastFloor(t *testing.T) {
	for _, name := range utils.ThemeNames() {
		th := Builtin(name)
		if th.Background == nil {
			// These keep the terminal's background.
			if !slices.Contains([]string{utils.ThemeDefault, utils.ThemeGruvbox, utils.ThemeMono}, name) {
				t.Errorf("%s has no background", name)
			}
			continue
		}
		for _, k := range Keys {
			if k == "label_bg" {
				continue
			}
			floor := 3.0
			if k == "text" {
				floor = 5
			}
			if r := contrast(*th.slot(k), th.Background); r < floor {
				t.Errorf("%s: %s is %.2f:1 on the background, want %.0f:1", name, k, r, floor)
			}
		}
	}
}

func TestDarkThemesOffered(t *testing.T) {
	for _, name := range []string{"catppuccin", "nord", "dracula", "tokyo-night", "rose-pine", "solarized-dark"} {
		if !slices.Contains(utils.ThemeNames(), name) || Builtin(name).Name != name {
			t.Errorf("%s is not a built-in theme", name)
		}
	}
}
