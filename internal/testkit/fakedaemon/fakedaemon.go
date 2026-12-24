// Package fakedaemon is a fake go-librespot API server for tests.
package fakedaemon

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// Request is one recorded HTTP call. Body is the decoded JSON object, nil if
// the request had no body or it was not a JSON object; Raw always holds the bytes.
type Request struct {
	Method string
	Path   string
	Query  url.Values
	Body   map[string]any
	Raw    []byte
}

type Server struct {
	t      testing.TB
	srv    *httptest.Server
	done   chan struct{}
	mu     sync.Mutex
	reqs   []Request
	status map[string]int
	later  map[string]laterStatus // see SetStatusAfter
	drops  map[string]bool        // see DropConnection
	stalls map[string]chan struct{}
	conns  map[*websocket.Conn]struct{}
	tracks []models.ResolvedTrack
	lib    libState // see library.go

	async   bool      // see SetAsyncLoad
	loading bool      // async: a track was started and its metadata event has not been emitted
	dropped []Request // async: requests the daemon ignored because they came too early
}

// New starts a fake daemon; it is closed via t.Cleanup.
func New(t testing.TB) *Server {
	s := &Server{t: t, done: make(chan struct{}), status: map[string]int{}, stalls: map[string]chan struct{}{}, conns: map[*websocket.Conn]struct{}{}}
	s.srv = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(func() {
		close(s.done)
		s.srv.Close()
	})
	return s
}

func (s *Server) URL() string { return s.srv.URL }

// SetResolvedTracks makes /resolver/tracks return tracks for any uri, paged by
// offset and limit (no limit: all of them).
func (s *Server) SetResolvedTracks(tracks []models.ResolvedTrack) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tracks = tracks
}

// SetAsyncLoad makes the fake load tracks like the real daemon. /player/play,
// /player/next, /player/prev and /player/skip_to answer at once but the new
// track counts as loaded only once a metadata event is emitted. Until then a
// /player/seek or /player/shuffle_context is ignored: it is recorded in
// Requests and in Dropped. Off by default.
func (s *Server) SetAsyncLoad(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.async = on
	s.loading = false
}

// Dropped returns every request an async-load daemon ignored because the track
// had not loaded yet. Reset does not clear it, so startup requests count.
func (s *Server) Dropped() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.dropped...)
}

// Requests returns a copy of the recorded requests (not /events).
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.reqs...)
}

// Reset clears recorded requests and forced statuses.
func (s *Server) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reqs = nil
	s.status = map[string]int{}
	s.later, s.drops = nil, nil
}

// SetStatus makes every request to path answer with code and an empty body.
func (s *Server) SetStatus(path string, code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status[path] = code
}

// ClearStatus lifts a SetStatus on path.
func (s *Server) ClearStatus(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.status, path)
}

type laterStatus struct{ ok, code int }

// SetStatusAfter lets the next ok requests to path through, then answers every
// later one with code. Reset clears it.
func (s *Server) SetStatusAfter(path string, ok, code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.later == nil {
		s.later = map[string]laterStatus{}
	}
	s.later[path] = laterStatus{ok, code}
}

// DropConnection makes requests to path be read and recorded, then cut without
// an answer. Reset clears it.
func (s *Server) DropConnection(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drops == nil {
		s.drops = map[string]bool{}
	}
	s.drops[path] = true
}

// Stall makes requests to path hang, after they are recorded, until the
// returned release func is called (or the client gives up). Reset keeps stalls.
func (s *Server) Stall(path string) (release func()) {
	ch := make(chan struct{})
	s.mu.Lock()
	s.stalls[path] = ch
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.stalls, path)
			s.mu.Unlock()
			close(ch)
		})
	}
}

// WaitConnected blocks until at least one /events client is attached.
func (s *Server) WaitConnected(ctx context.Context) error {
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		s.mu.Lock()
		n := len(s.conns)
		s.mu.Unlock()
		if n > 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// DropEvents cuts every /events connection; clients may connect again.
func (s *Server) DropEvents() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		delete(s.conns, c)
		go c.CloseNow()
	}
}

// Emit sends ev to every connected /events client, shaped as the real daemon
// sends it. A metadata event goes out as two: will_play with its ContextURI
// (empty for none), then metadata without a context_uri.
func (s *Server) Emit(ev models.PlayerEvent) {
	s.t.Helper()
	if m := ev.Metadata; ev.Type == models.EventTypeMetadata && m != nil {
		s.write(models.EventTypeWillPlay, &models.WillPlayEventData{ContextURI: m.ContextURI, URI: m.URI})
		s.mu.Lock()
		s.loading = false
		s.mu.Unlock()
		var data map[string]any
		raw, err := json.Marshal(m)
		if err == nil {
			err = json.Unmarshal(raw, &data)
		}
		if err != nil {
			s.t.Errorf("fakedaemon: marshal metadata event: %v", err)
			return
		}
		delete(data, "context_uri")
		s.write(ev.Type, data)
		return
	}
	s.write(ev.Type, eventData(ev))
}

func (s *Server) write(typ models.EventType, payload any) {
	s.t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		s.t.Errorf("fakedaemon: marshal %s event: %v", typ, err)
		return
	}
	env := models.EventEnvelope{Type: typ, Data: data}
	s.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(s.conns))
	for c := range s.conns {
		conns = append(conns, c)
	}
	s.mu.Unlock()
	for _, c := range conns {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := wsjson.Write(ctx, c, env); err != nil {
			s.t.Errorf("fakedaemon: emit %s event: %v", typ, err)
		}
		cancel()
	}
}

func eventData(ev models.PlayerEvent) any {
	switch ev.Type {
	case models.EventTypeWillPlay:
		return ev.WillPlay
	case models.EventTypePlaying:
		return ev.Playing
	case models.EventTypePaused:
		return ev.Paused
	case models.EventTypeStopped:
		return ev.Stopped
	case models.EventTypeSeek:
		return ev.Seek
	case models.EventTypeVolume:
		return ev.Volume
	case models.EventTypeRepeatContext, models.EventTypeRepeatTrack:
		return ev.Repeat
	case models.EventTypePlaybackError:
		return ev.PlaybackError
	}
	return nil
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/events" {
		s.serveEvents(w, r)
		return
	}

	raw, _ := io.ReadAll(r.Body)
	req := Request{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Raw: raw}
	if len(raw) > 0 {
		var body map[string]any
		if json.Unmarshal(raw, &body) == nil {
			req.Body = body
		}
	}
	s.mu.Lock()
	s.reqs = append(s.reqs, req)
	code, forced := s.status[r.URL.Path]
	if l, set := s.later[r.URL.Path]; set {
		if l.ok > 0 {
			l.ok--
			s.later[r.URL.Path] = l
		} else {
			code, forced = l.code, true
		}
	}
	drop := s.drops[r.URL.Path]
	if s.async && !forced {
		switch r.URL.Path {
		case "/player/play", "/player/next", "/player/prev", "/player/skip_to":
			s.loading = true
		case "/player/seek", "/player/shuffle_context":
			if s.loading {
				s.dropped = append(s.dropped, req)
			}
		}
	}
	stall := s.stalls[r.URL.Path]
	s.mu.Unlock()
	if stall != nil {
		select {
		case <-stall:
		case <-s.done:
		case <-r.Context().Done():
		}
	}
	if drop {
		panic(http.ErrAbortHandler) // net/http closes the connection, quietly
	}
	if forced {
		w.WriteHeader(code)
		return
	}

	switch r.URL.Path {
	case "/":
		writeJSON(w, models.HealthResponse{PlaybackReady: true})
	case "/auth/code":
		w.WriteHeader(http.StatusNoContent)
	case "/player/volume":
		if r.Method == http.MethodGet {
			writeJSON(w, models.VolumeResponse{Value: 50, Max: 100})
		}
	case "/player/play", "/player/playpause", "/player/seek", "/player/next", "/player/prev", "/player/shuffle_context":
	case "/resolver/tracks":
		q := r.URL.Query()
		offset, _ := strconv.Atoi(q.Get("offset"))
		limit, _ := strconv.Atoi(q.Get("limit"))
		s.mu.Lock()
		tracks := append([]models.ResolvedTrack{}, s.tracks...)
		// A playlist set with SetPlaylistTracks lists its tracks in its own order,
		// so that edits show up; the resolved tracks supply the names.
		if held, ok := s.lib.playlistTracks[q.Get("uri")]; ok {
			ordered := []models.ResolvedTrack{}
			for _, u := range held {
				i := slices.IndexFunc(s.tracks, func(t models.ResolvedTrack) bool { return t.URI == u })
				if i < 0 {
					ordered = append(ordered, models.ResolvedTrack{URI: u, Name: u})
				} else {
					ordered = append(ordered, s.tracks[i])
				}
			}
			tracks = ordered
		}
		s.mu.Unlock()
		total := len(tracks)
		tracks = tracks[min(max(offset, 0), total):]
		hasNext := limit > 0 && limit < len(tracks)
		if hasNext {
			tracks = tracks[:limit]
		}
		writeJSON(w, models.ResolveTracksResponse{URI: q.Get("uri"), Offset: offset, Limit: limit, Total: total, HasNext: hasNext, Tracks: tracks})
	default:
		if !s.serveLibrary(w, r, raw) {
			http.NotFound(w, r)
		}
	}
}

func (s *Server) serveEvents(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ctx := conn.CloseRead(context.Background())
	s.mu.Lock()
	s.conns[conn] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()
	select {
	case <-ctx.Done():
		conn.CloseNow()
	case <-s.done:
		conn.Close(websocket.StatusGoingAway, "fake daemon closed")
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
