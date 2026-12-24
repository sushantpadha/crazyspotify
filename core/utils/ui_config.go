package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Values accepted by ui.cassette, ui.panel_width and ui.art_mode.
const (
	CassetteClassic = "classic"
	CassetteMinimal = "minimal"
	CassetteArt     = "art"
	PanelNarrow     = "narrow"
	PanelMedium     = "medium"
	PanelWide       = "wide"
	ArtAuto         = "auto"
	ArtBlocks       = "blocks"
)

// CassetteStyles, PanelWidths and ArtModes list the accepted values.
var (
	CassetteStyles = []string{CassetteClassic, CassetteMinimal, CassetteArt}
	PanelWidths    = []string{PanelNarrow, PanelMedium, PanelWide}
	ArtModes       = []string{ArtAuto, ArtBlocks}
)

// Values accepted by lyrics.layout, and the range of lyrics.max_lines.
const (
	LyricsTruncate = "truncate"
	LyricsWrap     = "wrap"
	LyricsWide     = "wide"

	MaxLyricsLines = 50
)

// LyricsLayouts lists the accepted lyrics.layout values.
var LyricsLayouts = []string{LyricsTruncate, LyricsWrap, LyricsWide}

// normalizeLyricsConfig lowercases layout and resets an unknown layout or an
// out-of-range max_lines to its default, with a warning.
func normalizeLyricsConfig(layout string, maxLines int) (string, int) {
	l := strings.ToLower(strings.TrimSpace(layout))
	if !slices.Contains(LyricsLayouts, l) {
		warnConfig(fmt.Sprintf("unknown lyrics.layout %q; using %q (known: %s)", layout, LyricsTruncate, strings.Join(LyricsLayouts, ", ")))
		l = LyricsTruncate
	}
	if maxLines < 0 || maxLines > MaxLyricsLines {
		warnConfig(fmt.Sprintf("lyrics.max_lines %d out of range 0-%d; using 0", maxLines, MaxLyricsLines))
		maxLines = 0
	}
	return l, maxLines
}

// UIConfig is the ui section.
type UIConfig struct {
	Cassette   string `mapstructure:"cassette"`
	PanelWidth string `mapstructure:"panel_width"`
	ArtMode    string `mapstructure:"art_mode"`
	// ArtFile is shown by the art style in place of the cover: a path, or a
	// built-in piece ("vinyl" or "cd"). The file is checked when it is read.
	ArtFile string `mapstructure:"art_file"`
}

// normalizeUIConfig lowercases both values and falls back to the default,
// with a warning, for an unknown one.
func normalizeUIConfig(c UIConfig) UIConfig {
	pick := func(key, val string, known []string, def string) string {
		v := strings.ToLower(strings.TrimSpace(val))
		if slices.Contains(known, v) {
			return v
		}
		warnConfig(fmt.Sprintf("unknown %s %q; using %q (known: %s)", key, val, def, strings.Join(known, ", ")))
		return def
	}
	return UIConfig{
		Cassette:   pick("ui.cassette", c.Cassette, CassetteStyles, CassetteClassic),
		PanelWidth: pick("ui.panel_width", c.PanelWidth, PanelWidths, PanelMedium),
		ArtMode:    pick("ui.art_mode", c.ArtMode, ArtModes, ArtAuto),
		ArtFile:    strings.TrimSpace(c.ArtFile),
	}
}

// Values accepted by visualizer.color.
const (
	VizSolid    = "solid"
	VizAccent   = "accent"
	VizHeight   = "height"
	VizGradient = "gradient"
	VizRainbow  = "rainbow"
)

// VisualizerColors lists the accepted visualizer.color values.
var VisualizerColors = []string{VizSolid, VizAccent, VizHeight, VizGradient, VizRainbow}

// normalizeVisualizerColor lowercases the value and falls back to solid,
// with a warning, for an unknown one.
func normalizeVisualizerColor(val string) string {
	v := strings.ToLower(strings.TrimSpace(val))
	if slices.Contains(VisualizerColors, v) {
		return v
	}
	warnConfig(fmt.Sprintf("unknown visualizer.color %q; using %q (known: %s)", val, VizSolid, strings.Join(VisualizerColors, ", ")))
	return VizSolid
}

// normalizeSkinsDir expands a leading ~ and refuses a relative path, with a
// warning, so the default directory is used.
func normalizeSkinsDir(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return ""
	}
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			warnConfig(fmt.Sprintf("skins.dir %q: no home directory; using the default", dir))
			return ""
		}
		dir = filepath.Join(home, dir[1:])
	}
	if !filepath.IsAbs(dir) {
		warnConfig(fmt.Sprintf("skins.dir %q is not an absolute path; using the default", dir))
		return ""
	}
	return filepath.Clean(dir)
}

// SkinsDir is the skins directory, without creating it: skins.dir, else
// skins beside config.yml.
func SkinsDir() string {
	if dir := GetConfig().Skins.Dir; dir != "" {
		return dir
	}
	return filepath.Join(ConfigDir(), "skins")
}
