package theme

import (
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// palette is one row of the built-in hex themes. An empty background leaves the
// terminal's own. The colours are in the order of utils.ThemeColorKeys:
//
//	muted, text, bright, accent, accent_dim, title, tape,
//	ok, error, link, reel, label_bg, visualizer
type palette struct {
	name, background string
	colors           [13]string
}

func (p palette) theme() Theme {
	t := Theme{Name: p.name}
	if p.background != "" {
		t.Background = lipgloss.Color(p.background)
	}
	for i, key := range Keys {
		*t.slot(key) = lipgloss.Color(p.colors[i])
	}
	return t
}

// palettes holds every built-in theme except default, which uses ANSI colours.
var palettes = []palette{
	{utils.ThemeGruvbox, "", [13]string{
		"#928374", "#ebdbb2", "#fbf1c7", "#8ec07c", "#689d6a", "#fabd2f", "#d79921",
		"#b8bb26", "#fb4934", "#83a598", "#d3869b", "#282828", "#98971a",
	}},
	{utils.ThemeMono, "", [13]string{
		"#808080", "#c0c0c0", "#ffffff", "#ffffff", "#a0a0a0", "#ffffff", "#a0a0a0",
		"#e0e0e0", "#ffffff", "#e0e0e0", "#c0c0c0", "#000000", "#c0c0c0",
	}},
	{utils.ThemeCatppuccin, "#1e1e2e", [13]string{
		"#7f849c", "#cdd6f4", "#ffffff", "#94e2d5", "#89b4fa", "#f9e2af", "#fab387",
		"#a6e3a1", "#f38ba8", "#89b4fa", "#cba6f7", "#313244", "#a6e3a1",
	}},
	{utils.ThemeCatppuccinLatte, "#eff1f5", [13]string{
		"#6c6f85", "#4c4f69", "#232634", "#117a80", "#1e66f5", "#8839ef", "#9a5a00",
		"#2f7a1f", "#d20f39", "#1e66f5", "#8839ef", "#e6e9ef", "#117a80",
	}},
	{utils.ThemeNord, "#2e3440", [13]string{
		"#7b88a1", "#d8dee9", "#eceff4", "#88c0d0", "#81a1c1", "#ebcb8b", "#d08770",
		"#a3be8c", "#d57780", "#81a1c1", "#b48ead", "#3b4252", "#8fbcbb",
	}},
	{utils.ThemeDracula, "#282a36", [13]string{
		"#7e8bbd", "#f8f8f2", "#ffffff", "#8be9fd", "#bd93f9", "#f1fa8c", "#ffb86c",
		"#50fa7b", "#ff5555", "#8be9fd", "#ff79c6", "#21222c", "#50fa7b",
	}},
	{utils.ThemeTokyoNight, "#1a1b26", [13]string{
		"#737aa2", "#c0caf5", "#ffffff", "#7dcfff", "#7aa2f7", "#e0af68", "#ff9e64",
		"#9ece6a", "#f7768e", "#7aa2f7", "#bb9af7", "#16161e", "#9ece6a",
	}},
	{utils.ThemeRosePine, "#191724", [13]string{
		"#908caa", "#e0def4", "#ffffff", "#9ccfd8", "#3e8fb0", "#f6c177", "#ebbcba",
		"#9ccfd8", "#eb6f92", "#c4a7e7", "#c4a7e7", "#26233a", "#3e8fb0",
	}},
	{utils.ThemeRosePineDawn, "#faf4ed", [13]string{
		"#797593", "#464261", "#26233a", "#286983", "#286983", "#8a5a10", "#a05a55",
		"#286983", "#a4516a", "#6e5a8c", "#6e5a8c", "#f2e9e1", "#56949f",
	}},
	{utils.ThemeSolarizedDark, "#002b36", [13]string{
		"#839496", "#93a1a1", "#fdf6e3", "#2aa198", "#268bd2", "#b58900", "#cb4b16",
		"#859900", "#e8514e", "#268bd2", "#d33682", "#002b36", "#859900",
	}},
	{utils.ThemeSolarizedLight, "#fdf6e3", [13]string{
		"#657b83", "#576d74", "#002b36", "#1f7a73", "#1a6ea8", "#8a6800", "#b84312",
		"#637200", "#c62a27", "#1a6ea8", "#b12c6c", "#eee8d5", "#637200",
	}},
	// Inspired by places in Minecraft. The colours start from its blocks and are
	// adjusted for contrast.
	{utils.ThemeOverworld, "#1f1710", [13]string{
		"#a08a70", "#e6d9c3", "#ffffff", "#7fc24a", "#5b9a3a", "#fce448", "#bd985f",
		"#80ff20", "#ff6a55", "#65d5ec", "#c9a06a", "#2f2217", "#6fae3e",
	}},
	{utils.ThemeNether, "#210b0b", [13]string{
		"#a87870", "#f3d9c4", "#fff4e0", "#ff9a3c", "#d9621e", "#fcdc74", "#d04c0d",
		"#4fd0b8", "#ff5c5c", "#3cc4c0", "#e0787a", "#3a1212", "#2fb0a8",
	}},
	{utils.ThemeTheEnd, "#150f1f", [13]string{
		"#8a7c9e", "#e6e4c2", "#fbfbdc", "#dce4a4", "#b48ab4", "#e79cf0", "#c09a6a",
		"#7fd6a8", "#ff6f7f", "#5fc9b4", "#c58ad0", "#2a1c38", "#b57fd0",
	}},
	{utils.ThemeDeepDark, "#0a1216", [13]string{
		"#5f7f88", "#c5d8d8", "#f2fff9", "#29dfeb", "#11a0a8", "#d4d4b4", "#0f8a92",
		"#4be3b0", "#ff6b6b", "#5fb8ff", "#7fd6d0", "#06262c", "#11b6b9",
	}},
	{utils.ThemeCherryGrove, "#fdeef3", [13]string{
		"#85606c", "#4a2c36", "#2a141c", "#b03a78", "#a84070", "#54701c", "#9a5a48",
		"#3f7a2a", "#c0202c", "#2b6a94", "#8f4468", "#f9dbe6", "#c4588f",
	}},
	// Green phosphor on a dark screen. Only the error colour is not green.
	{utils.ThemeGreenScreen, "#050a05", [13]string{
		"#4fa64f", "#5ee65e", "#b6ffb6", "#39ff5a", "#2a9d3f", "#9dff6b", "#3fbf3f",
		"#7dff7d", "#ff7a5c", "#5fe0a0", "#66d98a", "#0f2a12", "#2fdc4f",
	}},
}
