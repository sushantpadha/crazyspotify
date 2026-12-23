package app

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

// answer performs the request cmd asks for and returns the daemon's reply
// undelivered, so that a test can deliver it late.
func answer(h *harness, cmd tea.Cmd) tea.Msg {
	h.t.Helper()
	msg := cmd()
	if _, ok := msg.(common.MediaRequest); ok {
		_, next := h.m.Update(msg)
		msg = next()
		if b, ok := msg.(tea.BatchMsg); ok { // the spinner, then the request
			msg = b[len(b)-1]()
		}
	}
	return msg
}

// step performs one held cmd and returns what Update asks for in turn.
func step(h *harness, cmd tea.Cmd) tea.Cmd {
	h.t.Helper()
	_, next := h.m.Update(cmd())
	return next
}

// A reload answering while a later move is in flight and another is held for
// the page edge is not applied, and the held move survives it.
func TestLateReloadKeepsTheEdgeMove(t *testing.T) {
	h := longHarness(t)
	onRow(h, 7)
	reload := step(h, hold(h, "J"))
	old := answer(h, reload) // the song at row 8
	second := hold(h, "J")
	edge := hold(h, "J")
	h.run(edge)
	h.Send(old)
	checkSelected(t, h, "08@9")
	h.run(second)
	checkLog(t, h, "move 7>8", "page 0", "move 8>9", "page 10", "move 9>10", "page 10")
	checkDaemon(t, h, order(1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 8, 12, 13))
	checkSelected(t, h, "08@10")
}

func TestLateReloadKeepsThePendingMove(t *testing.T) {
	h := longHarness(t)
	onRow(h, 6)
	reload := step(h, hold(h, "J"))
	old := answer(h, reload)
	second := hold(h, "J")
	h.Send(old)
	checkSelected(t, h, "07@8")
	h.run(hold(h, "J"))
	h.run(second)
	checkLog(t, h, "move 6>7", "page 0", "move 7>8", "move 8>9", "page 0")
	checkSelected(t, h, "07@9")
}

// A reload that answers after the moves it predates is dropped: the reload
// that followed them is newer.
func TestReloadOlderThanAFinishedMoveIsDropped(t *testing.T) {
	h := longHarness(t)
	onRow(h, 6)
	old := answer(h, step(h, hold(h, "J")))
	h.Key("J")
	h.Send(old)
	checkLog(t, h, "move 6>7", "page 0", "move 7>8", "page 0")
	checkSelected(t, h, "07@8")
}

// A page the user asked for shows, and is reloaded if it predates a move.
func TestPageOlderThanAMoveIsReloaded(t *testing.T) {
	h := longHarness(t)
	h.daemon.Reset()
	move := hold(h, "J")
	next := answer(h, hold(h, "]"))
	h.run(move)
	h.Send(next)
	checkLog(t, h, "page 10", "move 0>1", "page 10")

	h = longHarness(t)
	h.daemon.Reset()
	move = hold(h, "J")
	next = answer(h, hold(h, "]"))
	_, cmd := h.m.Update(next) // shown while the move is pending
	h.run(cmd)
	wantView(t, h, "Track 11")
	h.run(move)
	checkLog(t, h, "page 10", "move 0>1", "page 10")
}

// An edge move dropped while its playlist owes a reload still gets one.
func TestDroppedEdgeMoveLeavesNoOldPage(t *testing.T) {
	h := longHarness(t)
	onRow(h, 8)
	first := hold(h, "J")
	h.run(hold(h, "J"))
	h.Send(playerEventMsg{event: models.PlayerEvent{Type: models.EventTypeDisconnected}})
	h.run(first)
	checkLog(t, h, "move 8>9", "page 0")
}

const pl02URI = "spotify:playlist:pl02"

// twoLists is the full-screen view with pl01 open, both playlists editable.
func twoLists(t *testing.T) *harness {
	t.Helper()
	h := newHarnessWith(t, t.TempDir(), 160, 48, func(h *harness) {
		wsDaemon(h)
		h.daemon.SetPlaylists([]models.LibraryPlaylist{
			{URI: pl01, Name: "Playlist 01", CanEdit: true},
			{URI: pl02URI, Name: "Playlist 02", CanEdit: true},
		})
		h.daemon.SetPlaylistTracks(pl01, pinURIs(3)...)
		h.daemon.SetPlaylistTracks(pl02URI, pinURIs(3)...)
	})
	h.keys("P", "P", "enter")
	h.daemon.Reset()
	return h
}

func openSecond(h *harness) { h.keys("backspace", "down", "enter") }

func pinFirst(h *harness) {
	h.m.mediaCenter.Pin(pl01, "Playlist 01")
	h.run(loadPinnedCmd(h.m, pl01))
}

func pinReads(h *harness) (n int) {
	for _, r := range requests(h, resolvePath) {
		if r.Query.Get("uri") == pl01 {
			n++
		}
	}
	return n
}

// Every playlist with a move in the queue is reloaded, not only the last one.
func TestEveryMovedPlaylistIsReloaded(t *testing.T) {
	h := twoLists(t)
	first := hold(h, "J")
	pinFirst(h) // answers before the move is sent
	openSecond(h)
	h.run(hold(h, "J"))
	h.daemon.Reset()
	h.run(first)
	if n := pinReads(h); n != 1 {
		t.Fatalf("pin reloaded %d times", n)
	}
	h.Key("tab")
	if uri, pos := cursor(t, h); uri != pinURIs(2)[1] || pos != 0 {
		t.Fatalf("pin shows the old order: %s at %d", uri, pos)
	}
}

// A move further back in the queue holds a reload off too.
func TestQueuedPinMoveHoldsOffReloads(t *testing.T) {
	for name, failed := range map[string]bool{"sent": false, "dropped": true} {
		t.Run(name, func(t *testing.T) {
			h := twoLists(t)
			pinFirst(h)
			openSecond(h)
			first := hold(h, "J") // pl02, in flight
			h.Key("tab")
			h.run(hold(h, "J")) // pl01, queued
			h.run(h.m.reloadPinned(pl01))
			if uri, pos := cursor(t, h); uri != pinURIs(1)[0] || pos != 1 {
				t.Fatalf("moved row lost: %s at %d", uri, pos)
			}
			h.daemon.Reset()
			if failed {
				h.daemon.SetStatus("/library/playlists/move_track", 500)
			}
			h.run(first)
			if n := pinReads(h); n != 1 {
				t.Fatalf("pin reloaded %d times", n)
			}
			want := pinURIs(1)[0] // the moved song is in row 1
			if failed {
				want = pinURIs(2)[1] // the daemon's order again
			}
			if uri, pos := cursor(t, h); uri != want || pos != 1 {
				t.Fatalf("after the queue: %s at %d", uri, pos)
			}
		})
	}
}
