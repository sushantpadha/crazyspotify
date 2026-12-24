package librespot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

func TestToWebSocketURL(t *testing.T) {
	tests := []struct {
		name      string
		serverURL string
		want      string
	}{
		{name: "http", serverURL: "http://127.0.0.1:4040", want: "ws://127.0.0.1:4040"},
		{name: "https", serverURL: "https://crazyspotify.test", want: "wss://crazyspotify.test"},
		{name: "bare host", serverURL: "127.0.0.1:4040", want: "ws://127.0.0.1:4040"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toWebSocketURL(tt.serverURL); got != tt.want {
				t.Fatalf("toWebSocketURL(%q) = %q, want %q", tt.serverURL, got, tt.want)
			}
		})
	}
}

func TestEventSocketConnectAndReadForwardsSupportedEventsAndIgnoresUnsupported(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			t.Fatalf("path = %q, want /events", r.URL.Path)
		}

		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Fatalf("websocket.Accept() error = %v, want nil", err)
		}
		defer conn.Close(websocket.StatusNormalClosure, "done")

		envelopes := []models.EventEnvelope{
			{
				Type: models.EventTypeMetadata,
				Data: rawJSON(t, `{
					"context_uri": "spotify:playlist:playlist-id",
					"uri": "spotify:track:track-id",
					"name": "Track",
					"artist_names": ["Artist"],
					"album_name": "Album",
					"position": 12000,
					"duration": 180000
				}`),
			},
			{
				Type: "unknown",
				Data: rawJSON(t, `{}`),
			},
			{
				Type: models.EventTypeVolume,
				Data: rawJSON(t, `{"value": 32768, "max": 65535}`),
			},
		}

		for _, envelope := range envelopes {
			if err := wsjson.Write(r.Context(), conn, envelope); err != nil {
				t.Fatalf("wsjson.Write(%s) error = %v, want nil", envelope.Type, err)
			}
		}
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	socket := newEventSocket(server.URL)
	err := socket.connectAndRead()
	if status := websocket.CloseStatus(err); status != websocket.StatusNormalClosure {
		t.Fatalf("connectAndRead() error = %v, close status = %d, want normal closure", err, status)
	}

	first := readBufferedEvent(t, socket)
	if first.Type != models.EventTypeMetadata || first.Metadata == nil {
		t.Fatalf("first event = %#v, want metadata event", first)
	}
	if first.Metadata.URI != "spotify:track:track-id" || first.Metadata.Name != "Track" {
		t.Fatalf("metadata event = %#v, want track-id Track", first.Metadata)
	}

	second := readBufferedEvent(t, socket)
	if second.Type != models.EventTypeVolume || second.Volume == nil {
		t.Fatalf("second event = %#v, want volume event", second)
	}
	if second.Volume.Value != 32768 || second.Volume.Max != 65535 {
		t.Fatalf("volume event = %#v, want 32768/65535", second.Volume)
	}

	if third := readBufferedEvent(t, socket); third.Type != models.EventTypeDisconnected {
		t.Fatalf("third event = %#v, want disconnected after the normal close", third)
	}

	select {
	case ev := <-socket.events:
		t.Fatalf("unexpected extra event: %#v", ev)
	default:
	}
}

func rawJSON(t *testing.T, value string) json.RawMessage {
	t.Helper()
	if !json.Valid([]byte(value)) {
		t.Fatalf("invalid test JSON: %s", value)
	}
	return json.RawMessage(value)
}

func readBufferedEvent(t *testing.T, socket *eventSocket) models.PlayerEvent {
	t.Helper()
	select {
	case event := <-socket.events:
		return event
	default:
		t.Fatal("expected buffered websocket event")
	}
	return models.PlayerEvent{}
}

func nextEvent(t *testing.T, ch <-chan models.PlayerEvent) models.PlayerEvent {
	t.Helper()
	select {
	case ev, ok := <-ch:
		if !ok {
			t.Fatal("events channel closed, want an event")
		}
		return ev
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for an event")
	}
	return models.PlayerEvent{}
}

func TestEventSocketReconnectsAfterNormalClose(t *testing.T) {
	for _, code := range []websocket.StatusCode{websocket.StatusNormalClosure, websocket.StatusGoingAway} {
		t.Run(code.String(), func(t *testing.T) {
			var conns atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					return
				}
				if conns.Add(1) == 1 {
					conn.Close(code, "bye")
					return
				}
				defer conn.Close(websocket.StatusNormalClosure, "")
				wsjson.Write(r.Context(), conn, models.EventEnvelope{
					Type: models.EventTypeVolume,
					Data: rawJSON(t, `{"value": 1, "max": 2}`),
				})
				<-r.Context().Done()
			}))
			defer server.Close()

			socket := newEventSocket(server.URL)
			socket.Start()
			defer socket.Close()

			for _, want := range []models.EventType{models.EventTypeDisconnected, models.EventTypeReconnected, models.EventTypeVolume} {
				if got := nextEvent(t, socket.Events()); got.Type != want {
					t.Fatalf("event = %#v, want type %s", got, want)
				}
			}
		})
	}
}

func TestEventSocketCloseEndsStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		conn.Close(websocket.StatusGoingAway, "bye")
	}))
	defer server.Close()

	socket := newEventSocket(server.URL)
	socket.Start()
	if got := nextEvent(t, socket.Events()); got.Type != models.EventTypeDisconnected {
		t.Fatalf("event = %#v, want disconnected", got)
	}
	socket.Close()

	deadline := time.After(5 * time.Second)
	for {
		select {
		case _, ok := <-socket.Events():
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("events channel not closed after Close()")
		}
	}
}

// A connection that was up resets the wait, so a server that accepts and
// closes at once is tried every 200 ms and no slower.
func TestEventSocketRetriesAfterAConnectionAtTheBaseDelay(t *testing.T) {
	var conns atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		conns.Add(1)
		conn.Close(websocket.StatusNormalClosure, "bye")
	}))
	defer server.Close()

	socket := newEventSocket(server.URL)
	socket.Start()
	defer socket.Close()
	go func() {
		for range socket.Events() {
		}
	}()

	time.Sleep(3 * time.Second)
	// 200 ms apart gives about 15; doubling to 3 s gives 5
	if n := conns.Load(); n < 10 {
		t.Fatalf("%d connections in 3 s, want at least 10", n)
	}
}

// active and inactive reach the app and leave the context tracker alone.
func TestEventSocketForwardsActiveAndInactive(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("websocket.Accept() error = %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "done")
		for _, env := range []models.EventEnvelope{
			{Type: models.EventTypePlaying, Data: rawJSON(t, `{"context_uri":"spotify:album:a","uri":"spotify:track:t"}`)},
			{Type: models.EventTypeInactive},
			{Type: models.EventTypeActive},
			{Type: models.EventTypeMetadata, Data: rawJSON(t, `{"uri":"spotify:track:t"}`)},
		} {
			if err := wsjson.Write(r.Context(), conn, env); err != nil {
				t.Errorf("wsjson.Write(%s) error = %v", env.Type, err)
			}
		}
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	socket := newEventSocket(server.URL)
	_ = socket.connectAndRead()
	var got []models.EventType
	for range 4 {
		ev := readBufferedEvent(t, socket)
		got = append(got, ev.Type)
		if ev.Type == models.EventTypeMetadata && ev.Metadata.ContextURI != "spotify:album:a" {
			t.Fatalf("context after active/inactive = %q", ev.Metadata.ContextURI)
		}
	}
	want := []models.EventType{models.EventTypePlaying, models.EventTypeInactive, models.EventTypeActive, models.EventTypeMetadata}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}
