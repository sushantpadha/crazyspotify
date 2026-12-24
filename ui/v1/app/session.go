package app

import (
	"context"
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/session"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot"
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
// wins over the old snapshot.
func (m *Model) resumeSession() tea.Cmd {
	snap, ok := m.session.TakeResume()
	if !ok {
		return m.reload.start(m, true)
	}
	if !utils.GetConfig().Session.Resume || m.player == nil || m.playing || m.songInfo.Title != "" {
		return nil
	}
	if snap.PositionMs > 0 || snap.Shuffled {
		m.session.Loading(snap)
	}
	m.playbackErrors().resumeLoading(snap.URI)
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

// reloadState brings the last track back after the daemon restarted and lost
// it: paused, at the position where it stopped, as at app start. Two routes
// lead here. The event socket reconnects and /status says nothing is loaded
// (onStatus), or the crash screen's restart ends in a ready player (start from
// resumeSession).
type reloadState struct {
	empty  bool               // the restarted daemon has nothing loaded
	cancel context.CancelFunc // of the reload in flight; nil when none
}

// event: a lost socket cancels a reload in flight (the next restart starts a
// new one), and any loaded track means the daemon has something again, the
// reload's own or one the user started.
func (r *reloadState) event(ev models.PlayerEvent) {
	switch ev.Type {
	case models.EventTypeDisconnected:
		r.done()
	case models.EventTypeMetadata:
		r.done()
		r.empty = false
	}
}

// done ends the reload in flight, if any.
func (r *reloadState) done() {
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
}

// blocksPlay reports whether a play/pause result must not start the timer:
// the daemon has nothing to play.
func (r *reloadState) blocksPlay(playing bool) bool { return r.empty && playing }

// crashed: the daemon is gone, so it has nothing once it is back.
func (r *reloadState) crashed(m *Model) {
	r.done()
	r.holdTrack(m)
}

// holdTrack shows the last track paused at the position where it stopped.
func (r *reloadState) holdTrack(m *Model) {
	r.empty = true
	m.playing = false
	if snap, ok := m.session.Current(); ok {
		m.songInfo.Position = snap.PositionMs
	}
	m.updatePlayerStatus()
}

// onStatus reads the /status answer after a reconnect. A track means the
// daemon kept its state, a mere gap. No track or no session means it restarted.
func (r *reloadState) onStatus(m *Model, st *models.Status, err error) tea.Cmd {
	switch {
	case err == nil && st != nil && st.Track != nil:
		r.empty = false
		return nil
	case err == nil || errors.Is(err, librespot.ErrNoSession):
	default:
		return nil
	}
	r.holdTrack(m)
	return tea.Batch(m.followResync(models.PlayerEvent{Type: models.EventTypePaused}), r.start(m, false))
}

// start loads the last track paused, unless one is already on its way or the
// user turned resume off. ready says the daemon has answered as ready; if not,
// the load waits for it, since /status can say "no session" while it logs in.
func (r *reloadState) start(m *Model, ready bool) tea.Cmd {
	if !r.empty || r.cancel != nil || !utils.GetConfig().Session.Resume || m.player == nil {
		return nil
	}
	snap, ok := m.session.Current()
	if !ok {
		return nil
	}
	snap.Shuffled = m.player.Shuffled()
	if snap.PositionMs > 0 || snap.Shuffled {
		m.session.Loading(snap)
	}
	m.playbackErrors().resumeLoading(snap.URI)
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	p := m.player
	return func() tea.Msg {
		err := ctx.Err()
		if err == nil && !ready {
			err = p.WaitPlaybackReady(ctx)
		}
		if err == nil {
			err = p.LoadTrack(ctx, snap.URI, snap.ContextURI)
		}
		if err == nil || ctx.Err() != nil { // cancelled: a newer restart or track took over
			return nil
		}
		logger.Log.Warn().Err(err).Str("uri", snap.URI).Msg("reloading the last track after a daemon restart failed")
		return resumeFailedMsg{}
	}
}
