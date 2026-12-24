package settingsmenu

import (
	"os"
	"path/filepath"
	"strings"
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

// The skin row note fits too.
func TestSkinNoteFitsMenuWidth(t *testing.T) {
	if w := ansi.StringWidth(Sections()[0].Rows[0].Note); w > overlay.MaxInnerWidth {
		t.Errorf("skin note is %d cells", w)
	}
}

func TestDirNote(t *testing.T) {
	home, _ := os.UserHomeDir()
	if got := dirNote(filepath.Join(home, ".config", "skins")); got != "Saves to ~/.config/skins" {
		t.Fatalf("got %q", got)
	}
	if got := dirNote("/srv/skins"); got != "Saves to /srv/skins" {
		t.Fatalf("got %q", got)
	}
	long := "/" + strings.Repeat("deep/", 30) + "skins"
	got := dirNote(long)
	if w := ansi.StringWidth(got); w > overlay.MaxInnerWidth || !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "deep/skins") {
		t.Fatalf("got %q (%d wide)", got, w)
	}
}
