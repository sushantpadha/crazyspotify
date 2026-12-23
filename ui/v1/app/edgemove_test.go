package app

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// longHarness's pl01 has 13 songs, so page one ends at position 9.

func track(n int) string { return fmt.Sprintf("spotify:track:l%02d", n) }

func order(nums ...int) []string {
	out := make([]string, len(nums))
	for i, n := range nums {
		out[i] = track(n)
	}
	return out
}

// log is the playlist reads and moves sent, as "page <offset>" and "move from>to".
func log(h *harness) []string {
	var out []string
	for _, r := range h.daemon.Requests() {
		switch r.Path {
		case "/resolver/tracks":
			out = append(out, "page "+r.Query.Get("offset"))
		case "/library/playlists/move_track":
			out = append(out, fmt.Sprintf("move %v>%v", r.Body["from"], r.Body["to"]))
		case "/library/playlists/remove_track":
			out = append(out, "remove")
		}
	}
	return out
}

func checkLog(t *testing.T, h *harness, want ...string) {
	t.Helper()
	if got := log(h); !slices.Equal(got, want) {
		t.Fatalf("requests = %q, want %q", got, want)
	}
}

// onRow puts the cursor on row n (from 0) of the page and clears the log.
func onRow(h *harness, n int) {
	h.t.Helper()
	for range n {
		h.Key("down")
	}
	h.daemon.Reset()
}

// hold presses a key without running what it asks for, so that the answers
// come late; h.run delivers them.
func hold(h *harness, k string) tea.Cmd {
	h.t.Helper()
	_, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: []rune(k)[0], Text: k}))
	return cmd
}

func checkDaemon(t *testing.T, h *harness, want []string) {
	t.Helper()
	if got := h.daemon.PlaylistTracks(pl01); !slices.Equal(got, want) {
		t.Fatalf("daemon order = %v, want %v", got, want)
	}
}

func checkSelected(t *testing.T, h *harness, want string) {
	t.Helper()
	if got := selected(h); got != want {
		t.Fatalf("selected = %s, want %s\n%s", got, want, h.View())
	}
}

var unmoved = order(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)

func TestMoveDownAcrossThePageEdge(t *testing.T) {
	h := longHarness(t)
	onRow(h, 9)
	h.Key("J")
	checkLog(t, h, "page 10", "move 9>10", "page 10")
	checkDaemon(t, h, order(1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 10, 12, 13))
	checkSelected(t, h, "10@10")
	assertGolden(t, "edit_move_next_page", h.View())

	h.daemon.Reset()
	h.Key("[") // the page left behind, as the daemon has it
	checkLog(t, h, "page 0")
	onRow(h, 9)
	checkSelected(t, h, "11@9")
}

func TestMoveUpAcrossThePageEdge(t *testing.T) {
	h := longHarness(t)
	h.Key("]")
	h.daemon.Reset()
	h.Key("K")
	checkLog(t, h, "page 0", "move 10>9", "page 0")
	checkDaemon(t, h, order(1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 10, 12, 13))
	checkSelected(t, h, "11@9")

	h.daemon.Reset()
	h.Key("]")
	h.Key("down") // off the last row, round to the first
	checkSelected(t, h, "10@10")
}

func TestMoveAcrossTheEdgeAndBack(t *testing.T) {
	h := longHarness(t)
	onRow(h, 9)
	h.Key("J")
	h.Key("K")
	checkLog(t, h, "page 10", "move 9>10", "page 10", "page 0", "move 10>9", "page 0")
	checkDaemon(t, h, unmoved)
	checkSelected(t, h, "10@9")
}

// Page one has a copy of the moved song higher up: the cursor keeps the one moved.
func TestMoveAcrossTheEdgeKeepsTheMovedCopy(t *testing.T) {
	h := longHarness(t)
	h.daemon.SetPlaylistTracks(pl01, order(1, 2, 11, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13)...)
	h.Key("]")
	h.daemon.Reset()
	h.Key("K")
	checkLog(t, h, "page 0", "move 10>9", "page 0")
	checkSelected(t, h, "11@9")
	checkDaemon(t, h, order(1, 2, 11, 4, 5, 6, 7, 8, 9, 11, 10, 12, 13))
}

func TestNoMovePastTheFirstAndLastPage(t *testing.T) {
	h := longHarness(t)
	h.daemon.Reset()
	h.Key("K")
	checkLog(t, h)
	if !strings.Contains(h.View(), "Can't move there") {
		t.Fatalf("no notice:\n%s", h.View())
	}
	h.Key("]")
	onRow(h, 2)
	h.Key("J")
	checkLog(t, h)
	checkSelected(t, h, "13@12")
}

func TestNoMoveAcrossTheEdgeUnderAFilter(t *testing.T) {
	h := longHarness(t)
	h.Key("f")
	typeText(h, "Track")
	h.Key("enter") // keep the filter; enter also plays the row and closes the panel
	h.Emit(testSongEvent())
	h.Key("P")
	onRow(h, 9)
	h.Key("J")
	checkLog(t, h)
	if !strings.Contains(h.View(), "Can't move there") {
		t.Fatalf("no notice:\n%s", h.View())
	}
}

func TestFailedPageLoadMovesNothing(t *testing.T) {
	for name, fail := range map[string]func(*harness){
		"error": func(h *harness) { h.daemon.SetStatus("/resolver/tracks", 500) },
		"empty": func(h *harness) { h.daemon.SetPlaylistTracks(pl01, unmoved[:10]...) },
	} {
		t.Run(name, func(t *testing.T) {
			h := longHarness(t)
			onRow(h, 9)
			fail(h)
			before := h.daemon.PlaylistTracks(pl01)
			h.Key("J")
			if got := slices.Compact(log(h)); !slices.Equal(got, []string{"page 10"}) { // reads are retried
				t.Fatalf("requests = %q", got)
			}
			checkDaemon(t, h, before)
			checkSelected(t, h, "10@9")
			if !strings.Contains(h.View(), "Can't move there") {
				t.Fatalf("no notice:\n%s", h.View())
			}
		})
	}
}

func TestEdgeMoveWaitsForQueuedMoves(t *testing.T) {
	h := longHarness(t)
	onRow(h, 8)
	first := hold(h, "J") // to the last row; not sent yet
	edge := hold(h, "J")  // waits for it
	checkLog(t, h)
	h.run(edge)
	checkLog(t, h)
	h.run(first)
	checkLog(t, h, "move 8>9", "page 10", "move 9>10", "page 10")
	checkDaemon(t, h, order(1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 9, 12, 13))
	checkSelected(t, h, "09@10")
}

func TestOneEdgeMoveAtATime(t *testing.T) {
	h := longHarness(t)
	onRow(h, 9)
	load := hold(h, "J")
	h.Key("K") // ignored while the page loads
	h.Key("J")
	checkLog(t, h)
	h.run(load)
	checkLog(t, h, "page 10", "move 9>10", "page 10")
}

func TestFailedQueuedMoveDropsTheEdgeMove(t *testing.T) {
	h := longHarness(t)
	onRow(h, 8)
	h.daemon.SetStatus("/library/playlists/move_track", 500)
	first := hold(h, "J")
	h.run(hold(h, "J"))
	h.run(first)
	checkLog(t, h, "move 8>9", "page 0") // the usual reload of the page
	checkDaemon(t, h, unmoved)
}

func TestFailedEdgeMoveReloadsThePageShown(t *testing.T) {
	h := longHarness(t)
	onRow(h, 9)
	h.daemon.SetStatus("/library/playlists/move_track", 500)
	h.Key("J")
	checkLog(t, h, "page 10", "move 9>10", "page 10")
	checkSelected(t, h, "11@10")
}

// Each of these happens while the neighbour page is loading: the late answer
// changes nothing and moves nothing.
func TestLeavingDropsTheEdgeMove(t *testing.T) {
	keys := func(ks ...string) func(*harness) {
		return func(h *harness) {
			for _, k := range ks {
				h.Key(k)
			}
		}
	}
	for name, leave := range map[string]func(*harness){
		"tab":            keys("tab"),
		"tab and return": keys("tab", "tab", "tab", "tab", "tab"),
		"back":           keys("backspace"),
		"back and open":  keys("backspace", "enter"),
		"closed panel":   keys("P", "P"),
		"search":         keys("/", "esc"),
		"filter":         keys("f", "esc"),
		"other page":     keys("]"),
		"remove":         keys("x"),
		"socket": func(h *harness) {
			h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeDisconnected}})
		},
		"daemon": func(h *harness) {
			h.Send(daemonRestartErrMsg{err: context.Canceled})
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := longHarness(t)
			onRow(h, 9)
			load := hold(h, "J")
			leave(h)
			view := h.View()
			h.daemon.Reset()
			h.run(load)
			checkLog(t, h, "page 10")
			if got := h.View(); got != view {
				t.Fatalf("late answer changed the screen:\n%s", got)
			}
		})
	}
}

// The pinned column keeps to the rows it has loaded.
func TestPinnedColumnEdgeMoveUnchanged(t *testing.T) {
	h := longHarness(t)
	h.Key("backspace")
	h.Key("P") // full screen
	h.Key("t")
	h.Key("tab")
	h.daemon.Reset()
	h.Key("K")
	checkLog(t, h)
}
