package mediacenter

import "github.com/sushantpadha/crazyspotify/ui/v1/medialist"

// SongList is the browser's list of a playlist's songs while the keyboard is on
// it, else nil (panel closed, pinned column focused).
func (m *Model) SongList() *medialist.Model {
	if !m.IsOpen() || m.rightActive() {
		return nil
	}
	return m.mediaPanel.SongList()
}

// MarkStale has the browser reload playlist's songs when they are next shown.
func (m *Model) MarkStale(playlist string) { m.mediaPanel.MarkStale(playlist) }
