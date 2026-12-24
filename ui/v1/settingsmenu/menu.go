// Package settingsmenu builds the settings overlay (opened with ,) from the
// rows in core/settings.
package settingsmenu

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sushantpadha/crazyspotify/core/settings"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

const (
	ID           = "settings"
	ResetRowID   = "reset"
	SkinRowID    = "skin"
	SaveSkinRow  = "skin-save"
	ActionPrefix = "action:"
	labelWidth   = 22
)

// New opens the menu on the current config.
func New() *overlay.Model {
	return overlay.New(overlay.Config{
		ID:    ID,
		Title: "Settings",
		Hint:  "h/l change  enter toggle  esc close",
	}, Sections()...)
}

// Sections rebuilds the rows from the current config; hand them to SetSections after a change.
func Sections() []overlay.Section {
	cfg := utils.GetConfig()
	rows := []overlay.Row{{
		ID:    SkinRowID,
		Label: fmt.Sprintf("%-*s %s", labelWidth, "Skin", "‹ "+skins.Current().Label()+" ›"),
		Note:  "A whole look: theme, cassette, art, visualizer, lyrics",
	}}
	for _, s := range settings.All() {
		v := s.Get(cfg)
		val := s.Format(v)
		if s.Kind != settings.Bool {
			val = "‹ " + val + " ›"
		}
		rows = append(rows, overlay.Row{ID: s.Key, Label: fmt.Sprintf("%-*s %s", labelWidth, s.Label, val), Note: s.Note})
	}
	for _, a := range settings.Actions() {
		rows = append(rows, overlay.Row{ID: ActionPrefix + a.ID, Label: a.Label})
	}
	rows = append(rows, overlay.Row{ID: SaveSkinRow, Label: "Save as skin", Note: dirNote(skins.Dir())})
	rows = append(rows, overlay.Row{ID: ResetRowID, Label: "Reset all to defaults"})
	return []overlay.Section{{Rows: rows}}
}

// dirNote names the skins directory, with the home shortened to ~. A path too
// long for the menu loses its start.
func dirNote(dir string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if rest, ok := strings.CutPrefix(dir, home+string(filepath.Separator)); ok {
			dir = "~" + string(filepath.Separator) + rest
		}
	}
	note := "Saves to " + dir
	if r := []rune(note); len(r) > overlay.MaxInnerWidth {
		note = "…" + string(r[len(r)-overlay.MaxInnerWidth+1:])
	}
	return note
}
