package app

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
)

const (
	addPath      = "/library/playlists/add_tracks"
	containsPath = "/library/playlists/contains"
)

func tracks(ids ...string) []string {
	for i, id := range ids {
		ids[i] = "spotify:track:" + id
	}
	return ids
}

// addHarness has a run over all of Played. Oldest first it holds a, b, c, a:
// "a" was played twice.
func addHarness(t *testing.T) (*harness, *fakeClock) {
	t.Helper()
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	for _, id := range []string{"a", "b", "c", "a"} {
		h.playSong(c, id, "Song "+id, playedAlbum)
	}
	h.daemon.SetPlaylists(testPlaylists())
	h.openRecent()
	h.keys("R", "R", "m", "G")
	h.daemon.Reset()
	return h, c
}

// manyHarness has a run over n different songs, s000 the oldest.
func manyHarness(t *testing.T, n int) (*harness, []string) {
	t.Helper()
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	var uris []string
	for i := range n {
		id := fmt.Sprintf("s%03d", i)
		h.playSong(c, id, id, playedAlbum)
		uris = append(uris, "spotify:track:"+id)
	}
	h.daemon.SetPlaylists(testPlaylists())
	h.openRecent()
	h.keys("R", "R", "m", "G")
	h.daemon.Reset()
	return h, uris
}

// sent is the URIs of each add_tracks call to playlist.
func sent(t *testing.T, h *harness, playlist string) (out [][]string) {
	t.Helper()
	for _, r := range h.daemon.Requests() {
		if r.Path != addPath {
			continue
		}
		if r.Body["playlist_uri"] != playlist {
			t.Fatalf("add to %v, want %s", r.Body["playlist_uri"], playlist)
		}
		var uris []string
		for _, u := range r.Body["uris"].([]any) {
			uris = append(uris, u.(string))
		}
		out = append(out, uris)
	}
	return out
}

func requests(h *harness, path string) (out []fakedaemon.Request) {
	for _, r := range h.daemon.Requests() {
		if r.Path == path {
			out = append(out, r)
		}
	}
	return out
}

func wantView(t *testing.T, h *harness, s string) {
	t.Helper()
	if v := h.View(); !strings.Contains(v, s) {
		t.Fatalf("no %q:\n%s", s, v)
	}
}

func TestRunAddThroughThePicker(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetPlaylistTracks(plCollab, tracks("b")...)
	h.Key("+")
	wantView(t, h, "Add 3 songs to playlist")
	if n := len(requests(h, containsPath)); n != 0 {
		t.Fatalf("the picker looked up %d playlists", n)
	}
	h.keys("down", "enter") // Party Mix, which holds one of them: no question
	if got, want := sent(t, h, plCollab), [][]string{tracks("a", "c")}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sent %v, want %v", got, want)
	}
	if got := requests(h, containsPath); len(got) != 1 || got[0].Query.Get("uris") != strings.Join(tracks("a", "b", "c"), ",") {
		t.Fatalf("check = %v", got)
	}
	wantView(t, h, "Added 2 to Party Mix, 1 already there")
	if h.m.overlay != nil {
		t.Fatal("overlay still open")
	}
	wantNoRunNow(t, h)
}

// wantNoRunNow is wantNoRun while a notice (which may say "selected") is up.
func wantNoRunNow(t *testing.T, h *harness) {
	t.Helper()
	endNotice(h)
	wantNoRun(t, h)
}

func TestRunAddInBatchesAndRepeatAfterAFailure(t *testing.T) {
	h, uris := manyHarness(t, 120)
	h.daemon.SetStatusAfter(addPath, 1, http.StatusInternalServerError)
	h.keys("+", "enter")
	if got, want := sent(t, h, plMine), [][]string{uris[:50], uris[50:100]}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sent %d calls, want two of 50: %v", len(got), got)
	}
	wantView(t, h, "Added 50 of 120 to Road Trip")
	if n := len(h.m.mediaCenter.Run()); n != 120 {
		t.Fatalf("run = %d rows, want 120", n)
	}

	h.daemon.Reset()
	h.keys("+", "enter")
	got := sent(t, h, plMine)
	if want := [][]string{uris[50:100], uris[100:]}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("repeat sent %v", got)
	}
	if n := len(requests(h, containsPath)); n != 3 {
		t.Fatalf("%d checks, want 3", n)
	}
	wantView(t, h, "Added 70 to Road Trip, 50 already there")
	wantNoRunNow(t, h)
}

func TestRunAddMakesThreeCallsFor120(t *testing.T) {
	h, uris := manyHarness(t, 120)
	h.keys("+", "enter")
	want := [][]string{uris[:50], uris[50:100], uris[100:]}
	if got := sent(t, h, plMine); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sent %v", got)
	}
	wantView(t, h, "Added 120 to Road Trip")
}

func TestRunAddNothingSent(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetStatus(addPath, http.StatusInternalServerError)
	h.keys("+", "enter")
	wantView(t, h, "Add to playlist: failed to add to playlist")
	wantRun(t, h, "Song", "Song", "Song", "Song")
}

func TestRunAddAllPresent(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetPlaylistTracks(plMine, tracks("a", "b", "c")...)
	h.keys("+", "enter")
	if n := len(requests(h, addPath)); n != 0 {
		t.Fatalf("%d adds", n)
	}
	wantView(t, h, "All 3 already in Road Trip")
	wantNoRunNow(t, h)
}

func TestRunAddCheckFails(t *testing.T) {
	for _, yes := range []string{"y", "n"} {
		h, _ := addHarness(t)
		h.daemon.SetPlaylistTracks(plMine, tracks("a")...)
		h.daemon.SetStatus(containsPath, http.StatusNotFound)
		h.keys("+", "enter")
		wantView(t, h, "Couldn't check Road Trip, add anyway?")
		if n := len(requests(h, addPath)); n != 0 {
			t.Fatalf("added before the answer")
		}
		h.keys(yes)
		if h.m.overlay != nil {
			t.Fatal("overlay still open")
		}
		if yes == "n" {
			if n := len(requests(h, addPath)); n != 0 {
				t.Fatalf("n added %d times", n)
			}
			wantRun(t, h, "Song", "Song", "Song", "Song")
			continue
		}
		if got, want := sent(t, h, plMine), [][]string{tracks("a", "b", "c")}; !slices.EqualFunc(got, want, slices.Equal) {
			t.Fatalf("sent %v, want %v", got, want)
		}
		wantView(t, h, "Added 3 to Road Trip")
		wantNoRunNow(t, h)
	}
}

func pinMine(h *harness) {
	h.m.mediaCenter.Pin(plMine, "Road Trip")
	h.run(loadPinnedCmd(h.m, plMine))
}

func pinReloads(h *harness) int { return len(requests(h, "/resolver/tracks")) }

func TestRunAddToThePin(t *testing.T) {
	for name, fail := range map[string]bool{"all": false, "partial": true} {
		h, uris := manyHarness(t, 60)
		pinMine(h)
		h.Key("P")
		h.daemon.Reset()
		if fail {
			h.daemon.SetStatusAfter(addPath, 1, http.StatusInternalServerError)
		}
		h.Key("+")
		if h.m.overlay != nil {
			t.Fatalf("%s: a picker opened", name)
		}
		if got := sent(t, h, plMine); len(got) != 2 || !slices.Equal(got[0], uris[:50]) {
			t.Fatalf("%s: sent %v", name, got)
		}
		if pinReloads(h) != 1 {
			t.Fatalf("%s: %d reloads of the pin", name, pinReloads(h))
		}
	}
}

// Outside full screen the pin is not the target, but it is reloaded when picked.
func TestPickerAddToThePinReloadsIt(t *testing.T) {
	h, _ := addHarness(t)
	pinMine(h)
	h.daemon.Reset()
	h.keys("+", "enter")
	if len(sent(t, h, plMine)) != 1 || pinReloads(h) != 1 {
		t.Fatalf("run: %v", h.daemon.Requests())
	}
	h.daemon.Reset()
	h.keys("+", "enter", "y") // a single song, already there now
	if len(sent(t, h, plMine)) != 1 || pinReloads(h) != 1 {
		t.Fatalf("single: %v", h.daemon.Requests())
	}
}

// With the pinned column focused, + is about its row, not the run.
func TestRunAddIgnoredInThePinnedColumn(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetPlaylistTracks(plMine, tracks("z")...)
	pinMine(h)
	h.keys("P", "tab", "+")
	wantView(t, h, "Add to playlist")
	if v := h.View(); strings.Contains(v, "3 songs") {
		t.Fatalf("picker for the run:\n%s", v)
	}
}

func TestRunAddEveryRowDropped(t *testing.T) {
	h, _ := addHarness(t)
	h.keys("esc", "g", "m", "x", "+")
	wantView(t, h, "No songs selected")
	if h.m.overlay != nil || len(h.daemon.Requests()) != 0 {
		t.Fatalf("requests: %v", h.daemon.Requests())
	}
}

// sendHeld presses + towards the pin and returns the add, not yet run.
func sendHeld(t *testing.T, h *harness) tea.Cmd {
	t.Helper()
	_, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: '+', Text: "+"}))
	if cmd == nil {
		t.Fatal("no add started")
	}
	return cmd
}

func TestRunAddInFlight(t *testing.T) {
	h, _ := addHarness(t)
	pinMine(h)
	h.Key("P")
	add := sendHeld(t, h)
	h.daemon.Reset()
	h.m.Update(tea.KeyPressMsg(tea.Key{Code: '+', Text: "+"}))
	wantView(t, h, "Still adding")
	h.keys("P", "P") // closed, which drops the run, then the side panel
	h.keys("esc", "g", "m", "+")
	wantView(t, h, "Still adding")
	if h.m.overlay != nil || len(requests(h, addPath)) != 0 {
		t.Fatalf("a second add started: %v", h.daemon.Requests())
	}
	h.run(add)
	wantView(t, h, "Added 3 to Road Trip")
	// another run than the one that was added stays
	if !h.m.mediaCenter.RunActive() || len(h.m.mediaCenter.Run()) != 1 {
		t.Fatalf("new run cleared: %v", h.m.mediaCenter.Run())
	}
	h.daemon.Reset()
	h.keys("+", "enter") // and the guard is off again
	wantNoRunNow(t, h)
}

func TestSingleAddStillAsksAboutADuplicate(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.SetPlaylistTracks(plMine, tracks("a")...)
	h.keys("+", "esc", "esc", "+", "enter") // a run's picker first, then a single song
	wantView(t, h, "Already in Road Trip, add again?")
	if n := len(requests(h, addPath)); n != 0 {
		t.Fatalf("%d adds", n)
	}
}

func TestRunAddDroppedConnectionSendsOnce(t *testing.T) {
	h, _ := addHarness(t)
	h.daemon.DropConnection(addPath)
	h.keys("+", "enter")
	if n := len(requests(h, addPath)); n != 1 {
		t.Fatalf("add_tracks sent %d times", n)
	}
	wantView(t, h, "Add to playlist:")
}
