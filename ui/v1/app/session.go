package app

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/session"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

func newSession() *session.Saver {
	s, err := session.New(time.Now)
	if err != nil {
		logger.Log.Warn().Err(err).Msg("loading last session failed; nothing to resume")
	}
	return s
}

// resumeSession loads the last session's track paused, once, after the player
// is ready. Position and shuffle follow in finishResume, once the daemon has
// loaded the track. Failures are logged only: the app starts empty.
// A track already known by then (e.g. transferred here via Spotify Connect)
// wins over the old snapshot, and so does `crazyspotify play` (launch.go).
func (m *Model) resumeSession() tea.Cmd {
	if m.launching().holdsResume() {
		return m.reload.start(m, isReady)
	}
	snap, ok := m.session.TakeResume()
	if !ok {
		return m.reload.start(m, isReady)
	}
	if !utils.GetConfig().Session.Resume || m.player == nil || m.playing || m.songInfo.Title != "" {
		return nil
	}
	if snap.PositionMs > 0 || snap.Shuffled {
		m.session.Loading(snap)
	}
	m.playbackErrors().resumeLoading(snap.URI)
	m.reload.first = &snap
	p := m.player
	return func() tea.Msg {
		if err := p.LoadTrack(context.Background(), snap.URI, snap.ContextURI); err != nil {
			logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("resuming last session failed")
			return resumeFailedMsg{}
		}
		return nil
	}
}

// resumeFailedMsg reports that the paused resume load failed, so no metadata
// event will finish it.
type resumeFailedMsg struct{}

// finishResume seeks the resumed track and restores shuffle once ev reports it
// loaded. The daemon loads asynchronously after /player/play answers and
// silently drops a seek that arrives before.
func (m *Model) finishResume(ev models.PlayerEvent) tea.Cmd {
	snap, ok := m.session.Loaded(ev)
	if !ok {
		return nil
	}
	p := m.player
	return func() tea.Msg {
		ctx := context.Background()
		var err error
		if snap.PositionMs > 0 {
			err = p.Seek(ctx, snap.PositionMs, false)
		}
		if err == nil && snap.Shuffled {
			if err = p.Shuffle(ctx, true); err == nil {
				return shuffleOkMsg{}
			}
		}
		if err != nil {
			logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("resuming last session position failed")
		}
		return nil
	}
}
