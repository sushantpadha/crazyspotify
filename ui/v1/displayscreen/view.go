package displayscreen

import (
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

func (m *Model) View() string {
	raw := m.display
	contentWidth := max(0, m.width-2)
	plain, marquee := m.styles.muted, m.styles.marquee
	if m.isError {
		// styled before scrolling, so the lead-in and the gap stay unstyled
		raw = theme.Current().ErrorStyle().Render(raw)
		plain, marquee = lipgloss.NewStyle(), lipgloss.NewStyle()
	}
	styled := plain.Render(raw)
	if contentWidth > 0 {
		if textutil.Width(raw) > contentWidth {
			styled = marquee.Render(m.scrollText(raw, contentWidth))
		}
		styled = lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(styled)
	}
	return m.styles.panel.Width(m.width).Height(m.height).Render(styled)
}
