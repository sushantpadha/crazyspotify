package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/cache"
	"github.com/sushantpadha/crazyspotify/core/playlistedit"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/workspace"
)

const (
	trR1 = "spotify:track:r1"
	trR2 = "spotify:track:r2"
	pl02 = "spotify:playlist:pl02"
)

// editHarness has pl01 editable and pl02 read-only (see wsDaemon), both holding
// r1 r2 r1 (a duplicate), and the Playlists panel open on the side.
func editHarness(t *testing.T) *harness {
	t.Helper()
	// the daemon is set up before startup, so that the app's listing is fresh
	h := newHarnessWith(t, t.TempDir(), 120, 40, func(h *harness) {
		wsDaemon(h)
		h.daemon.SetResolvedTracks([]models.ResolvedTrack{
			{URI: trR1, Name: "Song One"}, {URI: trR2, Name: "Song Two"}, {URI: trR1, Name: "Song One"},
		})
		h.daemon.SetPlaylistTracks(pl01, trR1, trR2, trR1)
		h.daemon.SetPlaylistTracks(pl02, trR1, trR2, trR1)
	})
	h.Emit(testSongEvent())
	h.Key("P")
	h.daemon.Reset()
	return h
}

// openSongs enters the selected playlist and resets the request log.
func openSongs(h *harness) {
	h.Key("enter")
	h.daemon.Reset()
}

func typeText(h *harness, s string) {
	for _, r := range s {
		h.Key(string(r))
	}
}

// writes are the daemon requests other than GETs, as "path body-field".
func writes(h *harness) []fakedaemon.Request {
	var out []fakedaemon.Request
	for _, r := range h.daemon.Requests() {
		if r.Method != "GET" {
			out = append(out, r)
		}
	}
	return out
}

func gets(h *harness, path string) (n int) {
	for _, r := range h.daemon.Requests() {
		if r.Method == "GET" && r.Path == path {
			n++
		}
	}
	return n
}

func TestCreateAsksForNameThenCreates(t *testing.T) {
	h := editHarness(t)
	h.Key("c")
	if !h.m.textInputFocused() {
		t.Fatal("name prompt should own the keyboard")
	}
	typeText(h, "Night Mix")
	assertGolden(t, "edit_name_prompt", h.View())
	h.Key("enter")
	w := writes(h)
	if len(w) != 1 || w[0].Path != "/library/playlists/create" || w[0].Body["name"] != "Night Mix" {
		t.Fatalf("writes = %+v", w)
	}
	if h.m.overlay != nil {
		t.Fatal("prompt still open")
	}
	if gets(h, "/library/playlists") != 1 { // the listing is refetched
		t.Fatalf("requests = %+v", h.daemon.Requests())
	}
	if pl := h.daemon.Playlists(); pl[0].Name != "Night Mix" {
		t.Fatalf("new playlist is not first: %+v", pl)
	}
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatal("side panel must not pin")
	}
}

func TestCreateInFullScreenPins(t *testing.T) {
	h := editHarness(t)
	h.Key("P")
	h.Key("c")
	typeText(h, "Fresh")
	h.Key("enter")
	if uri, name := h.m.mediaCenter.Pinned(); uri != "spotify:playlist:new1" || name != "Fresh" {
		t.Fatalf("pinned = %q %q", uri, name)
	}
}

func TestCreateEmptyNameRefusedAndEscCancels(t *testing.T) {
	h := editHarness(t)
	h.Key("c")
	typeText(h, "  ")
	h.Key("enter")
	if h.m.overlay == nil || !strings.Contains(h.View(), "Name can't be empty") {
		t.Fatalf("empty name should keep the prompt and say why:\n%s", h.View())
	}
	h.Key("esc")
	if h.m.overlay != nil || len(writes(h)) != 0 {
		t.Fatalf("esc should cancel: %+v", h.daemon.Requests())
	}
}

func TestRenamePrefilledAndSent(t *testing.T) {
	h := editHarness(t)
	h.Key("e")
	assertGolden(t, "edit_rename_prompt", h.View())
	h.Key("ctrl+u")
	typeText(h, "Better")
	h.Key("enter")
	w := writes(h)
	if len(w) != 1 || w[0].Path != "/library/playlists/rename" || w[0].Body["playlist_uri"] != pl01 || w[0].Body["name"] != "Better" {
		t.Fatalf("writes = %+v", w)
	}
}

func TestRenameFollowsPinnedTarget(t *testing.T) {
	h := editHarness(t)
	h.Key("t")
	h.Key("e")
	h.Key("ctrl+u")
	typeText(h, "Renamed")
	h.Key("enter")
	if _, name := h.m.mediaCenter.Pinned(); name != "Renamed" {
		t.Fatalf("pinned name = %q", name)
	}
}

func TestNotEditableAnswersWithoutRequest(t *testing.T) {
	for _, k := range []string{"e", "D"} {
		t.Run(k, func(t *testing.T) {
			h := editHarness(t)
			h.Key("down") // Playlist 02, read-only
			h.daemon.Reset()
			h.Key(k)
			if k == "e" {
				if !strings.Contains(h.View(), "Can't edit Playlist 02") {
					t.Fatalf("no message:\n%s", h.View())
				}
				if len(h.daemon.Requests()) != 0 {
					t.Fatalf("requests = %+v", h.daemon.Requests())
				}
				return
			}
			// D is allowed on someone else's playlist: it unfollows
			assertGolden(t, "edit_unfollow_confirm", h.View())
		})
	}
	for _, k := range []string{"x", "J", "K"} {
		t.Run("songs_"+k, func(t *testing.T) {
			h := editHarness(t)
			h.Key("down")
			openSongs(h)
			h.Key(k)
			if !strings.Contains(h.View(), "Can't edit Playlist 02") || len(h.daemon.Requests()) != 0 {
				t.Fatalf("requests = %+v\n%s", h.daemon.Requests(), h.View())
			}
		})
	}
}

func TestRemoveSongSendsRowPosition(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.Key("down")
	h.Key("down") // the second "Song One"
	h.Key("x")
	w := writes(h)
	if len(w) != 1 || w[0].Path != "/library/playlists/remove_track" ||
		w[0].Body["playlist_uri"] != pl01 || w[0].Body["uri"] != trR1 || w[0].Body["position"] != float64(2) {
		t.Fatalf("writes = %+v", w)
	}
	if gets(h, "/resolver/tracks") != 1 {
		t.Fatalf("songs not refetched: %+v", h.daemon.Requests())
	}
	if got := h.daemon.PlaylistTracks(pl01); !slices.Equal(got, []string{trR1, trR2}) {
		t.Fatalf("playlist = %v", got)
	}
}

func TestMoveSongMovesLocallyAndKeepsSelection(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.Key("J")
	w := writes(h)
	if len(w) != 1 || w[0].Path != "/library/playlists/move_track" || w[0].Body["uri"] != trR1 ||
		w[0].Body["from"] != float64(0) || w[0].Body["to"] != float64(1) {
		t.Fatalf("writes = %+v", w)
	}
	if got := h.daemon.PlaylistTracks(pl01); !slices.Equal(got, []string{trR2, trR1, trR1}) {
		t.Fatalf("playlist = %v", got)
	}
	// the cursor followed the song: K moves the same song back
	h.daemon.Reset()
	h.Key("K")
	w = writes(h)
	if len(w) != 1 || w[0].Body["from"] != float64(1) || w[0].Body["to"] != float64(0) {
		t.Fatalf("writes = %+v", w)
	}
	// the top of the list: nothing to move
	h.daemon.Reset()
	h.Key("K")
	if len(writes(h)) != 0 {
		t.Fatalf("writes = %+v", writes(h))
	}
}

func TestMoveShowsNewOrderBeforeAnswer(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.daemon.SetStatus("/library/playlists/move_track", 500) // fails, and no refetch can fix the order
	h.Key("J")
	if !strings.Contains(h.View(), "Move song") {
		t.Fatalf("failure not shown:\n%s", h.View())
	}
	if gets(h, "/resolver/tracks") != 1 {
		t.Fatalf("a failed move should refetch: %+v", h.daemon.Requests())
	}
}

func TestConflictRefetchesAndSays(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.daemon.SetStatus("/library/playlists/remove_track", 409)
	h.Key("x")
	if !strings.Contains(h.View(), "Playlist changed, refreshed") {
		t.Fatalf("no message:\n%s", h.View())
	}
	if gets(h, "/resolver/tracks") != 1 {
		t.Fatalf("no refetch: %+v", h.daemon.Requests())
	}
}

func TestWriteIsNotRetriedOn5xx(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.daemon.SetStatus("/library/playlists/remove_track", 503)
	h.Key("x")
	if n := posts(h, "/library/playlists/remove_track"); n != 1 {
		t.Fatalf("remove_track sent %d times", n)
	}
}

func TestDeleteAsksFirst(t *testing.T) {
	h := editHarness(t)
	h.Key("D")
	assertGolden(t, "edit_delete_confirm", h.View())
	h.Key("n")
	if len(h.daemon.Requests()) != 0 || h.m.overlay != nil {
		t.Fatalf("n should send nothing: %+v", h.daemon.Requests())
	}
	h.Key("D")
	h.Key("y")
	w := writes(h)
	if len(w) != 1 || w[0].Path != "/library/playlists/remove" || w[0].Body["playlist_uri"] != pl01 {
		t.Fatalf("writes = %+v", w)
	}
	if !strings.Contains(h.View(), "Deleted Playlist 01") {
		t.Fatalf("no notice:\n%s", h.View())
	}
}

func TestDeleteUnpinsTheTarget(t *testing.T) {
	h := editHarness(t)
	h.Key("t")
	if uri, _ := h.m.mediaCenter.Pinned(); uri != pl01 {
		t.Fatal("not pinned")
	}
	h.Key("D")
	h.Key("y")
	if uri, _ := h.m.mediaCenter.Pinned(); uri != "" {
		t.Fatalf("still pinned: %q", uri)
	}
}

func TestEditKeysIgnoredWhileTyping(t *testing.T) {
	h := editHarness(t)
	h.Key("/")
	for _, k := range []string{"c", "e", "x", "D", "J", "K"} {
		h.Key(k)
	}
	if h.m.overlay != nil || len(h.daemon.Requests()) != 0 {
		t.Fatalf("typing triggered an edit: %+v", h.daemon.Requests())
	}
}

func TestEditKeysDoNothingOnLikedSongsAndAlbums(t *testing.T) {
	h := editHarness(t)
	h.Key("tab") // Liked Songs
	h.daemon.Reset()
	for _, k := range []string{"e", "x", "J", "K", "D"} {
		h.Key(k)
	}
	if h.m.overlay != nil || len(h.daemon.Requests()) != 0 || h.m.noticeUntil.After(h.m.clock()) {
		t.Fatalf("keys should be silent on Liked Songs: %+v", h.daemon.Requests())
	}
	h.Key("tab") // Albums
	h.Key("D")
	if h.m.overlay != nil || len(h.daemon.Requests()) != 0 {
		t.Fatalf("D on an album: %+v", h.daemon.Requests())
	}
}

func TestFullHelpListsEditKeys(t *testing.T) {
	h := editHarness(t)
	h.Key("?")
	v := h.View()
	for _, want := range []string{"new playlist", "rename playlist", "remove song", "move song down", "move song up", "delete playlist"} {
		if !strings.Contains(v, want) {
			t.Fatalf("help lacks %q:\n%s", want, v)
		}
	}
}

func TestNamePromptTakesGlobalKeysAsText(t *testing.T) {
	h := editHarness(t)
	h.Key("c")
	for _, k := range []string{"a", "L", "+", "Q", "t", "P", ",", "space", "q", "?"} {
		h.Key(k)
	}
	if h.m.overlay == nil || !h.m.overlayOpen(editNameOverlayID) || len(h.daemon.Requests()) != 0 {
		t.Fatalf("a global key got through: %+v", h.daemon.Requests())
	}
	h.Key("enter")
	w := writes(h)
	if len(w) != 1 || w[0].Body["name"] != "aL+QtP, q?" {
		t.Fatalf("writes = %+v", w)
	}
}

func TestDeletePinnedPersistsUnpin(t *testing.T) {
	dir := t.TempDir()
	h := newHarnessWith(t, dir, 120, 40, wsDaemon)
	h.Key("P")
	h.Key("t")
	h.Key("D")
	h.Key("y")
	if s := workspace.Load(); s.PinURI != "" {
		t.Fatalf("pin still saved: %+v", s)
	}
}

func TestRenameDropsPlaylistCache(t *testing.T) {
	useCache(t)
	h := newHarnessWith(t, t.TempDir(), 120, 40, wsDaemon)
	h.Key("P")
	if len(cacheFiles(t, cache.Playlists)) == 0 {
		t.Skip("playlist page not cached in this harness")
	}
	h.Key("e")
	h.Key("ctrl+u")
	typeText(h, "Renamed")
	h.Key("enter")
	if n := webPaths(h, "/me/playlists"); n < 2 {
		t.Fatalf("playlist list not refetched live: %d", n)
	}
}

func TestRemoveWaitsForMovesInFlight(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.m.features[5].(*editFeature).moves.Add(playlistedit.Move{Playlist: pl01, URI: trR1, From: 0, To: 1}) // in flight
	h.Key("x")
	if len(writes(h)) != 0 || !strings.Contains(h.View(), "Still saving moves") {
		t.Fatalf("x sent while a move was in flight: %+v", h.daemon.Requests())
	}
}

// songRows lists the song names in the view, top to bottom.
func songRows(view string) []string {
	var out []string
	for _, l := range strings.Split(view, "\n") {
		for _, n := range []string{"Song One", "Song Two"} {
			if strings.Contains(l, n) {
				out = append(out, n)
				break
			}
		}
	}
	return out
}

func TestFailedMoveRestoresDaemonOrder(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	before := songRows(h.View())
	h.daemon.SetStatus("/library/playlists/move_track", 500)
	h.Key("J")
	if got := songRows(h.View()); !slices.Equal(got, before) {
		t.Fatalf("list after failed move = %v, daemon order = %v", got, before)
	}
}

func TestFailedMoveDropsQueuedMoves(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	before := songRows(h.View())
	f := h.m.features[5].(*editFeature)
	f.moves.Add(playlistedit.Move{Playlist: pl01, URI: trR1, From: 0, To: 1}) // in flight
	h.Key("J")                                                                // queued behind it
	if len(writes(h)) != 0 {
		t.Fatalf("queued move sent early: %+v", writes(h))
	}
	h.Send(editMovedMsg{playlist: pl01, err: errors.New("boom")})
	if n := posts(h, "/library/playlists/move_track"); n != 0 {
		t.Fatalf("queued move sent after a failure: %d", n)
	}
	if f.moves.Busy() {
		t.Fatal("queue still busy")
	}
	if got := songRows(h.View()); !slices.Equal(got, before) {
		t.Fatalf("list = %v, daemon order = %v", got, before)
	}
}

// longHarness has pl01 with 13 songs "Track 01".."Track 13" (two pages), open on page one.
func longHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarnessWith(t, t.TempDir(), 120, 60, func(h *harness) {
		wsDaemon(h)
		var tracks []models.ResolvedTrack
		var uris []string
		for i := 1; i <= 13; i++ {
			uri := fmt.Sprintf("spotify:track:l%02d", i)
			tracks = append(tracks, models.ResolvedTrack{URI: uri, Name: fmt.Sprintf("Track %02d", i)})
			uris = append(uris, uri)
		}
		h.daemon.SetResolvedTracks(tracks)
		h.daemon.SetPlaylistTracks(pl01, uris...)
	})
	h.Emit(testSongEvent())
	h.Key("P")
	openSongs(h)
	return h
}

// filterRows walks down from the cursor and returns each row as "name@pos".
func filterRows(h *harness) []string {
	var out []string
	for {
		e, _, ok := h.m.mediaCenter.Selection()
		if !ok {
			return out
		}
		row := fmt.Sprintf("%s@%d", strings.TrimPrefix(e.Name, "Track "), e.Pos)
		if slices.Contains(out, row) {
			return out
		}
		out = append(out, row)
		h.Key("down")
	}
}

func rows(nums ...int) []string {
	out := make([]string, len(nums))
	for pos, n := range nums {
		out[pos] = fmt.Sprintf("%02d@%d", n, pos)
	}
	return out
}

func checkRows(t *testing.T, h *harness, want []string) {
	t.Helper()
	if got := filterRows(h); !slices.Equal(got, want) {
		t.Fatalf("rows = %v, want %v", got, want)
	}
}

func selected(h *harness) string {
	e, _, _ := h.m.mediaCenter.Selection()
	return fmt.Sprintf("%s@%d", strings.TrimPrefix(e.Name, "Track "), e.Pos)
}

func TestFilterAfterRemove(t *testing.T) {
	h := longHarness(t)
	h.Key("f")
	h.Key("esc")
	h.Key("down")
	h.Key("x")
	h.Key("f")
	typeText(h, "Track") // matches every song, in order
	checkRows(t, h, rows(1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13))
}

func TestFilterAfterMove(t *testing.T) {
	h := longHarness(t)
	h.Key("f")
	h.Key("esc")
	h.Key("J")
	h.Key("f")
	typeText(h, "Track") // matches every song, in order
	checkRows(t, h, rows(2, 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13))
}

// Clearing a filter right after a move, before the refetch, keeps the moved order.
func TestClearFilterAfterMoveKeepsOrder(t *testing.T) {
	h := longHarness(t)
	h.m.mediaCenter.MoveSelected(1) // no request, so no refetch to repair the list
	h.Key("f")
	h.Key("esc")
	v := h.View()
	if i, j := strings.Index(v, "Track 02"), strings.Index(v, "Track 01"); i < 0 || j < i {
		t.Fatalf("moved order lost:\n%s", v)
	}
}

func TestRemoveInsideFilter(t *testing.T) {
	h := longHarness(t)
	h.Key("f")
	typeText(h, "Track 1")  // 10-13 rank first
	h.Key("enter")          // keep the filter, leave the input
	h.Emit(testSongEvent()) // enter also plays the row and closes the panel
	h.Key("P")
	h.Key("down") // Track 11
	h.Key("x")
	if got := selected(h); got != "12@10" {
		t.Fatalf("selected = %s, want the next row", got)
	}
	if !strings.Contains(h.View(), "Filter: Track 1") {
		t.Fatalf("filter text lost:\n%s", h.View())
	}
	// of the songs left, only 10, 12, 13 and 01 match; positions are the new ones
	checkRows(t, h, []string{"12@10", "13@11", "01@0", "10@9"})
}

func TestRemoveInsideFilterOnePage(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	h.Key("f")
	typeText(h, "Song One") // the two copies, at 0 and 2
	h.Key("enter")
	h.Emit(testSongEvent())
	h.Key("P")
	h.Key("x") // the first copy
	if e, _, _ := h.m.mediaCenter.Selection(); e.ID != trR1 || e.Pos != 1 {
		t.Fatalf("selected = %+v, want the copy that moved up", e)
	}
}
