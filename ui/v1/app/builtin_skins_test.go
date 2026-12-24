package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const blockGrass = "38;2;143;203;104" // #8fcb68, a fixed colour in every theme

func TestArtBuiltinBlock(t *testing.T) {
	for _, theme := range []string{utils.ThemeDefault, utils.ThemeCatppuccinLatte} {
		t.Run(theme, func(t *testing.T) {
			withArtFile(t, "Block")
			cfg := utils.GetConfig()
			cfg.Theme = utils.ThemeConfig{Name: theme}
			t.Cleanup(utils.SetConfig(cfg))
			h := newHarness(t, 80, 24)
			h.Emit(coverSong("spotify:track:a", coverA))
			if got := h.art.asked(); len(got) != 0 {
				t.Fatalf("fetched %v", got)
			}
			if !strings.Contains(h.rawView(), blockGrass) || h.shows(colourA) {
				t.Fatalf("no block:\n%s", h.View())
			}
			assertGolden(t, "artfile_block_"+theme+"_80x24.ansi", h.rawView())
		})
	}
}

func TestArtBuiltinBlockRampAtFewColours(t *testing.T) {
	withArtFile(t, "block")
	h := newHarness(t, 80, 24)
	h.Send(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if v := h.View(); strings.Contains(v, "▀") || strings.Contains(h.rawView(), blockGrass) || !strings.Contains(v, "##--##") {
		t.Fatalf("no ramp:\n%s", v)
	}
}

// In kitty the block goes out as an image, pre-scaled by a whole factor.
func TestArtBuiltinBlockInKitty(t *testing.T) {
	outsideMux(t)
	withArtFile(t, "block")
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.assertSent(1, 0)
	h.assertImage()
}

// Each built-in skin, applied through core/skins, draws on the main screen.
func TestBuiltinSkinsRender(t *testing.T) {
	marks := map[string]string{
		"grassland": blockGrass,    // the block
		"pastel":    "▀",           // the still vinyl
		"phosphor":  "38;2;94;230", // green-screen text, #5ee65e
	}
	for _, name := range skins.Builtins() {
		if name == "default" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
			t.Setenv("CRAZYSPOTIFY_STATE_DIR", filepath.Join(dir, "state"))
			t.Cleanup(utils.SetConfig(utils.DefaultConfig()))
			if skipped, err := skins.Apply(name); err != nil || len(skipped) > 0 {
				t.Fatalf("%v %v", err, skipped)
			}
			h := newHarness(t, 120, 40)
			h.Emit(coverSong("spotify:track:a", coverA))
			if got := h.art.asked(); len(got) != 0 {
				t.Fatalf("fetched %v", got)
			}
			if !strings.Contains(h.rawView(), marks[name]) || h.shows(colourA) {
				t.Fatalf("%s missing from the view:\n%s", marks[name], h.View())
			}
			assertGolden(t, "skin_"+name+"_main_120x40", h.View())
			assertGolden(t, "skin_"+name+"_main_120x40.ansi", h.rawView())
		})
	}
}
