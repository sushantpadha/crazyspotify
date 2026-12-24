package displayscreen

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	ansi "github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

const scrollGap = "   "

func (m *Model) SetDisplayFromSong(song common.SongInfo) {
	if song.Title == "" {
		return
	}
	m.song = song
	m.display = m.songLine()
	m.isError = false
	m.scrollOffset = 0
}

func (m *Model) songLine() string {
	separator := " • "
	title := m.styles.primary.Render(m.song.Title)
	if m.song.Liked {
		title += m.styles.primary.Render(" ♥")
	}
	return title +
		m.styles.accent.Render(separator) +
		m.styles.muted.Render(m.song.Artist) +
		m.styles.accent.Render(separator) +
		m.styles.muted.Render(m.song.Album)
}

func (m *Model) Update(tea.Msg) tea.Cmd {
	return nil
}

func (m *Model) NextFrame() tea.Cmd {
	if span := m.scrollSpan(m.display); span > 0 {
		// The first pass also scrolls through the lead-in; after that it loops.
		lead := scrollLead(m.display, max(0, m.width-2))
		m.scrollOffset++
		if m.scrollOffset >= lead+span {
			m.scrollOffset = lead
		}
	}
	return ticker.DoTick()
}

// scrollLead is the blank run before the first pass of a scrolling text, so it
// starts with its first word centred instead of flush left.
func scrollLead(text string, width int) int {
	first, _, _ := strings.Cut(strings.TrimSpace(ansi.Strip(text)), " ")
	return max(0, (width-textutil.Width(first))/2)
}

func (m *Model) scrollText(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if textutil.Width(text) <= width {
		return text
	}

	base := text + scrollGap
	track := base + base
	span := m.scrollSpan(text)
	if span == 0 {
		return strings.Repeat(" ", width)
	}

	if lead := scrollLead(text, width); m.scrollOffset < lead {
		pad := lead - m.scrollOffset
		return strings.Repeat(" ", pad) + ansi.Cut(track, 0, width-pad)
	}
	start := (m.scrollOffset - scrollLead(text, width)) % span
	return ansi.Cut(track, start, start+width)
}

func (m *Model) scrollSpan(text string) int {
	if text == "" {
		return 0
	}
	return textutil.Width(text + scrollGap)
}

// ResetDisplay shows the idle banner again.
func (m *Model) ResetDisplay() {
	m.SetDisplay(idleDisplay)
}
