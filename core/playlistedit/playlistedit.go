// Package playlistedit decides what the playlist editing keys (c e x J K D)
// may do and queues the reorder requests. It knows nothing of the UI: the app
// describes the selected row, this package answers with a verdict.
package playlistedit

import (
	"strings"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

type Action int

const (
	Create Action = iota
	Rename
	RemoveSong
	MoveSong
	Delete
)

// Playlist is one entry of the daemon's library listing.
type Playlist struct {
	URI, Name string
	CanEdit   bool // owned or collaborative, as the daemon judges it
	Owned     bool // deleting removes it for good; otherwise it is an unfollow
}

// Library maps a playlist URI to its listing entry.
type Library map[string]Playlist

func NewLibrary(items []models.LibraryPlaylist) Library {
	lib := make(Library, len(items))
	for _, it := range items {
		// ponytail: a collaborative playlist of mine counts as someone else's,
		// so D says "Unfollow" for it; the listing has no current user to compare.
		lib[it.URI] = Playlist{URI: it.URI, Name: it.Name, CanEdit: it.CanEdit, Owned: it.CanEdit && !it.Collaborative}
	}
	return lib
}

// Selection is what the key was pressed on.
type Selection struct {
	Playlist string // URI of the selected playlist row, or of the playlist whose songs are listed
	Name     string // display name as shown in the UI, used when the library has none
	Song     bool   // the row is a song of Playlist (else it is a playlist row, or nothing relevant)
}

// Verdict says whether to go ahead. When Go is false, Notice (if any) is shown.
type Verdict struct {
	Go     bool
	Notice string
	Target Playlist // the playlist the action applies to (Name filled from the UI if unknown)
}

// Check decides one action. Keys that mean nothing here (Liked Songs, albums,
// a song key on a playlist row) get an empty verdict: no request, no message.
func Check(a Action, sel Selection, lib Library) Verdict {
	if a == Create {
		return Verdict{Go: true}
	}
	if sel.Playlist == "" {
		return Verdict{}
	}
	if (a == RemoveSong || a == MoveSong) && !sel.Song {
		return Verdict{}
	}
	p, known := lib[sel.Playlist]
	if !known {
		p = Playlist{URI: sel.Playlist, Name: sel.Name}
	}
	if p.Name == "" {
		p.Name = sel.Name
	}
	switch {
	case a == Delete && known:
		return Verdict{Go: true, Target: p}
	case a == Delete:
		return Verdict{Notice: "Not in your library: " + p.Name}
	case !p.CanEdit:
		return Verdict{Notice: "Can't edit " + p.Name}
	}
	return Verdict{Go: true, Target: p}
}

// DeletePrompt is the y/n question for D.
func DeletePrompt(p Playlist) string {
	if p.Owned {
		return "Delete " + p.Name + "?"
	}
	return "Unfollow " + p.Name + "?"
}

// CleanName trims a typed playlist name; ok is false for an empty one.
func CleanName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	return s, s != ""
}

// Move is one reorder request: the song at From moves to To.
type Move struct {
	Playlist, URI string
	From, To      int
}

// MoveQueue keeps reorder requests in order so they are sent one after
// another, never in parallel.
type MoveQueue struct {
	pending []Move
	busy    bool
}

// Add queues m. It returns true when nothing was in flight: the caller then
// sends Head() and calls Done with the outcome.
func (q *MoveQueue) Add(m Move) (start bool) {
	q.pending = append(q.pending, m)
	if q.busy {
		return false
	}
	q.busy = true
	return true
}

// Busy reports whether a move is in flight or waiting.
func (q *MoveQueue) Busy() bool { return q.busy }

// Playlists is the playlist of each move in flight or waiting.
func (q *MoveQueue) Playlists() []string {
	out := make([]string, len(q.pending))
	for i, m := range q.pending {
		out[i] = m.Playlist
	}
	return out
}

// Head is the request to send now.
func (q *MoveQueue) Head() Move { return q.pending[0] }

// Done records the outcome of Head. It returns the next request to send, or
// more=false when the queue is empty or (on failure) has been dropped.
func (q *MoveQueue) Done(ok bool) (next Move, more bool) {
	if ok && len(q.pending) > 1 {
		q.pending = q.pending[1:]
		return q.pending[0], true
	}
	q.pending, q.busy = nil, false
	return Move{}, false
}
