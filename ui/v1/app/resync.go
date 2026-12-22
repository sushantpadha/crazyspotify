package app

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// Events sent while the event socket was down are lost, so after a reconnect
// the track, position and playing state are read from /status once.
type resyncFeature struct{ noFeature }

type resyncMsg struct{ status *models.Status }

func (*resyncFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	p := m.player
	if ev.Type != models.EventTypeReconnected || p == nil {
		return nil
	}
	return func() tea.Msg {
		st, err := p.Status(context.Background())
		if err != nil || st == nil {
			logger.Log.Warn().Err(err).Msg("reading status after reconnect failed")
			return nil
		}
		return resyncMsg{status: st}
	}
}

func (*resyncFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	done, ok := msg.(resyncMsg)
	if !ok {
		return nil, false
	}
	st := done.status
	var cmd tea.Cmd
	m.playing = !st.Paused && !st.Stopped
	switch t := st.Track; {
	case t == nil:
	case t.URI != m.songInfo.URI: // the track changed during the gap
		ev := models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
			URI: t.URI, Name: t.Name, ArtistNames: t.ArtistNames, AlbumName: t.AlbumName,
			Position: t.Position, Duration: t.Duration,
		}}
		m.applyPlayerEvent(ev)
		cmd = m.lyricsOnEvent(ev)
	default:
		m.songInfo.Position, m.songInfo.Duration = t.Position, t.Duration
	}
	m.updatePlayerStatus()
	return cmd, true
}
