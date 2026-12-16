package settingsmenu

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/core/settings"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

// The overlay truncates the note line at MaxInnerWidth.
func TestNotesFitMenuWidth(t *testing.T) {
	for _, s := range settings.All() {
		if w := ansi.StringWidth(s.Note); w > overlay.MaxInnerWidth {
			t.Errorf("%s note is %d cells, menu shows %d: %q", s.Key, w, overlay.MaxInnerWidth, s.Note)
		}
	}
}
