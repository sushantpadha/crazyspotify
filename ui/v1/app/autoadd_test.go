package app

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/autoadd"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
	"github.com/sushantpadha/crazyspotify/core/textutil"
)

const onNotice = "Auto-add on: Road Trip. Earlier songs: R in Recent"

// autoHarness has "Road Trip" pinned (when pin is set) and auto-add off.
func autoHarness(t *testing.T, w, ht int, pin bool) (*harness, *fakeClock) {
	t.Helper()
	h := newHarness(t, w, ht)
	c := useFakeClock(t, h)
	h.daemon.SetPlaylists(testPlaylists())
	if pin {
		h.pin(plMine, "Road Trip")
	}
	h.daemon.Reset()
	return h, c
}

// pin pins a playlist the way t does once the daemon said it is editable.
func (h *harness) pin(uri, name string) {
	h.t.Helper()
	h.Send(pinCheckedMsg{uri: uri, name: name, canEdit: true})
}

// autoplay starts an autoplayed song of 200 s.
func (h *harness) autoplay(id, name string) {
	h.t.Helper()
	h.Emit(trackMeta("spotify:track:"+id, name, playedStation))
	h.Emit(playingEvent)
}

func wantSent(t *testing.T, h *harness, playlist string, want ...[]string) {
	t.Helper()
	if got := sent(t, h, playlist); !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sent %v, want %v", got, want)
	}
}

func wantNotice(t *testing.T, h *harness, s string) {
	t.Helper()
	if got := h.m.mediaCenter.Notice(); got != s {
		t.Fatalf("notice %q, want %q", got, s)
	}
}

func wantAutoAdd(t *testing.T, h *harness, on bool) {
	t.Helper()
	if h.m.autoAdd.On() != on {
		t.Fatalf("auto-add on = %v, want %v", !on, on)
	}
}

func TestAutoAddAtHalf(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	wantNotice(t, h, onNotice)
	h.autoplay("a", "Alpha")
	h.listen(c, 99*time.Second)
	wantSent(t, h, plMine)
	if n := len(requests(h, containsPath)); n != 0 {
		t.Fatalf("checked before half: %d", n)
	}
	h.daemon.Reset()
	h.listen(c, time.Second)
	wantSent(t, h, plMine, tracks("a"))
	wantNotice(t, h, "Added Alpha to Road Trip")
	reqs := h.daemon.Requests()
	if len(reqs) != 3 || reqs[0].Path != containsPath || reqs[1].Path != addPath {
		t.Fatalf("want check, add, reload of the pin: %+v", reqs)
	}
	h.listen(c, 90*time.Second)
	wantSent(t, h, plMine, tracks("a")) // once
}

func TestAutoAddSkippedPausedAndPlaylistSongs(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.autoplay("skipped", "Skipped")
	h.listen(c, 60*time.Second)
	h.Emit(trackMeta("spotify:track:pl", "From playlist", playedAlbum))
	h.listen(c, 150*time.Second)
	wantSent(t, h, plMine)

	h.autoplay("p", "Paused")
	h.listen(c, 60*time.Second)
	h.Emit(pausedEvent)
	h.listen(c, 100*time.Second)
	h.Emit(playingEvent)
	h.listen(c, 39*time.Second)
	wantSent(t, h, plMine)
	h.listen(c, time.Second)
	wantSent(t, h, plMine, tracks("p"))
}

func TestAutoAddAlreadyThere(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.daemon.SetPlaylistTracks(plMine, tracks("a")...)
	h.Key("A")
	h.autoplay("a", "Alpha")
	endNotice(h)
	h.daemon.Reset()
	h.listen(c, 100*time.Second)
	wantSent(t, h, plMine)
	if reqs := h.daemon.Requests(); len(reqs) != 1 || reqs[0].Path != containsPath {
		t.Fatalf("requests = %+v", reqs)
	}
	wantNotice(t, h, "")
}

func TestAutoAddCurrentSongCountsEarlierOnesDoNot(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.autoplay("a", "Alpha")
	h.listen(c, 150*time.Second)
	h.autoplay("b", "Bravo")
	h.listen(c, 10*time.Second)
	h.Key("A")
	wantSent(t, h, plMine)
	h.listen(c, 90*time.Second) // ten of the hundred were heard before A
	wantSent(t, h, plMine, tracks("b"))

	h.Key("A")
	wantNotice(t, h, "Auto-add off")
	h.autoplay("d", "Delta")
	h.listen(c, 120*time.Second)
	h.daemon.Reset()
	h.Key("A") // already past half: at once
	wantSent(t, h, plMine, tracks("d"))
}

// After a stall one event can both cross half and replace the song.
func TestAutoAddSongReplacedByTheSameEvent(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.autoplay("a", "Alpha")
	c.t = c.t.Add(150 * time.Second)
	h.Emit(trackMeta("spotify:track:b", "Bravo", playedStation))
	wantSent(t, h, plMine, tracks("a"))
}

func TestAutoAddWorksWithHistoryOff(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.m.history.SetEnabled(false)
	h.Key("A")
	h.autoplay("a", "Alpha")
	h.listen(c, 100*time.Second)
	wantSent(t, h, plMine, tracks("a"))
}

func TestAutoAddWithoutPinOpensThePicker(t *testing.T) {
	h, c := autoHarness(t, 120, 40, false)
	h.autoplay("a", "Alpha")
	h.listen(c, 120*time.Second)
	h.Key("A")
	wantView(t, h, "Auto-add to playlist")
	h.Key("esc")
	wantAutoAdd(t, h, false)
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatalf("esc pinned %q", uri)
	}

	h.Key("A")
	h.Key("enter") // the cursor starts on the first playlist
	wantAutoAdd(t, h, true)
	if uri, _ := h.m.mediaCenter.Pinned(); uri != plMine {
		t.Fatalf("pinned %q", uri)
	}
	wantSent(t, h, plMine, tracks("a"))
}

func TestAutoAddToANewPlaylist(t *testing.T) {
	h, c := autoHarness(t, 120, 40, false)
	h.autoplay("a", "Alpha")
	h.listen(c, 120*time.Second)
	h.keys("A", "up", "enter", "m", "i", "x", "enter") // "+ New playlist"
	wantAutoAdd(t, h, true)
	uri, name := h.m.mediaCenter.Pinned()
	if uri == "" || name != "mix" {
		t.Fatalf("pinned %q %q", uri, name)
	}
	wantSent(t, h, uri, tracks("a"))
}

func TestAutoAddPinChanges(t *testing.T) {
	const off = "Auto-add off: pinned playlist changed"
	for name, change := range map[string]func(*harness){
		"pin another": func(h *harness) { h.pin(plCollab, "Party Mix") },
		"delete":      func(h *harness) { h.Send(editDeletedMsg{uri: plMine, name: "Road Trip", owned: true}) },
		"unfollow":    func(h *harness) { h.Send(editDeletedMsg{uri: plMine, name: "Road Trip"}) },
		"create":      func(h *harness) { h.keys("P", "P", "c", "m", "i", "x", "enter") },
	} {
		t.Run(name, func(t *testing.T) {
			h, c := autoHarness(t, 120, 40, true)
			h.Key("A")
			change(h)
			wantAutoAdd(t, h, false)
			wantNotice(t, h, off)
			h.autoplay("a", "Alpha")
			h.daemon.Reset()
			h.listen(c, 120*time.Second)
			if n := len(requests(h, addPath)); n != 0 {
				t.Fatalf("added while off: %d", n)
			}
		})
	}
}

func TestAutoAddSamePinAndRenameKeepItOn(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.pin(plMine, "Road Trip")
	wantAutoAdd(t, h, true)
	h.Send(editRenamedMsg{uri: plMine, name: "Trips"})
	wantAutoAdd(t, h, true)
	h.autoplay("a", "Alpha")
	h.listen(c, 100*time.Second)
	wantNotice(t, h, "Added Alpha to Trips")
}

func TestAutoAddFailureRetriesWithTheNextSong(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.daemon.SetStatus(addPath, http.StatusInternalServerError)
	h.autoplay("a", "Alpha")
	h.listen(c, 100*time.Second)
	h.daemon.Reset()
	h.listen(c, 50*time.Second)
	if reqs := h.daemon.Requests(); len(reqs) != 0 {
		t.Fatalf("retried on its own: %+v", reqs)
	}
	h.autoplay("b", "Bravo")
	h.listen(c, 100*time.Second)
	wantSent(t, h, plMine, tracks("a", "b"))
	var order []string
	for _, r := range h.daemon.Requests() {
		if r.Path == containsPath || r.Path == addPath {
			order = append(order, r.Path)
		}
	}
	if !slices.Equal(order, []string{containsPath, addPath}) {
		t.Fatalf("no check first: %v", order)
	}
	wantNotice(t, h, "Added 2 songs to Road Trip")
}

func TestAutoAddThreeFailures(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.daemon.SetStatus(containsPath, http.StatusInternalServerError)
	for i, id := range []string{"a", "b", "c"} {
		h.autoplay(id, "Song "+id)
		endNotice(h)
		h.listen(c, 100*time.Second)
		if i < 2 {
			wantNotice(t, h, "")
		}
	}
	wantNotice(t, h, "Auto-add to Road Trip is failing, will keep trying")
	wantAutoAdd(t, h, true)
}

func TestAutoAddForbiddenOrGoneTurnsOff(t *testing.T) {
	for _, tc := range []struct {
		path string
		code int
	}{{addPath, http.StatusForbidden}, {containsPath, http.StatusNotFound}} {
		h, c := autoHarness(t, 120, 40, true)
		h.Key("A")
		h.daemon.SetStatus(tc.path, tc.code)
		h.autoplay("a", "Alpha")
		h.listen(c, 100*time.Second)
		wantAutoAdd(t, h, false)
		wantNotice(t, h, "Can't add to Road Trip, auto-add off")
	}
}

// A result of an earlier session still refreshes the pinned column.
func TestAutoAddLateResultReloadsThePin(t *testing.T) {
	h, _ := autoHarness(t, 120, 40, true)
	h.Send(autoAddedMsg{job: autoadd.Job{URI: plMine}, res: playedrun.Result{ToAdd: 1, Added: 1, Sent: tracks("a")}})
	if n := len(h.daemon.Requests()); n != 1 {
		t.Fatalf("requests = %d, want the reload", n)
	}
	wantAutoAdd(t, h, false)
}

func TestAutoAddOffAfterRestart(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 120, 40)
	h.pin(plMine, "Road Trip")
	h.Key("A")
	wantAutoAdd(t, h, true)
	h2 := newHarnessIn(t, dir, 120, 40)
	if uri, _ := h2.m.mediaCenter.Pinned(); uri != plMine {
		t.Fatalf("pin not restored: %q", uri)
	}
	wantAutoAdd(t, h2, false)
	if v := h2.View(); strings.Contains(v, "auto-add") {
		t.Fatalf("indicator after restart:\n%s", v)
	}
}

func TestAutoAddKeyTypesIntoInputs(t *testing.T) {
	for name, open := range map[string][]string{
		"search":        {"P", "/"},
		"filter":        {"P", "f"},
		"overlayFilter": {"+"},
		"namePrompt":    {"P", "c"},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := autoHarness(t, 120, 40, true)
			h.autoplay("a", "Alpha")
			h.keys(open...)
			h.Key("A")
			wantAutoAdd(t, h, false)
		})
	}
}

const longName = "Morning commute and everything after it, volume two"

func TestAutoAddIndicator(t *testing.T) {
	for _, tc := range []struct {
		golden string
		keys   []string
	}{
		{"autoadd_closed_80x24", nil},
		{"autoadd_side_80x24", []string{"P"}},
		{"autoadd_full_80x24", []string{"P", "P"}},
	} {
		h, c := autoHarness(t, 80, 24, false)
		h.pin(plMine, longName)
		h.autoplay("a", "Alpha")
		h.keys(tc.keys...)
		before := h.View()
		h.Key("A")
		h.listen(c, noticeDuration)
		v := h.View()
		if !strings.Contains(v, "● auto-add: Morning") || !strings.Contains(v, "…") {
			t.Fatalf("%s: no shortened indicator:\n%s", tc.golden, v)
		}
		assertSameShape(t, before, v)
		assertGolden(t, tc.golden, v)
		h.Key("A")
		if v := h.View(); strings.Contains(v, "● auto-add") {
			t.Fatalf("indicator stays after off:\n%s", v)
		}
	}
}

// assertSameShape checks that the indicator did not add a row or widen one.
func assertSameShape(t *testing.T, before, after string) {
	t.Helper()
	if a, b := strings.Count(after, "\n"), strings.Count(before, "\n"); a != b {
		t.Fatalf("%d rows, want %d:\n%s", a, b, after)
	}
	for _, line := range strings.Split(after, "\n") {
		if textutil.Width(line) > 80 {
			t.Fatalf("line over 80 columns: %q", line)
		}
	}
}

func TestAutoAddIndicatorWideName(t *testing.T) {
	h, _ := autoHarness(t, 80, 24, false)
	h.pin(plMine, strings.Repeat("日本🎵", 20))
	before := h.View()
	h.Key("A")
	endNotice(h)
	v := h.View()
	if !strings.Contains(v, "● auto-add: 日本") {
		t.Fatalf("no indicator:\n%s", v)
	}
	assertSameShape(t, before, v)
}

func TestAutoAddIndicatorLeftOut(t *testing.T) {
	for _, k := range []string{"?", "z"} {
		h, _ := autoHarness(t, 80, 24, true)
		h.Key("A")
		h.Key(k)
		if v := h.View(); strings.Contains(v, "● auto-add") {
			t.Fatalf("indicator with %q:\n%s", k, v)
		}
	}
}

func TestAutoAddIndicatorColour(t *testing.T) {
	h, _ := autoHarness(t, 80, 24, true)
	h.Key("A")
	// the ok slot of the default theme is bright green
	if v := h.m.View().Content; !strings.Contains(v, "\x1b[92m●") {
		t.Fatalf("dot not in the ok colour: %q", v)
	}
}

func TestAutoAddInBothFullHelps(t *testing.T) {
	for _, keys := range [][]string{{"?"}, {"P", "?"}} {
		h, _ := autoHarness(t, 120, 40, false)
		h.keys(keys...)
		if v := h.View(); !regexp.MustCompile(`A +auto-add`).MatchString(v) {
			t.Fatalf("%v: A not in the help:\n%s", keys, v)
		}
	}
}
