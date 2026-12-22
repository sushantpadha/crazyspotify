package librespot

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

type eventSocket struct {
	serverURL string
	events    chan models.PlayerEvent
	done      chan struct{}
	startOnce sync.Once
	connected bool // a dial has succeeded before; used by run's goroutine only
}

func newEventSocket(serverURL string) *eventSocket {
	return &eventSocket{
		serverURL: serverURL,
		events:    make(chan models.PlayerEvent, 32),
		done:      make(chan struct{}),
	}
}

func (s *eventSocket) Events() <-chan models.PlayerEvent {
	return s.events
}

// Start begins reading events. Calls after the first are no-ops.
func (s *eventSocket) Start() {
	s.startOnce.Do(func() { go s.run() })
}

func (s *eventSocket) Close() {
	select {
	case <-s.done:
		return
	default:
		close(s.done)
	}
}

func (s *eventSocket) run() {
	defer close(s.events)

	backoff := 200 * time.Millisecond
	for {
		select {
		case <-s.done:
			return
		default:
		}

		err := s.connectAndRead()
		if err != nil {
			logger.Log.Warn().Err(err).Msg("event websocket disconnected")
			if closeStatus := websocket.CloseStatus(err); closeStatus == websocket.StatusNormalClosure || closeStatus == websocket.StatusGoingAway {
				return
			}
		}

		select {
		case <-s.done:
			return
		case <-time.After(backoff):
			if backoff < 3*time.Second {
				backoff *= 2
				if backoff > 3*time.Second {
					backoff = 3 * time.Second
				}
			}
		}
	}
}

func (s *eventSocket) connectAndRead() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	wsURL := toWebSocketURL(s.serverURL) + "/events"
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	logger.Log.Info().Str("url", wsURL).Msg("connected to event websocket")

	// Per connection: after a reconnect or a daemon restart the old context may
	// be wrong, and no context is better than a stale one.
	var tracker contextTracker

	if s.connected { // events sent while the socket was down are lost
		select {
		case s.events <- models.PlayerEvent{Type: models.EventTypeReconnected}:
		case <-s.done:
			return nil
		}
	}
	s.connected = true

	for {
		select {
		case <-s.done:
			return nil
		default:
		}

		var envelope models.EventEnvelope
		if err := wsjson.Read(context.Background(), conn, &envelope); err != nil {
			// A dropped connection, not a deliberate close (that ends the
			// stream): what plays is unknown until the reconnect.
			if st := websocket.CloseStatus(err); st != websocket.StatusNormalClosure && st != websocket.StatusGoingAway {
				select {
				case s.events <- models.PlayerEvent{Type: models.EventTypeDisconnected}:
				case <-s.done:
				}
			}
			return err
		}

		eventBytes, err := json.Marshal(envelope)
		if err != nil {
			logger.Log.Warn().Err(err).Msg("failed to marshal websocket event envelope")
			continue
		}

		event, err := models.DecodePlayerEvent(eventBytes)
		if err != nil {
			logger.Log.Debug().Err(err).Str("type", string(envelope.Type)).Msg("ignoring unsupported websocket event")
			continue
		}

		if !tracker.apply(&event) {
			continue
		}

		select {
		case s.events <- event:
		case <-s.done:
			return nil
		}
	}
}

// contextTracker supplies the context of metadata events, which the daemon
// sends without one. Every other event naming a context_uri reports the context
// in force, so the last one seen wins, empty included (nothing to carry over).
// It is not matched by track URI: Spotify relinks tracks.
type contextTracker struct{ uri string }

// apply updates the context from ev or fills it in, and reports whether ev is
// to be passed on.
func (c *contextTracker) apply(ev *models.PlayerEvent) bool {
	switch {
	case ev.WillPlay != nil:
		c.uri = ev.WillPlay.ContextURI
		return false
	case ev.Playing != nil:
		c.uri = ev.Playing.ContextURI
	case ev.Paused != nil:
		c.uri = ev.Paused.ContextURI
	case ev.Seek != nil:
		c.uri = ev.Seek.ContextURI
	case ev.Metadata != nil && ev.Metadata.ContextURI == "":
		ev.Metadata.ContextURI = c.uri
	}
	return true
}

func toWebSocketURL(serverURL string) string {
	if strings.HasPrefix(serverURL, "https://") {
		return "wss://" + strings.TrimPrefix(serverURL, "https://")
	}
	if strings.HasPrefix(serverURL, "http://") {
		return "ws://" + strings.TrimPrefix(serverURL, "http://")
	}
	return fmt.Sprintf("ws://%s", serverURL)
}
