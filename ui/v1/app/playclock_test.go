package app

import (
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

var pausedEvent = models.PlayerEvent{Type: models.EventTypePaused, Paused: &models.PausedEventData{}}

// frame advances the fake clock and delivers one fast tick.
func (h *harness) frame(c *fakeClock, d time.Duration) {
	h.t.Helper()
	c.t = c.t.Add(d)
	h.Send(ticker.TickFastMsg{})
}

func (h *harness) wantPosition(ms int) {
	h.t.Helper()
	if got := h.m.songInfo.Position; got != ms {
		h.t.Fatalf("position = %d, want %d", got, ms)
	}
}

// playingHarness has a 200 s track at position 0, playing, on a fake clock.
func playingHarness(t *testing.T) (*harness, *fakeClock) {
	t.Helper()
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	h.Emit(metaAt("spotify:track:one", 0))
	h.Emit(playingEvent)
	return h, c
}

func TestPositionFollowsClockAcrossAStall(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, 180*time.Millisecond)
	h.frame(c, 180*time.Millisecond)
	h.wantPosition(360)
	h.frame(c, 23*time.Second)
	h.wantPosition(23360)
	h.frame(c, time.Hour)
	h.wantPosition(200000)
}

func TestPositionKeepsSubMillisecondRemainder(t *testing.T) {
	h, c := playingHarness(t)
	for range 4 {
		h.frame(c, 1500*time.Microsecond)
	}
	h.wantPosition(6)
}

func TestPositionHoldsWhilePaused(t *testing.T) {
	h, c := playingHarness(t)
	h.frame(c, time.Second)
	c.t = c.t.Add(500 * time.Millisecond) // played, then paused before the next tick
	h.Emit(pausedEvent)
	h.wantPosition(1500)
	h.frame(c, 10*time.Second)
	h.wantPosition(1500)
	c.t = c.t.Add(10 * time.Second)
	h.Emit(playingEvent)
	h.frame(c, 180*time.Millisecond)
	h.wantPosition(1680)
}

func TestPositionNotCreditedBeforePlayback(t *testing.T) {
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	h.frame(c, time.Second)
	h.Emit(metaAt("spotify:track:one", 5000))
	h.frame(c, time.Minute)
	h.wantPosition(5000)
	h.Send(playTrackOkMsg{})
	h.frame(c, time.Second)
	h.wantPosition(6000)
	h.Send(playPauseOkMsg{playing: false})
	c.t = c.t.Add(time.Minute)
	h.Send(playPauseOkMsg{playing: true})
	h.frame(c, time.Second)
	h.wantPosition(7000)
}

func TestPositionReanchorsOnSeekAndMetadata(t *testing.T) {
	h, c := playingHarness(t)
	c.t = c.t.Add(5 * time.Second)
	h.Emit(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{Position: 60000, Duration: 200000}})
	h.frame(c, 180*time.Millisecond)
	h.wantPosition(60180)
	c.t = c.t.Add(5 * time.Second)
	h.Emit(metaAt("spotify:track:two", 0))
	h.frame(c, 180*time.Millisecond)
	h.wantPosition(180)
}

func TestLyricsFollowTheClockAfterAStall(t *testing.T) {
	useLyrics(t, syncedHandler)
	h := newHarness(t, 120, 40)
	c := useFakeClock(t, h)
	h.Emit(metaAt("spotify:track:one", 42000))
	h.Emit(playingEvent)
	h.frame(c, 20*time.Second)
	if _, bold := lineRow(t, h, "Line sixty"); !bold {
		t.Fatalf("highlight did not follow the clock:\n%s", h.View())
	}
}
