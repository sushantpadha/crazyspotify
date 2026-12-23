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
	var cmds []tea.Cmd
	// history and session missed the same events as the screen did
	follow := func(ev models.PlayerEvent) {
		m.session.OnEvent(ev)
		cmds = append(cmds, m.playRecorded(m.history.OnEvent(ev)))
	}
	m.playing = !st.Paused && !st.Stopped
	switch t := st.Track; {
	case t == nil:
	case t.URI != m.songInfo.URI: // the track changed during the gap
		ev := models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
			URI: t.URI, Name: t.Name, ArtistNames: t.ArtistNames, AlbumName: t.AlbumName,
			Position: t.Position, Duration: t.Duration,
		}}
		if st.ContextURI != nil {
			ev.Metadata.ContextURI = *st.ContextURI
		}
		m.applyPlayerEvent(ev)
		follow(ev)
		cmds = append(cmds, m.lyricsOnEvent(ev))
	default:
		m.songInfo.Position, m.songInfo.Duration = t.Position, t.Duration
		m.session.Resync(t.Position, st.ContextURI)
		if st.ContextURI != nil {
			m.history.SetContext(t.URI, *st.ContextURI)
		}
	}
	// after the track, so the time counts for the one playing now
	if m.playing {
		follow(models.PlayerEvent{Type: models.EventTypePlaying})
	} else {
		follow(models.PlayerEvent{Type: models.EventTypePaused})
	}
	m.updatePlayerStatus()
	return tea.Batch(cmds...), true
}
