package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// pressHeld applies a key and returns its cmd unrun: the daemon has not answered yet.
func (h *harness) pressHeld(k rune) tea.Cmd {
	h.t.Helper()
	_, cmd := h.m.Update(tea.KeyPressMsg(tea.Key{Code: k, Text: string(k)}))
	return cmd
}

// listRows is songRows without the "Removed ..." notice.
func listRows(h *harness) []string {
	lines := slices.DeleteFunc(strings.Split(h.View(), "\n"), func(l string) bool { return strings.Contains(l, "Removed") })
	return songRows(strings.Join(lines, "\n"))
}

// cycleToPlaylists tabs from Liked Songs back round to Playlists.
func (h *harness) cycleToPlaylists() {
	h.t.Helper()
	for range 4 {
		h.Key("tab")
	}
}

func TestRemoveThenSwitchTabReloadsOnReturn(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	answer := h.pressHeld('x')
	h.Key("tab")
	h.run(answer)
	if n := gets(h, "/resolver/tracks"); n != 0 {
		t.Fatalf("%d reads for a list that is not on screen", n)
	}
	h.cycleToPlaylists()
	if n := gets(h, "/resolver/tracks"); n != 1 {
		t.Fatalf("songs read %d times on return, want 1", n)
	}
	if got := listRows(h); !slices.Equal(got, []string{"Song Two", "Song One"}) {
		t.Fatalf("rows = %v", got)
	}
	h.daemon.Reset()
	h.Key("tab")
	h.cycleToPlaylists()
	if n := gets(h, "/resolver/tracks"); n != 0 {
		t.Fatalf("read again %d times", n)
	}
}

func TestFailedMoveOnAnotherTabReloadsOnReturn(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	before := songRows(h.View())
	h.daemon.SetStatus("/library/playlists/move_track", 500)
	answer := h.pressHeld('J')
	h.Key("tab")
	h.run(answer)
	h.cycleToPlaylists()
	if got := songRows(h.View()); !slices.Equal(got, before) {
		t.Fatalf("rows = %v, daemon order = %v", got, before)
	}
}

func TestRemoveThenClosePanelReloadsOnReopen(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	answer := h.pressHeld('x')
	h.Key("P") // full
	h.Key("P") // closed
	h.run(answer)
	h.daemon.Reset()
	h.Key("P")
	if got := listRows(h); !slices.Equal(got, []string{"Song Two", "Song One"}) {
		t.Fatalf("rows = %v", got)
	}
}

func TestRefetchAnswerAfterBackLeavesPlaylists(t *testing.T) {
	h := editHarness(t)
	openSongs(h)
	answer := h.pressHeld('x')
	// apply the daemon's answer, hold the reload it asks for
	msg := answer()
	for {
		b, ok := msg.(tea.BatchMsg)
		if !ok {
			break
		}
		msg = b[0]()
	}
	_, reload := h.m.Update(msg)
	h.Send(tea.KeyPressMsg(tea.Key{Code: tea.KeyBackspace}))
	h.run(reload)
	if v := h.View(); !strings.Contains(v, "Playlist 01") || strings.Contains(v, "Song Two") {
		t.Fatalf("late answer replaced the playlists:\n%s", v)
	}
}

func TestSecondFilterShowsEveryPageBeforeTyping(t *testing.T) {
	h := newHarness(t, 120, 40)
	h.Key("P")
	h.Key("f")
	h.Key("esc")
	h.Key("f")
	for range 10 { // past the first page, without typing
		h.Key("down")
	}
	if v := h.View(); !strings.Contains(v, "Playlist 11") {
		t.Fatalf("only the current page is filtered:\n%s", v)
	}
}

func oneStatus(ctx string, posMs int) models.Status {
	return models.Status{ContextURI: &ctx, Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "Test Song", Position: posMs, Duration: 200000,
	}}
}

func TestSessionHoldsItsPositionWhileEventsAreLost(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, 10*time.Second)
	h.daemon.SetPlayerStatus(oneStatus("", 12000))
	h.reconnectAfter(func() {
		c.t = c.t.Add(time.Minute)
		h.m.session.Save(false)
		if got := savedSession(t).PositionMs; got != 10000 {
			t.Fatalf("position saved in the gap = %d, want 10000", got)
		}
	})
	h.m.session.Save(false)
	if got := savedSession(t).PositionMs; got != 12000 {
		t.Fatalf("position after reconnect = %d, want the daemon's 12000", got)
	}
}

func TestSessionStopsAdvancingAfterACrash(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, 10*time.Second)
	h.Send(daemonRestartErrMsg{})
	c.t = c.t.Add(time.Minute)
	h.m.session.Save(false)
	if got := savedSession(t).PositionMs; got != 10000 {
		t.Fatalf("position = %d, want 10000", got)
	}
}

// The same song picked up from another playlist during the gap.
func TestReconnectToSameTrackInAnotherContext(t *testing.T) {
	h, c := playingHarness(t)
	h.listen(c, 10*time.Second)
	h.daemon.SetPlayerStatus(oneStatus(pl02, 12000))
	h.reconnect()
	h.listen(c, 20*time.Second)
	h.m.session.Save(false)
	if got := savedSession(t).ContextURI; got != pl02 {
		t.Fatalf("session context = %q", got)
	}
	got := h.m.history.Entries()
	if len(got) != 1 || got[0].ContextURI != pl02 {
		t.Fatalf("history = %+v", got)
	}
}
