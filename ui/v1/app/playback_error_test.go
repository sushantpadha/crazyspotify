package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

func playbackError(stage, kind, message string) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypePlaybackError, PlaybackError: &models.PlaybackErrorEventData{
		URI: "spotify:track:bad", Stage: stage, Kind: kind, Unplayable: kind == "restricted" || kind == "unsupported",
		Message: message,
	}}
}

func TestPlaybackErrorMessages(t *testing.T) {
	long := "load track: fetching audio key: Get https://spclient.wg.spotify.com/x: dial tcp: i/o timeout"
	tests := []struct {
		name string
		ev   models.PlayerEvent
		want string
	}{
		{"restricted", playbackError("load", "restricted", "media is restricted"), "Spotify refused to play this song"},
		{"audio key", playbackError("load", "unknown", "failed retrieving aes key with code 1"), "Spotify refused to play this song"},
		{"unsupported", playbackError("load", "unsupported", "no supported formats"), "This song has no playable format"},
		{"rate limited", playbackError("load", "rate_limited", long), "Spotify rate limit: wait and try again"},
		{"network", playbackError("playback", "network", long), "Network error: playback failed"},
		{"timeout", playbackError("load", "timeout", long), "Spotify took too long to answer"},
		{"server", playbackError("load", "server", long), "Spotify server error"},
		{"session", playbackError("session", "network", "lost the connection to Spotify"), "Spotify session lost, reconnecting…"},
		{"resume", playbackError("resume", "restricted", ""), "Spotify refused to play this song"},
		{"unknown, chain", playbackError("playback", "unknown", long), "Playback failed"},
		{"unknown, short", playbackError("playback", "unknown", "decoder died"), "Playback failed: decoder died"},
		{"rejected, none", playbackError("load", "rejected", ""), "Playback failed"},
	}
	for _, tc := range tests {
		for _, panel := range []bool{false, true} {
			name := tc.name + "/panel closed"
			if panel {
				name = tc.name + "/panel open"
			}
			t.Run(name, func(t *testing.T) {
				h := newHarness(t, 120, 40)
				h.Emit(testSongEvent())
				if panel {
					h.Key("tab")
				}
				h.Emit(tc.ev)
				if got := h.m.mediaCenter.Notice(); got != tc.want {
					t.Fatalf("notice %q, want %q", got, tc.want)
				}
				if v := h.View(); !strings.Contains(v, tc.want) {
					t.Fatalf("view lacks %q:\n%s", tc.want, v)
				}
				for _, bad := range []string{" d ", "press d", "device", "aes", "Get https"} {
					if strings.Contains(tc.want, bad) {
						t.Fatalf("message %q mentions %q", tc.want, bad)
					}
				}
			})
		}
	}
}

// Mono shows errors in reverse video, so it tells an error from a plain notice.
func TestPlaybackErrorUsesErrorStyle(t *testing.T) {
	useTheme(t, utils.ThemeMono)
	h := newHarness(t, 120, 40)
	h.Emit(playbackError("load", "restricted", ""))
	const text = "Spotify refused to play this song"
	if got := reversed(lineWith(t, h.rawView(), text)); !strings.Contains(got, text) {
		t.Fatalf("reversed %q, want the message in the error style", got)
	}
}

// A null payload still decodes to an empty event.
func TestPlaybackErrorWithoutDetails(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(models.PlayerEvent{Type: models.EventTypePlaybackError})
	if got := h.m.mediaCenter.Notice(); got != "Playback failed" {
		t.Fatalf("notice %q", got)
	}
}

func TestPlaybackErrorFitsNarrowScreen(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Emit(playbackError("load", "rate_limited", ""))
	if v := h.View(); !strings.Contains(v, "Spotify rate limit") {
		t.Fatalf("message not shown at 80x24:\n%s", v)
	}
}

// playRequest starts a play request without running it, as /player/play
// answers later than events can arrive.
func playRequest(h *harness) func() {
	h.t.Helper()
	cmd := h.m.handlePlayTrackRequest(common.MediaRequest{Kind: common.PlayTrack, EntityURI: "spotify:track:bad"})
	return func() { h.run(cmd) }
}

func TestPlaybackErrorBeforePlayAnswer(t *testing.T) {
	h := newHarness(t, 120, 40)
	answer := playRequest(h)
	h.Emit(playbackError("load", "restricted", ""))
	answer() // the answer comes after the error
	if h.m.playing {
		t.Fatal("playing after an error that came before the answer")
	}
	if got := h.m.mediaCenter.Notice(); got != "Spotify refused to play this song" {
		t.Fatalf("notice %q", got)
	}
}

func TestPlaybackErrorAfterPlayAnswer(t *testing.T) {
	h := newHarness(t, 120, 40)
	playRequest(h)()
	if !h.m.playing {
		t.Fatal("not playing after the answer")
	}
	h.Emit(playbackError("load", "restricted", ""))
	if h.m.playing {
		t.Fatal("still playing after the error")
	}
}

func TestNextPlayRequestIgnoresOlderError(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Emit(playbackError("load", "restricted", ""))
	playRequest(h)()
	if !h.m.playing {
		t.Fatal("an old error stopped a new play request")
	}
}

func TestPlaybackErrorThenSkipToNextSong(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	playRequest(h)()
	h.Emit(playbackError("load", "restricted", ""))
	h.Emit(trackMeta("spotify:track:next", "Next Song", ""))
	h.Emit(playingEvent)
	if !h.m.playing {
		t.Fatal("the song after the error is not playing")
	}
	if h.m.songInfo.Title != "Next Song" {
		t.Fatalf("song %q", h.m.songInfo.Title)
	}
	// the error stays readable, the song is not drawn over it
	if got := h.m.mediaCenter.Notice(); got != "Spotify refused to play this song" {
		t.Fatalf("notice %q", got)
	}
	h.listen(c, 2*time.Second)
	if got := h.m.mediaCenter.Notice(); got == "" {
		t.Fatal("error went away early")
	}
	h.listen(c, 2*time.Second)
	if got := h.m.mediaCenter.Notice(); got != "" {
		t.Fatalf("error stuck: %q", got)
	}
	if v := h.View(); !strings.Contains(v, "Next Song") {
		t.Fatalf("song not shown after the error:\n%s", v)
	}
}

func TestSeveralPlaybackErrorsInARow(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	const text = "Spotify refused to play this song"
	for range 5 {
		h.Emit(playbackError("load", "restricted", ""))
		h.listen(c, time.Second)
		if got := h.m.mediaCenter.Notice(); got != text {
			t.Fatalf("notice %q between errors", got)
		}
	}
	h.Emit(trackMeta("spotify:track:next", "Next Song", ""))
	h.Emit(playingEvent)
	h.listen(c, time.Second) // 2 s after the last error
	if got := h.m.mediaCenter.Notice(); got != text {
		t.Fatalf("notice %q, the last error should still show", got)
	}
	h.listen(c, time.Second) // 3 s
	if got := h.m.mediaCenter.Notice(); got != "" {
		t.Fatalf("notice stuck: %q", got)
	}
}

func TestFailedSongIsNotHeard(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, 10*time.Second) // song one, 10 s heard
	answer := playRequest(h)   // asks for a song that fails
	h.Emit(playbackError("load", "unsupported", ""))
	answer()
	h.listen(c, 5*time.Minute)
	h.frame(c, 5*time.Minute)
	if got := h.m.history.Tracks(); len(got) != 0 {
		t.Fatalf("history recorded %+v for a failed song", got)
	}
	h.m.session.Save(false)
	if got := savedSession(t); got.PositionMs != 10000 {
		t.Fatalf("saved position %d, want 10000: the failed song counted as heard", got.PositionMs)
	}
	h.wantPosition(10000)
}
