package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/history"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

func newSim(t *testing.T) *sim {
	c := newCatalog()
	d := fakedaemon.New(t)
	seedDaemon(d, c)
	return &sim{d: d, c: c}
}

func (s *sim) press(path string) { s.handle(fakedaemon.Request{Path: path}) }

const firstPlaylist = "spotify:playlist:pl01"

// startLast plays the playlist from its last song.
func startLast(s *sim) []*track {
	tracks := s.c.Playlists[0].Tracks
	s.start(firstPlaylist, tracks[len(tracks)-1].URI, false)
	return tracks
}

func TestAutoplayStartsWhenAContextEnds(t *testing.T) {
	for name, end := range map[string]func(*sim){
		"song ends": (*sim).ended,
		"next":      func(s *sim) { s.press("/player/next") },
	} {
		t.Run(name, func(t *testing.T) {
			s := newSim(t)
			played := startLast(s)
			end(s)
			if !models.IsAutoplayContext(s.ctxURI) || slices.Contains(played, s.cur) {
				t.Fatalf("context %q, song %q, want autoplay of another song", s.ctxURI, s.cur.Name)
			}
			// Half of the first one has to be reachable by waiting (qa scenario 16).
			if s.cur.DurMs > 150_000 {
				t.Fatalf("first autoplayed song %q lasts %d ms", s.cur.Name, s.cur.DurMs)
			}
			if len(s.composed()) == 0 {
				t.Fatal("nothing upcoming for the queue overlay")
			}
			// The same again from another run: the order is fixed.
			other := newSim(t)
			startLast(other)
			end(other)
			if other.cur.URI != s.cur.URI || other.list[1].URI != s.list[1].URI {
				t.Fatalf("order differs: %q, %q", other.cur.Name, s.cur.Name)
			}
			// It goes on when that list ends too.
			station := s.ctxURI
			for range len(s.list) + 1 {
				end(s)
			}
			if s.ctxURI != station || !s.playing {
				t.Fatalf("context %q after the autoplay list, want %q", s.ctxURI, station)
			}
		})
	}
}

func TestASingleTrackIsFollowedByAutoplay(t *testing.T) {
	s := newSim(t)
	one := s.c.Tracks[1]
	s.start(one.URI, "", false)
	s.ended()
	if !models.IsAutoplayContext(s.ctxURI) || s.cur == one {
		t.Fatalf("context %q, song %q", s.ctxURI, s.cur.Name)
	}
	first := s.cur
	s.press("/player/next")
	s.press("/player/prev")
	if s.cur != first {
		t.Fatalf("prev went to %q, want %q", s.cur.Name, first.Name)
	}
	s.press("/player/prev") // at the start of the list it restarts the song
	if s.cur != first {
		t.Fatalf("prev left the autoplay list: %q", s.cur.Name)
	}
}

func TestRepeatContextLoops(t *testing.T) {
	s := newSim(t)
	s.d.SetPlayerStatus(models.Status{RepeatContext: true})
	played := startLast(s)
	s.ended()
	if s.ctxURI != firstPlaylist || s.cur != played[0] {
		t.Fatalf("context %q, song %q, want the playlist from the top", s.ctxURI, s.cur.Name)
	}
}

func TestRepeatTrackReplaysAtTheEndOnly(t *testing.T) {
	s := newSim(t)
	s.d.SetPlayerStatus(models.Status{RepeatTrack: true})
	played := startLast(s)
	s.base, s.since = 100, time.Now()
	s.ended()
	if s.cur != played[len(played)-1] || s.base != 0 {
		t.Fatalf("song %q at %d, want the same song again", s.cur.Name, s.base)
	}
	s.press("/player/next")
	if s.cur == played[len(played)-1] {
		t.Fatal("next did not move on")
	}
}

func TestSeededHistoryHasAnAutoplayedRun(t *testing.T) {
	t.Setenv("CRAZYSPOTIFY_STATE_DIR", t.TempDir())
	seedHistory(newCatalog())
	tr, err := history.New(true, 500, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	log := tr.Entries()
	first := slices.IndexFunc(log, func(e history.Entry) bool { return e.Auto })
	if first < 0 {
		t.Fatal("no autoplayed plays")
	}
	seen, repeated, n := map[string]bool{}, false, 0
	for _, e := range log[first:] {
		if !e.Auto {
			break
		}
		repeated = repeated || seen[e.URI]
		seen[e.URI], n = true, n+1
	}
	auto := len(slices.DeleteFunc(slices.Clone(log), func(e history.Entry) bool { return !e.Auto }))
	if n < 4 || n != auto || !repeated {
		t.Fatalf("run of %d (of %d autoplayed), repeated %v", n, auto, repeated)
	}
	if !slices.IsSortedFunc(log, func(a, b history.Entry) int { return b.PlayedAt.Compare(a.PlayedAt) }) {
		t.Fatal("history is not newest first")
	}
}

// A playlist made in the app has to show up, list its songs and play.
func TestNewPlaylistWorksInTheDemo(t *testing.T) {
	s := newSim(t)
	const uri = "spotify:playlist:new1"
	s.d.SetPlaylists([]models.LibraryPlaylist{{URI: uri, Name: "Good Run"}})
	s.d.SetPlaylistTracks(uri, s.c.Tracks[2].URI, s.c.Tracks[3].URI)

	listed := webPlaylists(s.d)
	if len(listed) != 1 || listed[0]["id"] != "new1" || listed[0]["name"] != "Good Run" {
		t.Fatalf("web listing = %v", listed)
	}

	rec := httptest.NewRecorder()
	daemonFront(s.d, s.c).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/resolver/tracks?limit=50&uri="+uri, nil))
	var resp models.ResolveTracksResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Tracks) != 2 || resp.Tracks[0].Name != s.c.Tracks[2].Name {
		t.Fatalf("tracks = %+v", resp.Tracks)
	}

	s.start(uri, s.c.Tracks[3].URI, false)
	if s.ctxURI != uri || s.cur != s.c.Tracks[3] {
		t.Fatalf("playing %q from %q", s.cur.Name, s.ctxURI)
	}
}
