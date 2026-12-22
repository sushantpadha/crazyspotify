package app

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// reconnect drops the event socket and delivers the next event the model gets,
// the reconnect notice.
func (h *harness) reconnect() {
	h.t.Helper()
	h.daemon.DropEvents()
	select {
	case msg := <-h.events:
		h.Send(msg)
	case <-time.After(cmdTimeout):
		h.t.Fatal("no event after the socket dropped")
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	if err := h.daemon.WaitConnected(ctx); err != nil {
		h.t.Fatal(err)
	}
}

func statusReads(h *harness) (n int) {
	for _, r := range h.daemon.Requests() {
		if r.Path == "/status" {
			n++
		}
	}
	return n
}

func TestReconnectReadsStatusOnce(t *testing.T) {
	h, c := playingHarness(t)
	h.daemon.SetPlayerStatus(models.Status{Paused: true, Track: &models.StatusTrack{
		URI: "spotify:track:one", Name: "Test Song", Position: 90000, Duration: 200000,
	}})
	h.daemon.Reset()
	h.reconnect()
	if n := statusReads(h); n != 1 {
		t.Fatalf("/status read %d times, want 1", n)
	}
	h.wantPosition(90000)
	h.frame(c, time.Second) // paused, as the daemon said
	h.wantPosition(90000)

	// A track change lost in the gap, and playing again.
	h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{
		URI: "spotify:track:two", Name: "Next Song", ArtistNames: []string{"Other Artist"}, Position: 3000, Duration: 100000,
	}})
	h.reconnect()
	h.frame(c, time.Second)
	h.wantPosition(4000)
	if v := h.View(); !strings.Contains(v, "Next Song") {
		t.Fatalf("new track not shown:\n%s", v)
	}
}
