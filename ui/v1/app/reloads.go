package app

import (
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

// One rule for a playlist's songs loading around J and K moves. While a move of
// the playlist is queued, in flight or held for a page edge, a reload is not
// applied: it may hold the old order. The playlist is then owed a reload, paid
// once no move of it is pending. A page the user asked for is shown anyway and
// owed the same.

type songReloads struct {
	owed map[string]bool
	// finished counts the moves of a playlist that were answered or dropped. A
	// load stamped with an older count was sent before one of them.
	finished map[string]int
}

func (f *editFeature) pending(m *Model, playlist string) bool {
	return m.edge != nil && m.edge.playlist == playlist || slices.Contains(f.moves.Playlists(), playlist)
}

func (f *editFeature) owe(playlist string) {
	if f.reloads.owed == nil {
		f.reloads.owed = map[string]bool{}
	}
	f.reloads.owed[playlist] = true
}

// finish records that a move of playlist is over, however it went.
func (f *editFeature) finish(playlist string) {
	if f.reloads.finished == nil {
		f.reloads.finished = map[string]int{}
	}
	f.reloads.finished[playlist]++
	f.owe(playlist)
}

// skip reports whether a page of songs that answered must not be shown.
func (f *editFeature) skip(m *Model, r common.MediaRequest) bool {
	if r.Kind != common.GetPlaylistTracks {
		return false
	}
	pending := f.pending(m, r.EntityURI)
	older := r.Moved != f.reloads.finished[r.EntityURI]
	if r.Refresh {
		// An older one needs nothing more: the lists were reloaded or marked
		// stale when that move finished.
		if pending {
			f.owe(r.EntityURI)
		}
		return pending || older
	}
	if pending || older {
		f.owe(r.EntityURI)
	}
	return false
}

// settle reloads every list owing a reload whose playlist has no move pending.
// It runs after every message.
func (f *editFeature) settle(m *Model) tea.Cmd {
	var cmds []tea.Cmd
	for _, uri := range slices.Sorted(maps.Keys(f.reloads.owed)) {
		if !f.pending(m, uri) {
			delete(f.reloads.owed, uri)
			cmds = append(cmds, f.refetchSongs(m, uri))
		}
	}
	return tea.Batch(cmds...)
}

// editing is the feature that holds the move queue.
func (m *Model) editing() *editFeature {
	for _, f := range m.features {
		if e, ok := f.(*editFeature); ok {
			return e
		}
	}
	return nil
}
