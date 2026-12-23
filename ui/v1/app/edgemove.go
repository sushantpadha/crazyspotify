package app

import (
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/playlistedit"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/medialist"
)

// J on the last row of a page, or K on the first, moves the song to the page
// next to it (browser list only). The move is held until the queued ones are
// done and that page is loaded, then shown there and sent.

type edgeMove struct {
	list     *medialist.Model
	playlist string
	page     int
	song     common.Entity
	down     bool
	req      common.MediaRequest // the neighbour page
	loading  bool                // it has been asked for
}

// edgePageMsg carries the answer to a held move's page request.
type edgePageMsg struct {
	move *edgeMove
	res  tea.Msg // mediaLoadedMsg or mediaLoadErrMsg
}

func (h *edgeMove) to() int {
	if h.down {
		return h.song.Pos + 1
	}
	return h.song.Pos - 1
}

// holds reports whether the list the move started on is still in front of the
// user with the song at its edge.
func (h *edgeMove) holds(m *Model) bool {
	l := m.mediaCenter.SongList()
	if l == nil || l != h.list || m.startup.Crashed() || l.State() != medialist.Ready || l.FilterActive() ||
		l.Request().EntityURI != h.playlist || l.Page() != h.page {
		return false
	}
	e, ok := l.EdgeRow(h.down)
	return ok && e.ID == h.song.ID && e.Pos == h.song.Pos
}

// checkEdgeMove drops a held move the user has walked away from. It runs after
// every message, so leaving and coming back drops it too.
func (m *Model) checkEdgeMove() {
	if m.edge != nil && !m.edge.holds(m) {
		m.edge = nil
	}
}

// startEdgeMove is J or K where the page has no row to swap with.
func (f *editFeature) startEdgeMove(m *Model, pl playlistedit.Playlist, down bool) tea.Cmd {
	if h := edgeAt(m, pl.URI, down); h != nil {
		m.edge = h
		if !f.moves.Busy() { // else the page could predate a queued move
			return m.fetchEdgePage()
		}
		return nil
	}
	m.showNotice("Can't move there")
	return nil
}

// edgeAt is the move of the selected song past the page's edge, nil if there is none.
func edgeAt(m *Model, playlist string, down bool) *edgeMove {
	l := m.mediaCenter.SongList()
	if l == nil {
		return nil
	}
	song, ok := l.SelectedEntity()
	req, more := l.PrevPageRequest()
	if down {
		req, more = l.NextPageRequest()
	}
	h := &edgeMove{list: l, playlist: playlist, page: l.Page(), song: song, down: down, req: req}
	if !ok || !more || !h.holds(m) { // holds: the selected song is the edge one
		return nil
	}
	return h
}

func (m *Model) fetchEdgePage() tea.Cmd {
	h := m.edge
	h.loading = true
	load := m.handleGetPlaylistTracks(h.req)
	return func() tea.Msg { return edgePageMsg{move: h, res: load()} }
}

// movesDone runs when the queue has drained under a held move. The page on
// screen is not reloaded, as the neighbour page is about to replace it.
func (f *editFeature) movesDone(m *Model, playlist string) tea.Cmd {
	var cmds []tea.Cmd
	if playlist != m.edge.playlist {
		cmds = append(cmds, f.refetchSongs(m, playlist))
	} else {
		m.mediaCenter.MarkStale(playlist) // should the held move come to nothing
		if uri, _ := m.mediaCenter.Pinned(); uri == playlist {
			cmds = append(cmds, loadPinnedCmd(m, uri))
		}
	}
	return tea.Batch(append(cmds, m.fetchEdgePage())...)
}

// edgeLoaded shows the neighbour page with the song moved into it and queues
// the request.
func (f *editFeature) edgeLoaded(m *Model, msg edgePageMsg) tea.Cmd {
	h := msg.move
	if m.edge != h {
		return nil // dropped meanwhile
	}
	m.edge = nil
	page, ok := msg.res.(mediaLoadedMsg)
	moved := h.song
	moved.Pos = h.to()
	found := false
	for _, e := range page.entities {
		found = found || e.Pos == moved.Pos && e.Name != ""
	}
	if !ok || !found {
		if failed, isErr := msg.res.(mediaLoadErrMsg); isErr {
			logger.Log.Warn().Err(failed.err).Msg("loading the page to move a song to failed")
		}
		m.showNotice("Can't move there")
		return nil
	}
	show := m.mediaCenter.SetContent(page.entities, page.kind, page.pagination, page.request)
	h.list.TakeRow(moved)
	if f.moves.Add(playlistedit.Move{Playlist: h.playlist, URI: moved.ID, From: h.song.Pos, To: moved.Pos}) {
		return tea.Batch(show, f.sendMove(m))
	}
	return show
}

// event drops a held move when the daemon's events break off.
func (f *editFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Type == models.EventTypeDisconnected || ev.Type == models.EventTypeReconnected {
		m.edge = nil
	}
	return nil
}
