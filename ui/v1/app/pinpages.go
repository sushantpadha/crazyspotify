package app

import (
	"context"
	"math"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/mediacenter"
)

// The pinned column holds the first tracks of the pin and takes the next page
// when the cursor nears the end. A reload fetches as many rows as it holds, so
// that the cursor stays.

const (
	pinPageSize = 100
	pinNearEnd  = 20 // rows left under the cursor that ask for the next page
)

// pinPages is what the pinned column holds and what is on its way.
type pinPages struct {
	uri    string
	loaded int  // playlist positions the rows cover
	whole  bool // they reach the end of the playlist
	busy   bool // a load is in flight
	stale  bool // a reload failed: the rows are too old to append to
	gen    int  // the latest load; an older one's answer is dropped
}

type pinnedLoadedMsg struct {
	uri      string
	gen      int
	tail     bool // entities follow the rows shown rather than replace them
	entities []common.Entity
	end      int
	whole    bool
	err      error
}

// loadPinnedCmd reloads the rows the column holds, or the first page of a new
// pin. A column holding the whole playlist takes all of it again, so that
// added songs show at the end.
func loadPinnedCmd(m *Model, uri string) tea.Cmd {
	s := &m.pinPages
	if s.uri != uri {
		*s = pinPages{uri: uri, gen: s.gen}
	}
	to := max(s.loaded, 1)
	if s.whole {
		to = math.MaxInt
	}
	return s.fetch(m.player, false, 0, to)
}

// fetch asks for the pages from position from until to or the last one.
func (s *pinPages) fetch(p *player.Player, tail bool, from, to int) tea.Cmd {
	s.gen++
	s.busy = true
	msg := pinnedLoadedMsg{uri: s.uri, gen: s.gen, tail: tail}
	return func() tea.Msg {
		for off := from; off < to && !msg.whole; off += pinPageSize {
			ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
			res, err := p.GetPlaylistTracks(ctx, msg.uri, off, pinPageSize)
			cancel()
			if err != nil {
				msg.err = err
				break
			}
			msg.entities = append(msg.entities, adaptResolvedPlaylistTracks(res.Tracks, off)...)
			msg.end, msg.whole = off+pinPageSize, !res.HasNext
			if msg.whole {
				msg.end = off + len(res.Tracks)
			}
		}
		return msg
	}
}

// morePinned asks for the next page when a key has taken the cursor near the
// last loaded row. A page that failed is asked for again the same way.
func (m *Model) morePinned(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || m.overlay != nil || !m.mediaCenter.RightFocused() ||
		!(mediacenter.PinnedKey(k.String()) || key.Matches(k, m.keys.MoveSongDown, m.keys.MoveSongUp)) {
		return nil
	}
	s := &m.pinPages
	uri, _ := m.mediaCenter.Pinned()
	if s.uri != uri || s.busy || s.whole || s.loaded == 0 || m.mediaCenter.PinnedRowsBelow() >= pinNearEnd {
		return nil
	}
	if s.stale {
		return loadPinnedCmd(m, uri)
	}
	return s.fetch(m.player, true, s.loaded, s.loaded+pinPageSize)
}

func (f *pinFeature) loaded(m *Model, msg pinnedLoadedMsg) tea.Cmd {
	s := &m.pinPages
	if uri, _ := m.mediaCenter.Pinned(); msg.uri != uri || msg.gen != s.gen {
		return nil // an old pin's answer, or one a later load replaces
	}
	s.busy = false
	if msg.err != nil {
		s.stale = s.stale || !msg.tail
		m.showActionError("Load pinned playlist", msg.err)
		return nil
	}
	if !msg.tail && f.edit.pending(m, msg.uri) {
		f.edit.owe(msg.uri)
		if s.loaded > 0 {
			return nil // a reload, maybe in the old order; a first load shows
		}
	}
	var cmd tea.Cmd
	if msg.tail {
		cmd = m.mediaCenter.AppendPinned(msg.entities)
	} else {
		cmd = m.mediaCenter.SetPinnedContent(msg.entities)
		s.stale = false
	}
	s.loaded, s.whole = msg.end, msg.whole
	m.mediaCenter.SetPinnedWrap(s.whole)
	return cmd
}
