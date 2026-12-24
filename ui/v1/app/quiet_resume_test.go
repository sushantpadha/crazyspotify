package app

import (
	"net/http"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

func loadError(uri, stage string) models.PlayerEvent {
	return models.PlayerEvent{Type: models.EventTypePlaybackError, PlaybackError: &models.PlaybackErrorEventData{
		URI: uri, Stage: stage, Kind: "restricted", Unplayable: true,
	}}
}

func wantNoNotice(t *testing.T, h *harness) {
	t.Helper()
	if got := h.m.mediaCenter.Notice(); got != "" {
		t.Fatalf("notice %q, want none", got)
	}
}

func wantErrNotice(t *testing.T, h *harness, want string) {
	t.Helper()
	if got := h.m.mediaCenter.Notice(); got != want {
		t.Fatalf("notice %q, want %q", got, want)
	}
}

func pickSong(h *harness, uri string) {
	h.t.Helper()
	h.run(h.m.handlePlayTrackRequest(common.MediaRequest{Kind: common.PlayTrack, EntityURI: uri}))
}

func TestStartupResumeLoadErrorIsQuiet(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	h := newHarnessIn(t, dir, 120, 40)
	h.daemon.Reset()
	h.Emit(loadError("spotify:track:one", "load"))
	wantNoNotice(t, h)
	// the pending seek is gone: it cannot apply to a later song
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("stale resume sent %v", got)
	}
}

func TestReloadWithoutPositionLoadErrorIsQuiet(t *testing.T) {
	h, _ := playingHarness(t) // position 0, no shuffle: no seek to restore
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	h.Emit(loadError("spotify:track:one", "load"))
	wantNoNotice(t, h)
	if h.m.reload.cancel != nil {
		t.Fatal("reload still in flight")
	}
}

func TestSongPickedDuringResumeShowsItsError(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	for name, uri := range map[string]string{"other song": "spotify:track:bad", "same song": "spotify:track:one"} {
		t.Run(name, func(t *testing.T) {
			h := newHarnessIn(t, dir, 120, 40)
			pickSong(h, uri)
			h.Emit(loadError(uri, "load"))
			wantErrNotice(t, h, "Spotify refused to play this song")
		})
	}
}

func TestSameSongPickedAfterQuietFailureShowsItsError(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(loadError("spotify:track:one", "load"))
	wantNoNotice(t, h)
	pickSong(h, "spotify:track:one")
	h.Emit(loadError("spotify:track:one", "load"))
	wantErrNotice(t, h, "Spotify refused to play this song")
}

func TestSessionErrorDuringResumeShows(t *testing.T) {
	dir := t.TempDir()
	playAndQuit(t, dir)
	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(loadError("spotify:track:one", "session"))
	wantErrNotice(t, h, "Spotify session lost, reconnecting…")
}

func TestReloadLoadErrorIsQuietAndEndsTheReload(t *testing.T) {
	h, c := reloadHarness(t)
	h.daemon.SetStatus("/status", http.StatusNoContent)
	h.daemon.Reset()
	h.reconnect()
	h.daemon.Reset()
	h.Emit(loadError("spotify:track:one", "load"))
	wantNoNotice(t, h)
	if h.m.reload.cancel != nil {
		t.Fatal("reload still in flight")
	}
	// nothing is loaded: p does not start the timer
	h.Key("p")
	if h.m.playing {
		t.Fatal("p started the timer with nothing loaded")
	}
	h.frame(c, 5*time.Second)
	h.wantPosition(20000)
	// the pending seek does not apply to a later song
	h.daemon.Reset()
	h.Emit(metaAt("spotify:track:one", 0))
	if got := playerRequests(h.daemon.Requests()); len(got) != 0 {
		t.Fatalf("stale reload sent %v", got)
	}
	// the same song picked by hand shows its error
	pickSong(h, "spotify:track:one")
	h.Emit(loadError("spotify:track:one", "load"))
	wantErrNotice(t, h, "Spotify refused to play this song")
}
