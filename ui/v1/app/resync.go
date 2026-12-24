package app

import (
	"context"
	"errors"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/librespot"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

const (
	// resyncTries counts the first read. Each one already covers the client's
	// quick retries of a 5xx or a transport error, so the pause is long.
	resyncTries = 4
	resyncPause = 3 * time.Second
)

// Events sent while the event socket was down are lost, so after a reconnect
// the track, position and playing state are read from /status. The session and
// history clocks stay stopped until then, so a failed read is tried again.
type resyncFeature struct {
	noFeature
	gen     int       // of the last disconnect or reconnect; older answers are dropped
	tries   int       // reads started for gen
	retry   bool      // no event has named the track since the reconnect
	waiting bool      // nothing has told the clocks what is heard since the reconnect
	meta    int       // metadata events seen
	state   int       // playing, paused and stopped events seen
	due     time.Time // of the next read; zero when none is scheduled
}

var errOutdated = errors.New("the track changed during the read")

// resyncMsg is the answer to one read: status, or the error.
type resyncMsg struct {
	gen    int
	meta   int // event counts when the read started
	state  int
	status *models.Status
	err    error
}

func (r *resyncFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	return tea.Batch(m.reload.event(m, ev), r.follow(m, ev))
}

func (r *resyncFeature) follow(m *Model, ev models.PlayerEvent) tea.Cmd {
	switch ev.Type {
	case models.EventTypeDisconnected:
		r.gen++
		r.retry, r.waiting, r.due = false, false, time.Time{}
	case models.EventTypeReconnected:
		r.gen++
		r.tries, r.retry, r.waiting, r.due = 0, true, true, time.Time{}
		return r.read(m)
	case models.EventTypeMetadata:
		r.meta++
		r.retry = false
		r.settle()
	case models.EventTypePlaying, models.EventTypePaused, models.EventTypeStopped:
		r.state++
		r.waiting = false // the clocks follow this event
		r.settle()
	}
	return nil
}

// settle ends the reads once events have told both the track and the state.
func (r *resyncFeature) settle() {
	if !r.retry && !r.waiting {
		r.due = time.Time{}
	}
}

func (r *resyncFeature) tick(m *Model) tea.Cmd {
	reload := m.reload.tick(m)
	if r.due.IsZero() || m.clock().Before(r.due) {
		return reload
	}
	r.due = time.Time{}
	return tea.Batch(reload, r.read(m))
}

func (r *resyncFeature) read(m *Model) tea.Cmd {
	p, gen, meta, state := m.player, r.gen, r.meta, r.state
	if p == nil {
		return nil
	}
	r.tries++
	return func() tea.Msg {
		// a request that hangs must not hold back the next try
		ctx, cancel := context.WithTimeout(context.Background(), librespot.TransportTimeout)
		defer cancel()
		st, err := p.Status(ctx)
		if err == nil && st == nil {
			err = errors.New("empty status")
		}
		return resyncMsg{gen: gen, meta: meta, state: state, status: st, err: err}
	}
}

func (r *resyncFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	done, ok := msg.(resyncMsg)
	if !ok {
		return nil, false
	}
	cmd := r.answer(m, done)
	if done.gen == r.gen && done.meta == r.meta { // after the status is applied: it may say playing
		cmd = tea.Batch(cmd, m.reload.onStatus(m, done.status, done.err))
	}
	return cmd, true
}

func (r *resyncFeature) answer(m *Model, done resyncMsg) tea.Cmd {
	if done.meta != r.meta { // an event named the track since
		done.err = errOutdated
	}
	switch {
	case done.gen != r.gen:
		return nil
	case done.err == nil:
		r.retry, r.waiting, r.due = false, false, time.Time{}
		return m.applyStatus(done.status, done.state != r.state)
	}
	logger.Log.Warn().Err(done.err).Int("try", r.tries).Msg("reading status after reconnect failed")
	switch {
	case !r.retry && !r.waiting:
	case r.tries < resyncTries:
		r.due = m.clock().Add(resyncPause)
	default:
		r.retry = false
		if !r.waiting {
			break
		}
		r.waiting = false
		// with no session nothing is heard, whatever the screen says
		if errors.Is(done.err, librespot.ErrNoSession) {
			m.playing = false
			m.updatePlayerStatus()
		} else if m.playing {
			return m.restartClocks()
		}
	}
	return nil
}

// followResync feeds history and session, which missed the same events as the
// screen did.
func (m *Model) followResync(ev models.PlayerEvent) tea.Cmd {
	m.session.OnEvent(ev)
	return m.playRecorded(m.history.OnEvent(ev))
}

// restartClocks goes by what the screen shows, which kept counting through the
// gap. The gap itself does not count as listening.
func (m *Model) restartClocks() tea.Cmd {
	m.session.Resync(m.songInfo.Position, nil)
	return m.followResync(models.PlayerEvent{Type: models.EventTypePlaying})
}

// keepState leaves the playing state alone: an event newer than the read set it.
func (m *Model) applyStatus(st *models.Status, keepState bool) tea.Cmd {
	var cmds []tea.Cmd
	follow := func(ev models.PlayerEvent) { cmds = append(cmds, m.followResync(ev)) }
	if !keepState {
		m.playing = !st.Paused && !st.Stopped
	}
	switch t := st.Track; {
	case t == nil:
	case t.URI != m.songInfo.URI: // the track changed during the gap
		ev := models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
			URI: t.URI, Name: t.Name, ArtistNames: t.ArtistNames, AlbumName: t.AlbumName,
			Position: t.Position, Duration: t.Duration, AlbumCoverURL: t.AlbumCoverURL,
		}}
		if st.ContextURI != nil {
			ev.Metadata.ContextURI = *st.ContextURI
		}
		m.applyPlayerEvent(ev)
		follow(ev)
		cmds = append(cmds, m.lyricsOnEvent(ev))
		// not featuresEvent: resync would count it as an event that named the track
		q := m.queueFeature()
		ctx, album := q.contextURI, q.album // an unnamed context stays as it was
		if st.ContextURI != nil {
			ctx, album = *st.ContextURI, t.AlbumName
		}
		cmds = append(cmds, q.setContext(m, ctx, album))
	default:
		m.songInfo.Position, m.songInfo.Duration = t.Position, t.Duration
		m.session.Resync(t.Position, st.ContextURI)
		if st.ContextURI != nil {
			m.history.SetContext(t.URI, *st.ContextURI)
			cmds = append(cmds, m.queueFeature().setContext(m, *st.ContextURI, m.songInfo.Album))
		}
	}
	if t := st.Track; t != nil {
		cmds = append(cmds, m.artFeature().track(m, t.URI, coverURL(t.AlbumCoverURL)))
	}
	// after the track, so the time counts for the one playing now
	if m.playing {
		follow(models.PlayerEvent{Type: models.EventTypePlaying})
	} else {
		follow(models.PlayerEvent{Type: models.EventTypePaused})
	}
	m.updatePlayerStatus()
	return tea.Batch(cmds...)
}
