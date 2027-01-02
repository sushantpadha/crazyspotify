package main

import (
	"slices"
	"strings"
	"time"

	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// autoplayFirst is a 150 s song, so half of it is soon heard.
const autoplayFirst = 40

// sim is a tiny stand-in for the daemon's player: it watches the requests the
// app sends to the fake daemon and answers with the events a real one would.
type sim struct {
	d    *fakedaemon.Server
	c    *catalog
	seen int

	ctxURI  string
	list    []*track // the playing context
	idx     int
	userQ   []*track
	cur     *track
	playing bool
	base    int       // position in ms when since was set
	since   time.Time // start of the current playing stretch
}

func (s *sim) pos() int {
	if !s.playing {
		return s.base
	}
	return s.base + int(time.Since(s.since).Milliseconds())
}

func (s *sim) run() {
	for range time.Tick(40 * time.Millisecond) {
		reqs := s.d.Requests()
		for _, r := range reqs[s.seen:] {
			s.handle(r)
		}
		s.seen = len(reqs)
		if s.playing && s.cur != nil && s.pos() >= s.cur.DurMs {
			s.ended()
		}
		s.publishQueue()
	}
}

func (s *sim) handle(r fakedaemon.Request) {
	str := func(k string) string { v, _ := r.Body[k].(string); return v }
	num := func(k string) int { v, _ := r.Body[k].(float64); return int(v) }
	switch r.Path {
	case "/player/play":
		s.start(str("uri"), str("skip_to_uri"), r.Body["paused"] == true)
	case "/player/playpause":
		if s.cur == nil {
			return
		}
		s.base = s.pos()
		s.since = time.Now()
		s.playing = !s.playing
		s.emitState()
	case "/player/next":
		s.next()
	case "/player/prev":
		if s.pos() > 3000 || s.idx == 0 {
			s.seek(0)
		} else {
			s.idx--
			s.play(s.list[s.idx], true)
		}
	case "/player/seek":
		to := num("position")
		if r.Body["relative"] == true {
			to += s.pos()
		}
		s.seek(to)
	case "/player/add_to_queue":
		if t := s.c.ByURI[str("uri")]; t != nil {
			s.userQ = append(s.userQ, t)
		}
	case "/player/queue/remove":
		if i := num("index"); i < len(s.userQ) {
			s.userQ = slices.Delete(s.userQ, i, i+1)
		}
	case "/player/skip_to":
		i := num("index")
		q := s.composed()
		if i >= len(q) {
			return
		}
		t := q[i]
		if i < len(s.userQ) {
			s.userQ = s.userQ[i+1:]
		} else {
			s.idx = slices.Index(s.list, t) // the queue stays and plays next
		}
		s.play(t, false)
	}
}

// start resolves a play request: a context uri plus a track to skip to, or one track.
func (s *sim) start(uri, skipTo string, paused bool) {
	s.ctxURI, s.list = uri, nil
	switch {
	case strings.HasPrefix(uri, "spotify:playlist:"):
		// the daemon's copy, which has the edits made through the app
		s.list = s.c.tracks(s.d.PlaylistTracks(uri))
	case strings.HasPrefix(uri, "spotify:album:"):
		for _, a := range s.c.Albums {
			if "spotify:album:"+a.ID == uri {
				s.list = a.Tracks
			}
		}
	case strings.HasPrefix(uri, "spotify:artist:"):
		for _, t := range s.c.Tracks {
			if "spotify:artist:"+t.artistID == uri {
				s.list = append(s.list, t)
			}
		}
	default:
		if t := s.c.ByURI[uri]; t != nil {
			s.list, s.ctxURI = []*track{t}, ""
		}
	}
	if len(s.list) == 0 {
		return
	}
	s.idx = 0
	if i := slices.IndexFunc(s.list, func(t *track) bool { return t.URI == skipTo }); i >= 0 {
		s.idx = i
	}
	s.cur = s.list[s.idx]
	s.base, s.since, s.playing = 0, time.Now(), !paused
	s.emitTrack()
	s.emitState()
}

func (s *sim) next() {
	if len(s.userQ) > 0 {
		t := s.userQ[0]
		s.userQ = s.userQ[1:]
		s.play(t, false)
		return
	}
	switch {
	case len(s.list) == 0:
		return
	case s.idx+1 < len(s.list):
		s.idx++
	case s.d.PlayerStatus().RepeatContext || models.IsAutoplayContext(s.ctxURI):
		s.idx = 0
	default:
		s.autoplay()
	}
	s.play(s.list[s.idx], false)
}

// ended is the song running out, as opposed to the next key.
func (s *sim) ended() {
	if s.d.PlayerStatus().RepeatTrack {
		s.play(s.cur, false)
		return
	}
	s.next()
}

// autoplay replaces a context that ran out with a station of the other songs.
// The order is fixed: every seventh song of the catalog, from a short one.
func (s *sim) autoplay() {
	from := s.ctxURI
	if from == "" {
		from = s.cur.URI
	}
	var list []*track
	for i := range s.c.Tracks {
		if t := s.c.Tracks[(autoplayFirst+i*7)%len(s.c.Tracks)]; !slices.Contains(s.list, t) {
			list = append(list, t)
		}
	}
	s.ctxURI, s.list, s.idx = "spotify:station:"+strings.TrimPrefix(from, "spotify:"), list, 0
}

func (s *sim) play(t *track, _ bool) {
	s.cur, s.base, s.since, s.playing = t, 0, time.Now(), true
	s.emitTrack()
	s.emitState()
}

func (s *sim) seek(ms int) {
	s.base, s.since = max(ms, 0), time.Now()
	s.d.Emit(models.PlayerEvent{Type: models.EventTypeSeek, Seek: &models.SeekEventData{
		ContextURI: s.ctxURI, URI: s.cur.URI, Position: s.base, Duration: s.cur.DurMs}})
}

func (s *sim) emitTrack() {
	t := s.cur
	cover := coverScheme + t.albumID
	s.d.Emit(models.PlayerEvent{Type: models.EventTypeMetadata, Metadata: &models.MetadataEventData{
		ContextURI: s.ctxURI, URI: t.URI, Name: t.Name, ArtistNames: []string{t.Artist}, AlbumName: t.Album, Duration: t.DurMs, AlbumCoverURL: &cover}})
}

func (s *sim) emitState() {
	if s.playing {
		s.d.Emit(models.PlayerEvent{Type: models.EventTypePlaying, Playing: &models.PlayingEventData{ContextURI: s.ctxURI, URI: s.cur.URI, Resume: true}})
	} else {
		s.d.Emit(models.PlayerEvent{Type: models.EventTypePaused, Paused: &models.PausedEventData{ContextURI: s.ctxURI, URI: s.cur.URI}})
	}
}

// composed is the upcoming list in play order: queued tracks, then the rest of the context.
func (s *sim) composed() []*track {
	q := slices.Clone(s.userQ)
	if s.cur != nil && len(s.list) > 0 {
		for i := 1; i <= 20 && s.idx+i < len(s.list); i++ {
			q = append(q, s.list[s.idx+i])
		}
	}
	return q
}

func (s *sim) publishQueue() {
	var out []models.QueueTrack
	for i, t := range s.composed() {
		prov := models.QueueProviderContext
		if i < len(s.userQ) {
			prov = models.QueueProviderQueue
		}
		out = append(out, models.QueueTrack{URI: t.URI, Name: t.Name, Artists: []string{t.Artist}, Provider: prov})
	}
	s.d.SetQueue(out)
}
