package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

const resumeRequest = `/player/play {"uri":"spotify:playlist:pl1","skip_to_uri":"spotify:track:one","paused":true}`

func playBody(uri string) string {
	return `/player/play {"uri":"` + uri + `","skip_to_uri":"","paused":false}`
}

// launchHarness starts the app as `crazyspotify play` does, after a session
// that would otherwise be resumed.
func launchHarness(t *testing.T, req launch.Request, setup func(*harness)) *harness {
	t.Helper()
	dir := t.TempDir()
	playAndQuit(t, dir)
	return newHarnessWith(t, dir, 80, 24, func(h *harness) {
		h.daemon.SetPlaylists([]models.LibraryPlaylist{
			{URI: "spotify:playlist:gym", Name: "Gym"},
			{URI: "spotify:playlist:n1", Name: "Night Drive", Length: 12},
			{URI: "spotify:playlist:n2", Name: "Night Shift", Length: 1},
		})
		if setup != nil {
			setup(h)
		}
		h.m.playAtStart(req)
	})
}

func TestLaunchPlaysInsteadOfResuming(t *testing.T) {
	for name, tc := range map[string]struct {
		req launch.Request
		uri string
	}{
		"link":     {launch.Request{Kind: launch.Playlist, URI: "spotify:playlist:x"}, "spotify:playlist:x"},
		"song":     {launch.Request{Kind: launch.Song, Query: "track 01"}, "spotify:track:found01"},
		"artist":   {launch.Request{Kind: launch.Artist, Query: "artist 01"}, "spotify:artist:ar01"},
		"playlist": {launch.Request{Kind: launch.Playlist, Query: "gym"}, "spotify:playlist:gym"},
	} {
		t.Run(name, func(t *testing.T) {
			h := launchHarness(t, tc.req, nil)
			assertRequests(t, "startup requests", playerRequests(h.startup), []string{playBody(tc.uri)})
			h.Emit(trackMeta("spotify:track:one", "First Song", ""))
			h.Emit(playingEvent)
			// no seek to the old position, and no second play once the daemon is ready again
			h.Send(playerReadyMsg{gen: h.m.startup.Gen()})
			assertRequests(t, "later requests", playerRequests(h.daemon.Requests()), nil)
			if !h.m.playing || !strings.Contains(h.View(), "First Song") {
				t.Fatalf("not playing:\n%s", h.View())
			}
		})
	}
}

func TestLaunchPicker(t *testing.T) {
	req := launch.Request{Kind: launch.Playlist, Query: "night"}
	h := launchHarness(t, req, nil)
	assertRequests(t, "requests before the pick", playerRequests(h.startup), nil)
	assertGolden(t, "launch_picker_80x24", h.View())
	h.Key("down")
	h.Key("enter")
	h.Key("enter") // a second enter plays nothing more
	assertRequests(t, "requests after the pick", playerRequests(h.daemon.Requests()), []string{playBody("spotify:playlist:n2")})
	if got := h.m.history.ContextName("spotify:playlist:n2", ""); got != "Night Shift" {
		t.Errorf("context name = %q", got)
	}

	h = launchHarness(t, req, nil)
	h.Key("esc")
	assertRequests(t, "requests after esc", playerRequests(h.daemon.Requests()), []string{resumeRequest})
}

func TestLaunchFallsBackToResume(t *testing.T) {
	for name, tc := range map[string]struct {
		req   launch.Request
		setup func(*harness)
		want  string
	}{
		"nothing found": {launch.Request{Kind: launch.Song, Query: "zzz"}, func(h *harness) {
			h.web.Handle("GET /search", func(w http.ResponseWriter, _ *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"tracks": map[string]any{"items": []any{}}})
			})
		}, "No song found for zzz"},
		"search fails": {launch.Request{Kind: launch.Artist, Query: "x"}, func(h *harness) {
			h.web.Handle("GET /search", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
		}, "Couldn't search Spotify"},
		"playlists fail": {launch.Request{Kind: launch.Playlist, Query: "gym"}, func(h *harness) {
			h.daemon.SetStatus("/library/playlists", http.StatusBadRequest)
		}, "Couldn't look up the playlist"},
	} {
		t.Run(name, func(t *testing.T) {
			h := launchHarness(t, tc.req, tc.setup)
			assertRequests(t, "startup requests", playerRequests(h.startup), []string{resumeRequest})
			h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist)) // does not cover the message
			wantErrNotice(t, h, tc.want)
		})
	}
}

func TestLaunchPlayRefused(t *testing.T) {
	h := launchHarness(t, launch.Request{Kind: launch.Playlist, Query: "gym"}, func(h *harness) {
		h.daemon.SetStatus("/player/play", http.StatusNotFound)
	})
	wantErrNotice(t, h, "Couldn't play Gym")
	assertRequests(t, "startup requests", playerRequests(h.startup), []string{playBody("spotify:playlist:gym"), resumeRequest})
}

// A song started on a phone, or by a second `crazyspotify play`, ends the
// lookup and closes the picker, and the song stays on display.
func TestLaunchLosesToMusicStartedElsewhere(t *testing.T) {
	for _, state := range []launchState{launchFinding, launchChoosing} {
		h := launchHarness(t, launch.Request{Kind: launch.Playlist, Query: "night"}, nil)
		if state == launchFinding {
			h.m.closeOverlay()
			h.m.launching().state = state
		}
		h.Emit(trackMeta("spotify:track:phone", "Phone Song", ""))
		h.Emit(playingEvent)
		h.Send(launchFoundMsg{res: launch.Result{Play: &launch.Item{URI: "spotify:track:late"}}})
		h.Send(playerReadyMsg{gen: h.m.startup.Gen()})
		assertRequests(t, "requests", playerRequests(h.daemon.Requests()), nil)
		if v := h.View(); h.m.overlay != nil || !strings.Contains(v, "Phone Song") {
			t.Errorf("state %d: picker still open or song hidden:\n%s", state, v)
		}
	}
}

// The picker does not take the keyboard from something the user is typing in,
// and one that another overlay replaced counts as closed.
func TestLaunchPickerWaitsForTheKeyboard(t *testing.T) {
	h := launchHarness(t, launch.Request{Kind: launch.Playlist, Query: "night"}, nil)
	f := h.m.launching()
	res := launch.Result{Question: "Which?", Choices: []launch.Item{{URI: "spotify:playlist:a", Name: "A"}}}
	h.m.closeOverlay()
	f.state = launchFinding
	h.Key(",")
	h.Send(launchFoundMsg{res: res})
	h.Send(ticker.TickMsg{})
	if h.m.overlayOpen(launchOverlayID) {
		t.Fatal("picker replaced the settings menu")
	}
	h.Key("esc")
	h.Send(ticker.TickMsg{})
	if !h.m.overlayOpen(launchOverlayID) {
		t.Fatal("picker not opened once the menu closed")
	}
	h.Key("esc")

	f.state = launchChoosing
	h.Send(ticker.TickMsg{})
	if f.state != launchDone {
		t.Fatal("replaced picker still counts as open")
	}
}

// A song picked by hand while the lookup runs is not replaced by its answer.
func TestLaunchLookupLosesToTheUsersPick(t *testing.T) {
	h := newHarness(t, 80, 24)
	f := h.m.launching()
	f.req, f.state = launch.Request{Query: "x"}, launchFinding
	h.run(h.m.handlePlayTrackRequest(common.MediaRequest{Kind: common.PlayTrack, EntityURI: "spotify:track:mine"}))
	h.Send(launchFoundMsg{res: launch.Result{Play: &launch.Item{URI: "spotify:track:late"}}})
	assertRequests(t, "requests", playerRequests(h.daemon.Requests()), []string{playBody("spotify:track:mine")})
}
