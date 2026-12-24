package app

import (
	"regexp"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// maxDetail is the longest daemon message shown after "Playback failed". The
// display is narrow, and longer texts are Go error chains.
const maxDetail = 30

var aesKeyRe = regexp.MustCompile(`(?i)aes key`)

// playbackErrorFeature shows the daemon's playback_error events and stops the
// clocks for a song that did not play.
//
// /player/play answers before the track has loaded, so playTrackOkMsg sets
// playing on a song that may already have failed or is about to. The flag tells
// that message that an error came after the play request.
type playbackErrorFeature struct {
	noFeature
	failed bool // an error arrived since the last play request, and nothing has played since

	// resuming is the URI of the track the app itself loads paused, at startup
	// or after a daemon restart. Its load error is the user's business only if
	// they started a song: nothing was pressed, so the failure stays quiet.
	// Session.Loading cannot tell, as it is set only when there is a position
	// or shuffle to restore.
	resuming string
}

func (m *Model) playbackErrors() *playbackErrorFeature {
	for _, f := range m.features {
		if p, ok := f.(*playbackErrorFeature); ok {
			return p
		}
	}
	return &playbackErrorFeature{}
}

// playRequested runs when a play request starts: older errors are not its own.
func (f *playbackErrorFeature) playRequested() {
	f.failed = false
	f.resuming = "" // the user's song, even the same one, is not a resume
}

// resumeLoading runs when the app loads uri by itself.
func (f *playbackErrorFeature) resumeLoading(uri string) { f.resuming = uri }

// quietFailure reports whether pe is the load error of the app's own resume.
func (f *playbackErrorFeature) quietFailure(pe *models.PlaybackErrorEventData) bool {
	return f.resuming != "" && pe.Stage != "session" && (pe.URI == "" || pe.URI == f.resuming)
}

// playAnswered says whether the daemon's answer to a play request means the
// song is playing. It is not when its error came first.
func (f *playbackErrorFeature) playAnswered() bool { return !f.failed }

func (f *playbackErrorFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	switch ev.Type {
	case models.EventTypeMetadata, models.EventTypePlaying:
		f.failed = false // a song is playing: the skip after an error, or a retry
		f.resuming = ""
	case models.EventTypeDisconnected:
		f.resuming = "" // the reload is cancelled with the socket
	case models.EventTypePlaybackError:
		pe := ev.PlaybackError
		if pe == nil {
			return nil
		}
		logger.Log.Warn().
			Str("stage", pe.Stage).Str("kind", pe.Kind).Str("uri", pe.URI).
			Str("context_uri", pe.ContextURI).Bool("unplayable", pe.Unplayable).
			Str("message", pe.Message).Msg("playback error")
		if f.quietFailure(pe) {
			f.resuming = ""
			m.session.CancelLoading() // the seek must not reach a later song
			m.reload.done()
			return nil
		}
		f.failed = true
		// held: the metadata of the song the daemon skips to must not cover it
		m.holdError(playbackErrorText(pe))
		// Nothing is heard until a playing event says so. This also undoes the
		// playing state playTrackOkMsg set when it came first.
		m.playing = false
		m.updatePlayerStatus()
		cmd := m.followResync(models.PlayerEvent{Type: models.EventTypePaused})
		if pe.Stage == "session" {
			cmd = tea.Batch(cmd, m.reload.sessionLost(m))
		}
		return cmd
	}
	return nil
}

// playbackErrorText is the short message for e. The full event is logged.
func playbackErrorText(e *models.PlaybackErrorEventData) string {
	switch {
	case e.Stage == "session":
		return "Spotify session lost, reconnecting…"
	case e.Kind == "restricted", aesKeyRe.MatchString(e.Message):
		return "Spotify refused to play this song"
	case e.Kind == "unsupported":
		return "This song has no playable format"
	case e.Kind == "rate_limited":
		return "Spotify rate limit: wait and try again"
	case e.Kind == "network":
		return "Network error: playback failed"
	case e.Kind == "timeout":
		return "Spotify took too long to answer"
	case e.Kind == "server":
		return "Spotify server error"
	}
	if msg := strings.TrimSpace(e.Message); msg != "" && !strings.ContainsAny(msg, ":\n") && utf8.RuneCountInString(msg) <= maxDetail {
		return "Playback failed: " + msg
	}
	return "Playback failed"
}
