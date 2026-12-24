// Package skins is a whole look in one file: theme, cassette, own art,
// visualizer colours and lyrics layout. A skin comes from a stranger, so the
// loader takes only the keys it knows and checks every value.
package skins

import (
	"errors"
	"regexp"
	"strings"

	"github.com/sushantpadha/crazyspotify/core/utils"
)

// Version is the skin file format this build reads and writes.
const Version = 1

// MaxBytes caps a skin file.
const MaxBytes = 4 << 20

// YourLook is the menu label of the last look that was not a saved skin. It
// has a space, which no skin name can have, so it never names a file.
const YourLook = "your look"

// BuiltinArt names the pieces ui.art_file can use in place of a file. The ui
// package draws them; a test there keeps the two lists equal.
var BuiltinArt = []string{"vinyl", "cd", "block"}

// Look holds the keys a skin can set. A nil pointer or map means the key is
// absent, which differs from a zero value.
type Look struct {
	ThemeName      *string           `json:"theme_name,omitempty"`
	ThemeColors    map[string]string `json:"theme_colors,omitempty"`
	Cassette       *string           `json:"cassette,omitempty"`
	ArtFile        *string           `json:"art_file,omitempty"`
	Art            *Art              `json:"art,omitempty"`
	VizEnabled     *bool             `json:"viz_enabled,omitempty"`
	VizColor       *string           `json:"viz_color,omitempty"`
	LyricsLayout   *string           `json:"lyrics_layout,omitempty"`
	LyricsMaxLines *int              `json:"lyrics_max_lines,omitempty"`
}

// Art is own art packed into the skin: Type is png, jpg, txt or ans.
type Art struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

// Skin is a named look. Skipped names what the loader left out.
type Skin struct {
	Name    string
	Builtin bool
	Linked  bool // the file, or its art file, is a symlink
	Skipped []string
	Look
}

var nameRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

// NormalizeName lower-cases a typed name and turns spaces into `-`, then
// checks it: letters, digits, `-` and `_`, up to 32 characters.
func NormalizeName(s string) (string, error) {
	n := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), " ", "-")
	if !nameRe.MatchString(n) {
		return "", errors.New("a skin name is 1 to 32 letters, digits, - or _")
	}
	if n == strings.ReplaceAll(YourLook, " ", "-") {
		return "", errors.New(`"your look" is kept for the last unsaved look`)
	}
	return n, nil
}

func isBuiltinArt(v string) bool {
	for _, b := range BuiltinArt {
		if strings.EqualFold(b, v) {
			return true
		}
	}
	return false
}

func ptr[T any](v T) *T { return &v }

// FromConfig is the look cfg shows now. Absent colours and art are nil.
func FromConfig(cfg utils.AppConfig) Look {
	l := Look{
		ThemeName:      ptr(cfg.Theme.Name),
		Cassette:       ptr(cfg.UI.Cassette),
		VizEnabled:     ptr(cfg.Visualizer.Enabled),
		VizColor:       ptr(cfg.Visualizer.Color),
		LyricsLayout:   ptr(cfg.Lyrics.Layout),
		LyricsMaxLines: ptr(cfg.Lyrics.MaxLines),
	}
	if len(cfg.Theme.Colors) > 0 {
		l.ThemeColors = cloneMap(cfg.Theme.Colors)
	}
	if cfg.UI.ArtFile != "" {
		l.ArtFile = ptr(cfg.UI.ArtFile)
	}
	return l
}

func cloneMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
