package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot"
)

func seekRequests(h *harness) (n int, last float64) {
	for _, r := range h.daemon.Requests() {
		if r.Path == "/player/seek" {
			n++
			last, _ = r.Body["position"].(float64)
		}
	}
	return
}

// A stalled daemon endpoint makes the transport call give up at the timeout,
// and the user sees a notice.
func TestTransportCallTimesOut(t *testing.T) {
	old := librespot.TransportTimeout
	librespot.TransportTimeout = 150 * time.Millisecond
	t.Cleanup(func() { librespot.TransportTimeout = old })

	h := newHarness(t, 120, 40)
	h.daemon.Stall("/player/next")
	start := time.Now()
	h.Key("n")
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("next took %s, want it to give up at the timeout", d)
	}
	if n := len(h.daemon.Requests()); n != 1 {
		t.Fatalf("daemon saw %d requests, want 1 (no retry)", n)
	}
	if v := h.View(); !strings.Contains(v, "Daemon not responding") {
		t.Fatalf("no timeout notice:\n%s", v)
	}
}

// While one seek is in flight, more presses fold into one follow-up seek.
func TestSeekPressesCoalesce(t *testing.T) {
	h := newHarness(t, 120, 40)
	release := h.daemon.Stall("/player/seek")
	first := make(chan struct{})
	go func() {
		defer close(first)
		h.Key("l")
	}()
	deadline := time.Now().Add(5 * time.Second)
	for n, _ := seekRequests(h); n == 0; n, _ = seekRequests(h) {
		if time.Now().After(deadline) {
			t.Fatal("first seek never reached the daemon")
		}
		time.Sleep(5 * time.Millisecond)
	}
	for range 9 {
		h.Key("l") // must not block on the in-flight request
	}
	release()
	select {
	case <-first:
	case <-time.After(5 * time.Second):
		t.Fatal("follow-up seek never finished")
	}
	n, last := seekRequests(h)
	if n > 2 {
		t.Fatalf("%d seek requests for 10 presses, want at most 2", n)
	}
	step := float64(utils.GetConfig().Librespot.SeekStepMs)
	if n == 2 && last != 9*step {
		t.Fatalf("follow-up seek = %v ms, want %v (the 9 coalesced presses)", last, 9*step)
	}
}
