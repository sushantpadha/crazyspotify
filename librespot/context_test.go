package librespot

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// eventServer serves one scripted batch of raw events per /events connection,
// dropping every connection but the last without a close handshake, as a
// crashed daemon or a broken socket would.
func eventServer(t *testing.T, conns ...[]string) *eventSocket {
	t.Helper()
	var n atomic.Int32
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := int(n.Add(1)) - 1
		if i >= len(conns) {
			return
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		for _, msg := range conns[i] {
			if err := conn.Write(r.Context(), websocket.MessageText, []byte(msg)); err != nil {
				return
			}
		}
		if i == len(conns)-1 {
			<-done
		}
	}))
	s := newEventSocket(srv.URL)
	t.Cleanup(func() {
		s.Close()
		close(done)
		srv.Close()
	})
	s.Start()
	return s
}

// metadataContexts reads events until it has n metadata events and returns
// their contexts. will_play must not be forwarded.
func metadataContexts(t *testing.T, s *eventSocket, n int) []string {
	t.Helper()
	var out []string
	for len(out) < n {
		select {
		case ev := <-s.Events():
			if ev.Type == models.EventTypeWillPlay {
				t.Fatal("will_play was forwarded")
			}
			if ev.Type == models.EventTypeMetadata {
				out = append(out, ev.Metadata.ContextURI)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("got %d of %d metadata events", len(out), n)
		}
	}
	return out
}

const (
	rawMetadata  = `{"type":"metadata","data":{"uri":"spotify:track:relinked"}}`
	rawWillPlayA = `{"type":"will_play","data":{"context_uri":"spotify:playlist:a","uri":"spotify:track:t"}}`
	rawWillNone  = `{"type":"will_play","data":{"context_uri":"","uri":"spotify:track:t"}}`
)

func TestMetadataTakesTheLastSeenContext(t *testing.T) {
	s := eventServer(t, []string{
		rawWillPlayA, rawMetadata, // the track URI differs from will_play's
		rawMetadata, // still the same context
		`{"type":"playing","data":{"context_uri":"spotify:playlist:b"}}`, rawMetadata,
		`{"type":"paused","data":{"context_uri":"spotify:playlist:c"}}`, rawMetadata,
		`{"type":"seek","data":{"context_uri":"spotify:playlist:d"}}`, rawMetadata,
		`{"type":"volume","data":{"value":1,"max":2}}`, rawMetadata, // carries no context: keeps it
		rawWillNone, rawMetadata,
	})
	got := metadataContexts(t, s, 7)
	want := []string{"spotify:playlist:a", "spotify:playlist:a", "spotify:playlist:b",
		"spotify:playlist:c", "spotify:playlist:d", "spotify:playlist:d", ""}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("contexts = %q, want %q", got, want)
		}
	}
}

func TestReconnectForgetsTheContext(t *testing.T) {
	s := eventServer(t, []string{rawWillPlayA, rawMetadata}, []string{rawMetadata})
	got := metadataContexts(t, s, 2)
	if got[0] != "spotify:playlist:a" || got[1] != "" {
		t.Fatalf("contexts = %q, want the playlist, then none after reconnecting", got)
	}
}
