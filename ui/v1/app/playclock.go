package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/ticker"
)

// syncPosition moves the playback position by the time that passed on m.clock
// since the last sync, so a stalled app catches up. Update calls it before msg
// is applied: the time is credited under the old playing state, and a new
// position or state starts counting from now. Time spent paused, loading or
// before playback is dropped.
func (m *Model) syncPosition(msg tea.Msg) {
	switch msg.(type) {
	case ticker.TickFastMsg, playerEventMsg, playPauseOkMsg, playTrackOkMsg, resyncMsg:
	default:
		return
	}
	now := m.clock()
	if !m.playing || m.positionAt.IsZero() {
		m.positionAt = now
		return
	}
	ms := now.Sub(m.positionAt).Milliseconds()
	// Advance the anchor by whole ms only, so the remainder is not lost.
	m.positionAt = m.positionAt.Add(time.Duration(ms) * time.Millisecond)
	m.advancePlayback(int(ms))
}
