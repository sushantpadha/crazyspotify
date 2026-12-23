package displayscreen

import (
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

const idleDisplay = "crazyspotify: terminal music player"

type Model struct {
	width        int
	height       int
	display      string
	song         common.SongInfo // the song on display; zero for other text
	isError      bool            // display is a failed action's message
	scrollOffset int
	styles       styles
}

type styles struct {
	panel   lipgloss.Style
	primary lipgloss.Style
	accent  lipgloss.Style
	muted   lipgloss.Style
	marquee lipgloss.Style
}

func NewModel() Model {
	return Model{display: idleDisplay, styles: newStyles()}
}

// Restyle re-applies the current theme after a live theme change.
func (m *Model) Restyle() {
	m.styles = newStyles()
	if m.song.Title != "" { // the song line holds its colours; the scroll stays
		m.display = m.songLine()
	}
}

func newStyles() styles {
	return styles{
		panel: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(theme.Current().AccentDim).
			Foreground(theme.Current().Text),
		primary: lipgloss.NewStyle().Foreground(theme.Current().Title).Bold(true),
		accent:  lipgloss.NewStyle().Foreground(theme.Current().Accent),
		muted:   lipgloss.NewStyle().Foreground(theme.Current().Text),
		marquee: lipgloss.NewStyle().Foreground(theme.Current().Accent).Bold(true),
	}
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *Model) SetDisplay(s string) {
	m.display = s
	m.song = common.SongInfo{}
	m.isError = false
	m.scrollOffset = 0
}

// SetError shows s in the theme's error style, until the display next changes.
func (m *Model) SetError(s string) {
	m.SetDisplay(s)
	m.isError = true
}
