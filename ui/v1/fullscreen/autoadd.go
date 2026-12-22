package fullscreen

import (
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

const autoAddText = " auto-add: "

// AutoAdd is the "● auto-add: X" indicator in at most cells columns, the name
// cut first and the rest in style. It is "" when not even that fits.
func AutoAdd(name string, cells int, style lipgloss.Style) string {
	room := cells - textutil.Width("●"+autoAddText)
	if room < 1 {
		return ""
	}
	dot := lipgloss.NewStyle().Foreground(theme.Current().OK).Render("●")
	return dot + style.Render(autoAddText+textutil.Truncate(name, room))
}
