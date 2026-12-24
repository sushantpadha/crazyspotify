package fakedaemon

// State and endpoints for lane C: /status, repeat, queue, output and /library/*.
// Everything is served from memory; set it up with the Set* methods, read what
// the app changed with the plain getters, and assert on Requests() as usual.

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// maxPlaylistLimit is the largest page GET /library/playlists accepts.
const maxPlaylistLimit = 500

type libState struct {
	status         models.Status
	queue          []models.QueueTrack
	liked          map[string]bool
	playlists      []models.LibraryPlaylist
	playlistTracks map[string][]string
	output         string
	created        int // playlists made through /create, for their URIs
}

// SetPlayerStatus sets what GET /status returns. (SetStatus forces an HTTP status code.)
func (s *Server) SetPlayerStatus(st models.Status) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lib.status = st
}

// PlayerStatus is the current /status state, including repeat changes made through the API.
func (s *Server) PlayerStatus() models.Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lib.status
}

// SetQueue sets the full GET /player/queue list, in play order: tracks with
// Provider "queue" first, then "context" ones.
func (s *Server) SetQueue(tracks []models.QueueTrack) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lib.queue = slices.Clone(tracks)
}

// Queue is the current queue list (add_to_queue, remove and skip_to change it).
func (s *Server) Queue() []models.QueueTrack {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lib.queue)
}

// SetLiked replaces the set of liked track URIs.
func (s *Server) SetLiked(uris ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lib.liked = map[string]bool{}
	for _, u := range uris {
		s.lib.liked[u] = true
	}
}

func (s *Server) IsLiked(uri string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lib.liked[uri]
}

// SetPlaylists sets what GET /library/playlists lists.
func (s *Server) SetPlaylists(playlists []models.LibraryPlaylist) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lib.playlists = slices.Clone(playlists)
}

// SetPlaylistTracks sets the track URIs a playlist holds, as seen by /contains.
func (s *Server) SetPlaylistTracks(playlistURI string, trackURIs ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lib.playlistTracks == nil {
		s.lib.playlistTracks = map[string][]string{}
	}
	s.lib.playlistTracks[playlistURI] = slices.Clone(trackURIs)
}

// PlaylistTracks is what the playlist holds now (add_tracks appends to it).
func (s *Server) PlaylistTracks(playlistURI string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lib.playlistTracks[playlistURI])
}

// Output is the device last set through POST /player/output ("" = default).
func (s *Server) Output() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lib.output
}

// serveLibrary answers the lane C endpoints; false means the path is not one of them.
func (s *Server) serveLibrary(w http.ResponseWriter, r *http.Request, raw []byte) bool {
	q := r.URL.Query()
	s.mu.Lock()
	defer s.mu.Unlock()
	st := &s.lib.status
	switch {
	case r.URL.Path == "/status" && r.Method == http.MethodGet:
		writeJSON(w, st)
	case r.URL.Path == "/player/repeat_context":
		var b models.RepeatContextRequest
		st.RepeatContext = decode(w, raw, &b) && b.RepeatContext
	case r.URL.Path == "/player/repeat_track":
		var b models.RepeatTrackRequest
		st.RepeatTrack = decode(w, raw, &b) && b.RepeatTrack
	case r.URL.Path == "/player/output":
		var b models.OutputRequest
		if decode(w, raw, &b) {
			s.lib.output = b.Device
		}
	case r.URL.Path == "/player/add_to_queue":
		var b models.AddToQueueRequest
		if !decode(w, raw, &b) {
			return true
		}
		if b.URI == "" {
			w.WriteHeader(http.StatusBadRequest)
			return true
		}
		at := slices.IndexFunc(s.lib.queue, func(t models.QueueTrack) bool { return t.Provider != models.QueueProviderQueue })
		if at < 0 {
			at = len(s.lib.queue)
		}
		item := models.QueueTrack{URI: b.URI, Name: b.URI, Provider: models.QueueProviderQueue}
		s.lib.queue = slices.Insert(s.lib.queue, at, item)
	case r.URL.Path == "/player/queue" && r.Method == http.MethodGet:
		limit, err := strconv.Atoi(q.Get("limit"))
		if err != nil {
			limit = 20
		}
		out := models.QueueResponse{Tracks: []models.QueueTrack{}}
		ctx := 0
		for _, t := range s.lib.queue {
			if t.Provider == models.QueueProviderContext {
				if ctx++; ctx > limit {
					break
				}
			}
			out.Tracks = append(out.Tracks, t)
		}
		writeJSON(w, out)
	case r.URL.Path == "/player/queue/remove":
		var b models.QueueItemRequest
		if !decode(w, raw, &b) {
			return true
		}
		if !s.queueItemMatches(b) || s.lib.queue[b.Index].Provider != models.QueueProviderQueue {
			w.WriteHeader(http.StatusConflict)
			return true
		}
		s.lib.queue = slices.Delete(s.lib.queue, b.Index, b.Index+1)
	case r.URL.Path == "/player/skip_to":
		var b models.QueueItemRequest
		if !decode(w, raw, &b) {
			return true
		}
		if !s.queueItemMatches(b) {
			w.WriteHeader(http.StatusConflict)
			return true
		}
		// The target starts playing and leaves the list. Jumping to a queued
		// track drops the queued ones before it. Jumping to a context track
		// skips the context tracks before it and keeps the queue.
		if s.lib.queue[b.Index].Provider == models.QueueProviderQueue {
			s.lib.queue = slices.Delete(s.lib.queue, 0, b.Index+1)
		} else {
			kept := slices.DeleteFunc(slices.Clone(s.lib.queue[:b.Index]), func(t models.QueueTrack) bool {
				return t.Provider != models.QueueProviderQueue
			})
			s.lib.queue = append(kept, s.lib.queue[b.Index+1:]...)
		}
	case r.URL.Path == "/library/liked" && r.Method == http.MethodGet:
		out := models.LikedStates{Items: []models.LikedState{}}
		for _, u := range splitURIs(q.Get("uris")) {
			out.Items = append(out.Items, models.LikedState{URI: u, Liked: s.lib.liked[u]})
		}
		writeJSON(w, out)
	case r.URL.Path == "/library/liked":
		var b models.SetLikedRequest
		if !decode(w, raw, &b) {
			return true
		}
		if s.lib.liked == nil {
			s.lib.liked = map[string]bool{}
		}
		for _, u := range b.URIs {
			if b.Liked {
				s.lib.liked[u] = true
			} else {
				delete(s.lib.liked, u)
			}
		}
	case r.URL.Path == "/library/playlists":
		offset, _ := strconv.Atoi(q.Get("offset"))
		limit, err := strconv.Atoi(q.Get("limit"))
		if err != nil {
			limit = 50
		}
		if limit > maxPlaylistLimit { // as the real daemon does
			w.WriteHeader(http.StatusBadRequest)
			return true
		}
		offset = min(max(offset, 0), len(s.lib.playlists))
		items := s.lib.playlists[offset:min(offset+limit, len(s.lib.playlists))]
		writeJSON(w, models.LibraryPlaylists{Total: len(s.lib.playlists), Offset: offset, Limit: limit, Items: slices.Clone(items)})
	case r.URL.Path == "/library/playlists/add_tracks":
		var b models.PlaylistAddTracksRequest
		if !decode(w, raw, &b) {
			return true
		}
		if s.lib.playlistTracks == nil {
			s.lib.playlistTracks = map[string][]string{}
		}
		s.lib.playlistTracks[b.PlaylistURI] = append(s.lib.playlistTracks[b.PlaylistURI], b.URIs...)
	case r.URL.Path == "/library/playlists/contains":
		held := s.lib.playlistTracks[q.Get("playlist_uri")]
		out := models.PlaylistContains{Items: []models.PlaylistContainsState{}}
		for _, u := range splitURIs(q.Get("uris")) {
			out.Items = append(out.Items, models.PlaylistContainsState{URI: u, Contained: slices.Contains(held, u)})
		}
		writeJSON(w, out)
	case r.URL.Path == "/library/playlists/create":
		var b models.PlaylistCreateRequest
		if !decode(w, raw, &b) {
			return true
		}
		if strings.TrimSpace(b.Name) == "" {
			w.WriteHeader(http.StatusBadRequest)
			return true
		}
		s.lib.created++
		uri := "spotify:playlist:new" + strconv.Itoa(s.lib.created)
		s.lib.playlists = slices.Insert(s.lib.playlists, 0, models.LibraryPlaylist{URI: uri, Name: b.Name, CanEdit: true})
		writeJSON(w, models.PlaylistCreated{URI: uri})
	case r.URL.Path == "/library/playlists/rename":
		var b models.PlaylistRenameRequest
		if !decode(w, raw, &b) {
			return true
		}
		i := s.playlistIndex(b.PlaylistURI)
		switch {
		case strings.TrimSpace(b.Name) == "":
			w.WriteHeader(http.StatusBadRequest)
		case i < 0:
			w.WriteHeader(http.StatusNotFound)
		case !s.lib.playlists[i].CanEdit:
			w.WriteHeader(http.StatusForbidden)
		default:
			s.lib.playlists[i].Name = b.Name
			writeJSON(w, nil)
		}
	case r.URL.Path == "/library/playlists/remove":
		var b models.PlaylistRemoveRequest
		if !decode(w, raw, &b) {
			return true
		}
		if i := s.playlistIndex(b.PlaylistURI); i >= 0 {
			s.lib.playlists = slices.Delete(s.lib.playlists, i, i+1)
			delete(s.lib.playlistTracks, b.PlaylistURI)
		}
		writeJSON(w, nil)
	case r.URL.Path == "/library/playlists/remove_track":
		var b models.PlaylistRemoveTrackRequest
		if !decode(w, raw, &b) {
			return true
		}
		held := s.lib.playlistTracks[b.PlaylistURI]
		if b.Position < 0 || b.Position >= len(held) || held[b.Position] != b.URI {
			w.WriteHeader(http.StatusConflict)
			return true
		}
		s.lib.playlistTracks[b.PlaylistURI] = slices.Delete(held, b.Position, b.Position+1)
	case r.URL.Path == "/library/playlists/move_track":
		var b models.PlaylistMoveTrackRequest
		if !decode(w, raw, &b) {
			return true
		}
		held := s.lib.playlistTracks[b.PlaylistURI]
		if b.From < 0 || b.From >= len(held) || held[b.From] != b.URI || b.To < 0 || b.To >= len(held) {
			w.WriteHeader(http.StatusConflict)
			return true
		}
		held = slices.Delete(held, b.From, b.From+1)
		s.lib.playlistTracks[b.PlaylistURI] = slices.Insert(held, b.To, b.URI)
	default:
		return false
	}
	return true
}

// playlistIndex is the index of the playlist in the library list, -1 if absent.
func (s *Server) playlistIndex(uri string) int {
	return slices.IndexFunc(s.lib.playlists, func(p models.LibraryPlaylist) bool { return p.URI == uri })
}

// Playlists is the library list as the app changed it.
func (s *Server) Playlists() []models.LibraryPlaylist {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lib.playlists)
}

func (s *Server) queueItemMatches(b models.QueueItemRequest) bool {
	return b.Index >= 0 && b.Index < len(s.lib.queue) && s.lib.queue[b.Index].URI == b.URI
}

func splitURIs(list string) []string {
	if list == "" {
		return nil
	}
	return strings.Split(list, ",")
}

// decode reads a JSON body into v; it answers 400 and returns false on bad JSON.
func decode(w http.ResponseWriter, raw []byte, v any) bool {
	if err := json.Unmarshal(raw, v); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}
