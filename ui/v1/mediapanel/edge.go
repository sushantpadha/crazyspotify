package mediapanel

import (
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/medialist"
)

// SongList is the list on screen when it shows a playlist's songs and has the
// keyboard, else nil.
func (m *Model) SongList() *medialist.Model {
	l := m.activePanel().activeList()
	if m.searchFocused || l.Request().Kind != common.GetPlaylistTracks {
		return nil
	}
	return l
}
