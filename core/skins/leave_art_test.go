package skins

import (
	"testing"

	"github.com/sushantpadha/crazyspotify/core/utils"
)

// A deck skin saved from a look with a hand-written ui.art_file does not hold
// that path, so leaving the skin must keep it in your look.
func TestLeavingASkinKeepsUnheldArtFile(t *testing.T) {
	const pic = "/home/me/pic.txt"
	for name, leaveSkin := range map[string]func(){
		"next skin": func() { Apply("calm") },
		"reset all": keepBeforeReset,
	} {
		t.Run(name, func(t *testing.T) {
			setup(t, "ui:\n  art_file: "+pic+"\n")
			setConfig(t, func(c *utils.AppConfig) { c.UI.ArtFile = pic })
			writeSkin(t, "calm", "ui: {cassette: minimal}\n")
			if err := Save("a", FromConfig(utils.GetConfig())); err != nil {
				t.Fatal(err)
			}
			if err := Adopt("a"); err != nil {
				t.Fatal(err)
			}
			leaveSkin()
			y := loadState().Yours
			if y == nil || y.ArtFile == nil || *y.ArtFile != pic {
				t.Fatalf("art_file is not in your look: %+v", y)
			}
		})
	}
}
