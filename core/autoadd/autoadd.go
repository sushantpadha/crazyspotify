// Package autoadd decides which autoplayed songs go to a playlist and what to
// tell the user. It does no I/O and has no clock: the app feeds it plays and
// sends the adds it asks for.
package autoadd

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/sushantpadha/crazyspotify/core/history"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
)

const (
	unknownLength = 30 * time.Second // threshold when the duration is unknown
	failLimit     = 3                // failures in a row before the user is told
)

type song struct{ uri, name string }

// Job is one add to send, checking the playlist first.
type Job struct {
	URI     string // the playlist
	Songs   []string
	session int
	songs   []song
}

// State is off until Start. The zero value is ready to use.
type State struct {
	on        bool
	uri, name string // the target playlist
	session   int    // bumped by Start; tells a late result from a current one
	lastSeq   int    // the play-through already counted
	pending   []song
	ready     bool // a song qualified since the last send
	sending   *Job // one add at a time, across sessions
	fails     int
}

// Start turns auto-add on for the playlist.
func (s *State) Start(uri, name string) {
	*s = State{on: true, uri: uri, name: name, session: s.session + 1, sending: s.sending}
}

// Stop turns it off and forgets the songs not yet added.
func (s *State) Stop() {
	s.on, s.ready, s.pending = false, false, nil
}

// On reports whether auto-add is on.
func (s *State) On() bool { return s.on }

// Target is the playlist songs go to.
func (s *State) Target() (uri, name string) { return s.uri, s.name }

// Rename follows a rename of the target.
func (s *State) Rename(name string) { s.name = name }

// Observe queues the play's song once half of an autoplayed play-through has
// been heard.
func (s *State) Observe(p history.Play) {
	threshold := p.Duration / 2
	if threshold <= 0 {
		threshold = unknownLength
	}
	if !s.on || !p.Auto || p.Seq == s.lastSeq || p.Listened < threshold {
		return
	}
	s.lastSeq = p.Seq
	is := func(x song) bool { return x.uri == p.URI }
	if s.sending != nil && s.sending.session == s.session && slices.ContainsFunc(s.sending.songs, is) {
		return
	}
	if !slices.ContainsFunc(s.pending, is) {
		s.pending = append(s.pending, song{p.URI, p.Name})
	}
	s.ready = true // also retries a song that failed and is heard again
}

// Next returns the add to send now, if any. Failed songs wait here until
// another one qualifies.
func (s *State) Next() (Job, bool) {
	if !s.on || !s.ready || s.sending != nil {
		return Job{}, false
	}
	j := Job{URI: s.uri, session: s.session, songs: s.pending}
	for _, x := range j.songs {
		j.Songs = append(j.Songs, x.uri)
	}
	s.pending, s.ready, s.sending = nil, false, &j
	return j, true
}

// Done takes the result of a job and returns the notice to show, "" for none.
// It may turn auto-add off. A job of an earlier session changes nothing else.
func (s *State) Done(j Job, res playedrun.Result) string {
	s.sending = nil
	if !s.on || j.session != s.session {
		return ""
	}
	if res.Err != nil {
		var status interface{ HTTPStatus() int }
		if errors.As(res.Err, &status) && (status.HTTPStatus() == http.StatusForbidden || status.HTTPStatus() == http.StatusNotFound) {
			s.Stop()
			return fmt.Sprintf("Can't add to %s, auto-add off", s.name)
		}
		// keep them, oldest first, without the ones queued again meanwhile
		kept := slices.Clone(j.songs)
		for _, x := range s.pending {
			if !slices.ContainsFunc(kept, func(k song) bool { return k.uri == x.uri }) {
				kept = append(kept, x)
			}
		}
		s.pending = kept
		if s.fails++; s.fails == failLimit {
			return fmt.Sprintf("Auto-add to %s is failing, will keep trying", s.name)
		}
		return ""
	}
	s.fails = 0
	switch len(res.Sent) {
	case 0: // already there
		return ""
	case 1:
		i := slices.IndexFunc(j.songs, func(x song) bool { return x.uri == res.Sent[0] })
		if i < 0 {
			return ""
		}
		return fmt.Sprintf("Added %s to %s", j.songs[i].name, s.name)
	}
	return fmt.Sprintf("Added %d songs to %s", len(res.Sent), s.name)
}
