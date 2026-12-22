package app

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

func (h *harness) doubleEnter() {
	h.t.Helper()
	enter := tea.Key{Code: tea.KeyEnter}
	a, b := h.press(enter), h.press(enter)
	h.run(a)
	h.run(b)
}

func TestDoubleEnterInThePickerAddsOnce(t *testing.T) {
	t.Run("run", func(t *testing.T) {
		h, _ := addHarness(t)
		h.Key("+")
		h.doubleEnter()
		if got := sent(t, h, plMine); len(got) != 1 || len(requests(h, containsPath)) != 1 {
			t.Fatalf("sent %v, %d checks", got, len(requests(h, containsPath)))
		}
	})
	t.Run("song", func(t *testing.T) {
		h, _ := addHarness(t)
		h.keys("esc", "+")
		h.doubleEnter()
		if got := sent(t, h, plMine); len(got) != 1 {
			t.Fatalf("sent %v", got)
		}
	})
	t.Run("auto-add", func(t *testing.T) {
		h, _ := autoHarness(t, 120, 40, false)
		h.Key("A")
		h.daemon.Reset()
		h.doubleEnter()
		wantAutoAdd(t, h, true)
		if n := pinReloads(h); n != 1 {
			t.Fatalf("picked %d times", n)
		}
	})
}

func TestSecondConfirmAddsNothing(t *testing.T) {
	// picker: a song already there
	h, _ := addHarness(t)
	h.daemon.SetPlaylistTracks(plMine, tracks("a", "b", "c")...)
	h.keys("esc", "+", "enter")
	row := overlay.Row{ID: plMine, Label: "Road Trip"}
	h.Key("y")
	h.Send(overlay.ConfirmMsg{Overlay: playlistOverlayID, Row: row, Yes: true})
	if got := sent(t, h, plMine); len(got) != 1 {
		t.Fatalf("picker sent %v", got)
	}

	// run: the check failed
	h, _ = addHarness(t)
	h.daemon.SetStatus(containsPath, http.StatusNotFound)
	h.keys("+", "enter")
	job := addJob{uri: plMine, name: "Road Trip", songs: tracks("a")}
	h.Key("y")
	h.Send(overlay.ConfirmMsg{Overlay: runAddOverlayID, Row: overlay.Row{Data: job}, Yes: true})
	if got := sent(t, h, plMine); len(got) != 1 {
		t.Fatalf("run sent %v", got)
	}

	// pin
	h, _ = addHarness(t)
	h.keys("esc")
	pinMine(h)
	h.daemon.SetPlaylistTracks(plMine, tracks("a", "b", "c")...)
	h.keys("P", "+", "y")
	h.Send(overlay.ConfirmMsg{Overlay: pinAddOverlayID, Row: overlay.Row{Data: tracks("a")}, Yes: true})
	if got := sent(t, h, plMine); len(got) != 1 {
		t.Fatalf("pin sent %v", got)
	}
}

func TestRunAddRefusesWhileAnAddIsInFlight(t *testing.T) {
	h, _ := addHarness(t)
	var f *runFeature
	for _, x := range h.m.features {
		if r, ok := x.(*runFeature); ok {
			f = r
		}
	}
	job := addJob{uri: plMine, name: "Road Trip", songs: tracks("a")}
	if f.start(h.m, job, true) == nil {
		t.Fatal("first add not started")
	}
	if f.start(h.m, job, true) != nil {
		t.Fatal("second add started")
	}
	wantNotice(t, h, "Still adding")
}

func TestRunAddCheckFailsWhileTheUserIsBusy(t *testing.T) {
	for name, busy := range map[string]func(*harness){
		"overlay": func(h *harness) { h.m.openOverlay(overlay.New(overlay.Config{ID: "other", Title: "Other"})) },
		"search":  func(h *harness) { h.Key("/") },
	} {
		h, _ := addHarness(t)
		pinMine(h)
		h.Key("P")
		h.daemon.SetStatus(containsPath, http.StatusNotFound)
		add := h.press(tea.Key{Code: '+', Text: "+"}) // full screen: straight to the pin
		busy(h)
		if name == "search" && !h.m.textInputFocused() {
			t.Fatal("search not focused")
		}
		h.run(add)
		wantNotice(t, h, "Couldn't check Road Trip, nothing added")
		if h.m.overlayOpen(runAddOverlayID) {
			t.Fatalf("%s: asked anyway", name)
		}
		if name == "overlay" && !h.m.overlayOpen("other") {
			t.Fatal("the user's overlay was replaced")
		}
		if n := len(h.m.mediaCenter.Run()); n != 4 {
			t.Fatalf("%s: run = %d rows", name, n)
		}
	}
}

// reconnectAfter drops the event socket, lets gap happen while it is down and
// then delivers the reconnect notice.
func (h *harness) reconnectAfter(gap func()) {
	h.t.Helper()
	h.daemon.DropEvents()
	for {
		select {
		case msg := <-h.events:
			if ev, ok := msg.(playerEventMsg); ok && ev.event.Type == models.EventTypeReconnected {
				gap()
				h.Send(msg)
				ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
				defer cancel()
				if err := h.daemon.WaitConnected(ctx); err != nil {
					h.t.Fatal(err)
				}
				return
			}
			h.Send(msg)
		case <-time.After(cmdTimeout):
			h.t.Fatal("no reconnect")
		}
	}
}

func statusTrack(id, name, ctx string) models.Status {
	return models.Status{ContextURI: &ctx, Track: &models.StatusTrack{
		URI: "spotify:track:" + id, Name: name, Position: 3000, Duration: 200000,
	}}
}

func TestReconnectToAnotherTrack(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.autoplay("old", "Old")
	h.listen(c, 60*time.Second)
	h.daemon.SetPlayerStatus(statusTrack("new", "New", playedStation))
	h.reconnectAfter(func() { h.listen(c, 150*time.Second) })
	wantSent(t, h, plMine) // nobody heard the rest of the old song
	h.listen(c, 99*time.Second)
	wantSent(t, h, plMine)
	h.listen(c, time.Second)
	wantSent(t, h, plMine, tracks("new"))
	if got := h.m.history.Entries(); len(got) != 2 || got[0].URI != "spotify:track:new" || !got[0].Auto {
		t.Fatalf("history = %+v", got)
	}
}

func TestReconnectToTheSameTrack(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.autoplay("a", "Alpha")
	h.listen(c, 60*time.Second)
	before, _ := h.m.history.Listened()
	h.daemon.SetPlayerStatus(statusTrack("a", "Alpha", playedStation))
	h.reconnectAfter(func() {})
	h.listen(c, 39*time.Second)
	wantSent(t, h, plMine)
	h.listen(c, time.Second)
	wantSent(t, h, plMine, tracks("a"))
	if after, _ := h.m.history.Listened(); after.Seq != before.Seq {
		t.Fatal("a new play-through")
	}
	if n := len(h.m.history.Entries()); n != 1 {
		t.Fatalf("%d entries", n)
	}
}

func TestCrashStopsTheHistoryClock(t *testing.T) {
	h, c := autoHarness(t, 120, 40, true)
	h.Key("A")
	h.autoplay("a", "Alpha")
	h.listen(c, 10*time.Second)
	h.Send(crashMsg())
	h.listen(c, 2*time.Minute)
	wantSent(t, h, plMine)
	if got := h.m.history.Entries(); len(got) != 0 {
		t.Fatalf("recorded %+v", got)
	}
	h.Emit(playingEvent) // events are back: the clock runs again
	h.listen(c, 90*time.Second)
	if got := sent(t, h, plMine); !slices.EqualFunc(got, [][]string{tracks("a")}, slices.Equal) {
		t.Fatalf("sent %v", got)
	}
}
