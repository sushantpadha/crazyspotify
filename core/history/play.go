package history

import (
	"slices"
	"strconv"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// Key identifies one play in the log. It is built from persisted fields, so it
// survives a restart and does not move when newer plays arrive.
func (e Entry) Key() string {
	return strconv.FormatInt(e.PlayedAt.UnixNano(), 10) + " " + e.URI
}

// makeKeyUnique nudges a new entry whose key is already taken, which takes a
// system clock set back onto an earlier play. Callers may rely on unique keys.
func (t *Tracker) makeKeyUnique(e *Entry) {
	for slices.ContainsFunc(t.entries, func(old Entry) bool { return old.Key() == e.Key() }) {
		e.PlayedAt = e.PlayedAt.Add(time.Nanosecond)
	}
}

// Entries returns a copy of every play, newest first, repeats included.
func (t *Tracker) Entries() []Entry {
	out := slices.Clone(t.entries)
	for i := range out {
		out[i].Artists = slices.Clone(out[i].Artists)
	}
	return out
}

// Play is the current play-through, recorded or not.
type Play struct {
	Seq        int // differs for every play-through, also of the same track
	URI        string
	Name       string
	Duration   time.Duration // 0 when unknown
	ContextURI string        // as reported, stations included
	Auto       bool
	Listened   time.Duration // playing time, not position
}

// Listened returns the current play and its playing time up to now, or false
// when no track has been loaded. It works with recording turned off and does
// not change the tracker.
func (t *Tracker) Listened() (Play, bool) {
	m := t.cur
	if m == nil {
		return Play{}, false
	}
	listened := t.listened
	if t.playing {
		listened += t.now().Sub(t.since)
	}
	return Play{
		Seq:        t.seq,
		URI:        m.URI,
		Name:       m.Name,
		Duration:   time.Duration(m.Duration) * time.Millisecond,
		ContextURI: m.ContextURI,
		Auto:       models.IsAutoplayContext(m.ContextURI),
		Listened:   listened,
	}, true
}
