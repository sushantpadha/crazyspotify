package app

import (
	"context"
	"errors"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/session"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// reloadState brings the last track back after the daemon lost it, paused at
// the position where it stopped, as at app start, and puts back the settings
// the daemon forgot. It starts from the event socket's reconnect when /status
// says nothing is loaded (onStatus), from the crash screen's restart
// (resumeSession), or from a lost Spotify session (sessionLost).
//
// What the daemon holds, in these fields:
//   - empty: nothing is loaded (restarted, lost its session or went inactive).
//   - away: playback is on another Spotify device, so the track is not ours to
//     reload. It lasts until a track plays here, across daemon restarts.
//   - pendingUntil: the user's play request has not been answered by a track or
//     an error yet. The daemon may have died with it, so the wait ends after
//     pickTimeout.
//   - job: the reload in flight, until its track is heard.
//   - owed: a reload left the track out because of pendingUntil; tick runs
//     one again once the wait is over.
//   - forgot: a reload started and the daemon's shuffle, which restarts off,
//     may not match the app's yet.
//
// A track is owed only when it is empty, not away and not pending.
type reloadState struct {
	empty        bool
	away         bool
	pendingUntil time.Time
	job          *reloadJob
	owed         bool
	forgot       bool
	first        *session.Snapshot // the startup resume, until its track is heard
}

// pickTimeout is how long a play request holds the reload back.
const pickTimeout = 30 * time.Second

// reloadJob is one reload: wait for the daemon, restore its settings, then
// load the track (when there is one to load). sent is set once the restore and
// load cmds are out; until then the load can be dropped on its own.
type reloadJob struct {
	ctx     context.Context
	cancel  context.CancelFunc
	restore []tea.Cmd
	snap    session.Snapshot
	load    bool
	sent    bool
}

// readiness says how a reload gets to a daemon that can take commands.
type readiness int

const (
	isReady     readiness = iota // the daemon has answered as ready
	waitReady                    // poll until it does; /status can say "no session" while it logs in
	waitRebuilt                  // its old session may still answer as ready: wait for it to go first
)

// reloadReadyMsg says the daemon can take commands: restore, then load.
type reloadReadyMsg struct{ job *reloadJob }

// reloadEndedMsg says a reload with nothing to load is done.
type reloadEndedMsg struct{ job *reloadJob }

// restorer is a feature with settings of the daemon that a restarted daemon
// forgets. Output and repeat are; the other ready hooks are not: art, cache and
// the pinned page work on the app's own data, and the playlist library and the
// pinned rows live on Spotify, not in the daemon.
type restorer interface{ restore(m *Model) tea.Cmd }

// event follows the daemon's events. A lost socket cancels a reload in flight
// (the next restart starts a new one). A loaded track means the daemon has
// something again, the reload's own or one someone else started.
func (r *reloadState) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	switch ev.Type {
	case models.EventTypeDisconnected:
		r.done()
		r.owed = false
	case models.EventTypeMetadata:
		if r.job == nil || !r.job.sent || !r.job.load { // not the reload's own track
			r.forgetShuffle(m)
		}
		r.forgot = false
		cmd := r.loadUnneeded(m)
		r.heard()
		return cmd
	case models.EventTypeActive:
		r.away = false
	case models.EventTypeInactive:
		r.away = true
		r.cancelInFlight(m)
		r.owed = false
		r.holdTrack(m)
		return m.followResync(models.PlayerEvent{Type: models.EventTypePaused})
	case models.EventTypePlaybackError:
		r.pendingUntil = time.Time{}
		if ev.PlaybackError != nil && ev.PlaybackError.Stage != "session" {
			r.owed = false
		}
	}
	return nil
}

// heard: a track is loaded here.
func (r *reloadState) heard() {
	r.empty, r.away, r.pendingUntil, r.first = false, false, time.Time{}, nil
	r.owed = false
}

// forgetShuffle shows shuffle off when the restarted daemon did not get it back.
func (r *reloadState) forgetShuffle(m *Model) {
	if r.forgot && m.player != nil {
		m.player.ForgetShuffle()
		m.updatePlayerStatus()
	}
	r.forgot = false
}

// dropLoad takes the track out of the reload. Settings not yet sent are still
// restored once the daemon is ready.
func (r *reloadState) dropLoad() {
	if r.job == nil || r.job.sent {
		r.done()
		return
	}
	r.job.load = false
}

// loadUnneeded: the daemon has a track, so it is ready for the settings now.
func (r *reloadState) loadUnneeded(m *Model) tea.Cmd {
	job := r.job
	r.dropLoad()
	if job == nil || job.sent {
		return nil
	}
	return r.proceed(m, job)
}

// pending: the user's play request is waiting for its track or error.
func (r *reloadState) pending(m *Model) bool { return m.clock().Before(r.pendingUntil) }

// done ends the reload in flight, if any.
func (r *reloadState) done() {
	if r.job != nil {
		r.job.cancel()
		r.job = nil
	}
}

// cancelInFlight drops the reload's track and its pending seek, so the old song
// cannot load over what the user starts.
func (r *reloadState) cancelInFlight(m *Model) {
	r.dropLoad()
	r.first = nil
	m.session.CancelLoading()
	m.playbackErrors().resumeLoading("")
}

// userPlay runs when the user's play request starts.
func (r *reloadState) userPlay(m *Model) {
	r.cancelInFlight(m)
	r.pendingUntil = m.clock().Add(pickTimeout)
}

// pickFailed: the play request failed, no track is coming.
func (r *reloadState) pickFailed() { r.pendingUntil = time.Time{} }

// playBlocked reports whether a play/pause result must not start the timer:
// the daemon has nothing to play. It says so, unless a track is on its way.
func (r *reloadState) playBlocked(m *Model, playing bool) bool {
	if !r.empty || !playing {
		return false
	}
	if (r.job == nil || !r.job.load) && !r.pending(m) {
		m.showNotice(queueNothingPlaying)
	}
	return true
}

// restoring reports whether a reload is about to restore the daemon's settings.
func (r *reloadState) restoring() bool { return r.job != nil }

// crashed: the daemon is gone, so it has nothing once it is back.
func (r *reloadState) crashed(m *Model) {
	r.done()
	r.pendingUntil, r.owed = time.Time{}, false
	r.holdTrack(m)
}

// sessionLost: the daemon lost its Spotify session and rebuilds it. With
// zeroconf it does that in this process and the socket stays up; otherwise the
// socket drops next, which cancels this reload for the restart's own.
func (r *reloadState) sessionLost(m *Model) tea.Cmd {
	r.holdTrack(m)
	r.done() // a reload in flight goes down with the old session
	return r.start(m, waitRebuilt)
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
		return r.statusTrack(m, st.Track.URI)
	case err == nil || errors.Is(err, librespot.ErrNoSession):
	default:
		return nil
	}
	r.holdTrack(m)
	return tea.Batch(m.followResync(models.PlayerEvent{Type: models.EventTypePaused}), r.start(m, waitReady))
}

// statusTrack treats a track in /status as the metadata event the gap may have
// swallowed: the reload's load finished without it, so its seek and shuffle
// still owe.
func (r *reloadState) statusTrack(m *Model, uri string) tea.Cmd {
	restore := r.loadUnneeded(m)
	r.forgot = false
	r.heard()
	m.playbackErrors().resumeLoading("")
	return tea.Batch(restore, m.finishResume(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{URI: uri}}))
}

// target is the track to load: the one the saver follows, or the startup
// resume that has not been heard yet.
func (r *reloadState) target(m *Model) (snap session.Snapshot, ok bool) {
	if !utils.GetConfig().Session.Resume || r.away || r.pending(m) {
		return snap, false
	}
	if snap, ok = m.session.Current(); ok {
		snap.Shuffled = m.player.Shuffled()
		return snap, true
	}
	if r.first != nil {
		return *r.first, true
	}
	return snap, false
}

// start restores the daemon's settings and loads the last track paused, unless
// one reload is already on its way or the daemon is not empty. The settings
// come back even when there is nothing to load (resume off, or playback on
// another device).
func (r *reloadState) start(m *Model, wait readiness) tea.Cmd {
	if !r.empty || r.job != nil || m.player == nil {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &reloadJob{ctx: ctx, cancel: cancel}
	for _, f := range m.features {
		if rf, ok := f.(restorer); ok {
			if c := rf.restore(m); c != nil {
				job.restore = append(job.restore, c)
			}
		}
	}
	if job.snap, job.load = r.target(m); job.load {
		if job.snap.PositionMs > 0 || job.snap.Shuffled {
			m.session.Loading(job.snap)
		}
		m.playbackErrors().resumeLoading(job.snap.URI)
	}
	r.job, r.forgot = job, true
	r.owed = !job.load && r.pending(m) && !r.away && utils.GetConfig().Session.Resume
	if wait == isReady {
		return r.proceed(m, job)
	}
	p := m.player
	return func() tea.Msg {
		var err error
		if wait == waitRebuilt {
			err = p.WaitPlaybackRebuilt(ctx)
		} else {
			err = p.WaitPlaybackReady(ctx)
		}
		switch {
		case err == nil:
			return reloadReadyMsg{job}
		case ctx.Err() != nil: // cancelled: a newer restart or track took over
			return nil
		}
		logger.Log.Warn().Err(err).Msg("waiting for the restarted daemon failed")
		return resumeFailedMsg{}
	}
}

// ready: the daemon can take commands.
func (r *reloadState) ready(m *Model, msg reloadReadyMsg) tea.Cmd {
	if msg.job != r.job || msg.job.sent { // cancelled, replaced or already sent
		return nil
	}
	return r.proceed(m, msg.job)
}

// proceed restores the settings, then loads the track, in this order: the
// daemon applies the output and repeat mode to the track it loads.
func (r *reloadState) proceed(m *Model, job *reloadJob) tea.Cmd {
	job.sent = true
	if !job.load && !r.pending(m) {
		r.forgetShuffle(m)
	}
	cmds := slices.Clone(job.restore)
	p := m.player
	return tea.Sequence(append(cmds, func() tea.Msg {
		if !job.load {
			return reloadEndedMsg{job}
		}
		err := p.LoadTrack(job.ctx, job.snap.URI, job.snap.ContextURI)
		if err == nil || job.ctx.Err() != nil {
			return nil
		}
		logger.Log.Warn().Err(err).Str("uri", job.snap.URI).Msg("reloading the last track after a daemon restart failed")
		return resumeFailedMsg{}
	})...)
}

// ended: a reload with nothing to load has restored the settings.
func (r *reloadState) ended(msg reloadEndedMsg) {
	if msg.job == r.job {
		r.done()
	}
}

// tick reloads the track a pending play request held back.
func (r *reloadState) tick(m *Model) tea.Cmd {
	if !r.owed || r.job != nil || r.pending(m) {
		return nil
	}
	r.owed = false
	return r.start(m, waitReady)
}
