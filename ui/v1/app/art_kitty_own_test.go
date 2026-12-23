package app

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/colorprofile"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// setArtFile changes ui.art_file the way a config change reaches the app.
func (h *harness) setArtFile(value string) {
	h.t.Helper()
	cfg := utils.GetConfig()
	cfg.UI.ArtFile = value
	h.t.Cleanup(utils.SetConfig(cfg))
	h.run(h.m.settingsApplied())
}

func TestKittyShowsYourOwnImage(t *testing.T) {
	outsideMux(t)
	withArtFile(t, pngPath(t))
	cfg := utils.GetConfig()
	cfg.UI.ArtMode = utils.ArtAuto
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 80, 24)
	h.Send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	h.Send(tea.TerminalVersionMsg{Name: kittyName}) // after the file was read
	h.assertSent(1, 0)
	h.assertImage()

	// tracks come and go; the picture stays where it is
	h.Emit(coverSong("spotify:track:a", coverA))
	h.Emit(coverSong("spotify:track:b", coverB))
	h.assertSent(0, 0)
	h.assertImage()
	if got := h.art.asked(); len(got) != 0 {
		t.Fatalf("fetched %v", got)
	}

	h.run(h.m.toggleSetting("ui.art_mode"))
	h.assertSent(0, 1)
	if h.placeholders() != 0 || !h.shows(colourB) {
		t.Fatalf("want your image in blocks:\n%s", h.View())
	}
}

// Text art, the built-in pieces and the placeholder for a bad file are cells,
// so the image in the terminal is freed.
func TestKittyFreesTheImageForArtDrawnInCells(t *testing.T) {
	outsideMux(t)
	for name, value := range map[string]func(*testing.T) string{
		"cd":      func(*testing.T) string { return "cd" },
		"vinyl":   func(*testing.T) string { return "vinyl" },
		"text":    func(t *testing.T) string { return artPath(t, "cat.ans", artDrawing) },
		"missing": func(t *testing.T) string { return t.TempDir() + "/none.png" },
	} {
		t.Run(name, func(t *testing.T) {
			withArt(t)
			h := kittyHarness(t, colorprofile.TrueColor, kittyName)
			h.Emit(coverSong("spotify:track:a", coverA))
			h.assertSent(1, 0)

			h.setArtFile(value(t))
			h.assertSent(0, 1)
			if h.placeholders() != 0 {
				t.Fatal("placeholders left")
			}

			own := pngPath(t)
			h.setArtFile(own)
			h.assertSent(1, 0)
			h.assertImage()

			h.setArtFile("") // back to the cover, which is fetched again
			tr, _ := h.sent()
			if tr != 1 {
				t.Fatalf("%d transmissions", tr)
			}
			h.assertImage()
		})
	}
}

// A track without a cover shows the vinyl, and so does a cover that fails.
func TestKittyFreesTheImageWithoutACover(t *testing.T) {
	outsideMux(t)
	for name, url := range map[string]string{"none": "", "failed": coverB} {
		t.Run(name, func(t *testing.T) {
			withArt(t)
			h := kittyHarness(t, colorprofile.TrueColor, kittyName)
			h.Emit(coverSong("spotify:track:a", coverA))
			h.sent()
			if name == "failed" {
				h.art.err = errors.New("no such cover")
			}
			h.Emit(coverSong("spotify:track:b", url))
			h.assertSent(0, 1)
			h.assertVinyl()
		})
	}
}
