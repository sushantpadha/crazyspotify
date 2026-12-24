package theme

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"charm.land/lipgloss/v2"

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

func TestContrast(t *testing.T) {
	white, black := lipgloss.Color("#ffffff"), lipgloss.Color("#000000")
	if r := Contrast(black, white); math.Abs(r-21) > 0.01 {
		t.Fatalf("black on white is %.2f:1", r)
	}
	if r := Contrast(white, white); r != 1 {
		t.Fatalf("white on white is %.2f:1", r)
	}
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
			if r := Contrast(*th.slot(k), th.Background); r < floor {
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

func TestMinecraftThemesOffered(t *testing.T) {
	want := []string{"overworld", "nether", "the-end", "deep-dark", "cherry-grove"}
	names := utils.ThemeNames()
	// green-screen follows them.
	if got := names[len(names)-len(want)-1 : len(names)-1]; !slices.Equal(got, want) {
		t.Fatalf("last names are %v, want %v", got, want)
	}
	for _, name := range want {
		if light := Builtin(name).Light(); light != (name == "cherry-grove") {
			t.Errorf("%s: Light() is %v", name, light)
		}
	}
}

// Each light theme follows its dark partner in the , menu.
func TestLightThemesOffered(t *testing.T) {
	names := utils.ThemeNames()
	if !slices.Equal(names[:3], []string{"default", "gruvbox", "mono"}) {
		t.Fatalf("first names are %v", names[:3])
	}
	for dark, light := range map[string]string{
		"catppuccin": "catppuccin-latte", "rose-pine": "rose-pine-dawn", "solarized-dark": "solarized-light",
	} {
		i := slices.Index(names, dark)
		if i < 0 || i+1 >= len(names) || names[i+1] != light || Builtin(light).Name != light {
			t.Errorf("%s does not follow %s", light, dark)
		}
		if !Builtin(light).Light() || Builtin(dark).Light() {
			t.Errorf("%s / %s: wrong Light()", light, dark)
		}
	}
	if Default().Light() || Gruvbox().Light() || Mono().Light() {
		t.Error("a theme without a background is not light")
	}
}

// The pairs drawn on a colour of their own rather than on the background: the
// list title and the cassette label.
func TestContrastOnColours(t *testing.T) {
	for _, name := range utils.ThemeNames() {
		th := Builtin(name)
		if th.Background == nil {
			continue
		}
		for _, p := range []struct {
			what   string
			fg, bg color.Color
		}{
			{"list title", th.LabelBg, th.AccentDim},
			{"label text", th.Reel, th.LabelBg},
			{"label stars", th.Title, th.LabelBg},
		} {
			if r := Contrast(p.fg, p.bg); r < 3 {
				t.Errorf("%s: %s is %.2f:1", name, p.what, r)
			}
		}
	}
}

// Computed colours are lifted to 3:1 against a theme's background.
func TestReadable(t *testing.T) {
	yellow, blue := lipgloss.Color("#ffff00"), lipgloss.Color("#0000ff")
	for _, name := range utils.ThemeNames() {
		th := Builtin(name)
		for _, c := range []color.Color{yellow, blue} {
			got := th.Readable(c)
			switch {
			case th.Background == nil || Contrast(c, th.Background) >= 3:
				if got != c {
					t.Errorf("%s: %v changed to %v", name, c, got)
				}
			case Contrast(got, th.Background) < 3:
				t.Errorf("%s: %v became %v, %.2f:1", name, c, got, Contrast(got, th.Background))
			}
		}
	}
}

// green-screen is green on near-black and paints its background; the error
// colour is the one thing that is not green.
func TestGreenScreen(t *testing.T) {
	names := utils.ThemeNames()
	if names[len(names)-1] != "green-screen" {
		t.Fatalf("last name is %q", names[len(names)-1])
	}
	th := Builtin("green-screen")
	if th.Name != "green-screen" || th.Light() || th.Background == nil {
		t.Fatalf("theme %q, light %v, background %v", th.Name, th.Light(), th.Background)
	}
	if r, g, b, _ := th.Background.RGBA(); r>>8 > 12 || g>>8 < 5 || g>>8 > 16 || b>>8 > 12 {
		t.Errorf("background is %v, want about #050a05", th.Background)
	}
	for _, k := range Keys {
		r, g, b, _ := (*th.slot(k)).RGBA()
		if k == "error" {
			if r <= g {
				t.Errorf("error %v is not a warm colour", *th.slot(k))
			}
			continue
		}
		if g <= r || g <= b {
			t.Errorf("%s %v is not green", k, *th.slot(k))
		}
	}
}
