package mediapanel

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

// SearchFocused reports whether the search input has keyboard focus.
func (m *Model) SearchFocused() bool {
	return m.searchFocused
}

// Selection is the selected row of the focused list and what kind of thing
// it is: Tracks, Albums, Playlists or Artists. Entity.ID is that thing's URI.
// Recent rows resolve to what they play: a track in the tracks view, the
// album or playlist in the contexts view.
func (m *Model) Selection() (common.Entity, common.ListKind, bool) {
	entity, ok := m.selectedEntity()
	if !ok {
		return common.Entity{}, 0, false
	}
	list := m.activePanel().activeList()
	if list.Kind() != common.Recent {
		return entity, list.Kind(), true
	}
	if list.Request().Kind != common.GetRecentContexts {
		return entity, common.Tracks, true
	}
	entity.ID = entity.ContextURI
	if strings.HasPrefix(entity.ContextURI, "spotify:album:") {
		return entity, common.Albums, true
	}
	return entity, common.Playlists, true
}

// SongsOf is the playlist whose songs the focused list shows, "" if it is
// something else (Liked Songs, an album, search results, Recent).
func (m *Model) SongsOf() (uri, name string) {
	r := m.activePanel().activeList().Request()
	if r.Kind != common.GetPlaylistTracks {
		return "", ""
	}
	return r.EntityURI, r.ContextName
}

// MoveSelected moves the selected row of the focused list; see medialist.
func (m *Model) MoveSelected(delta int) bool {
	return m.activePanel().activeList().MoveSelected(delta)
}

// ReloadPlaylists brings the Playlists panel up to date after the library
// changed: a list on screen is refetched in place (cursor kept), one with a
// playlist opened on top of it goes back to the root list.
func (m *Model) ReloadPlaylists() tea.Cmd {
	p := m.panelForKind(common.Playlists)
	if p.depth() == 1 {
		req, ok := p.activeList().PageRequest()
		if !ok {
			return nil
		}
		return func() tea.Msg { return req }
	}
	p.resetToRoot()
	if p != m.activePanel() {
		return nil
	}
	m.syncInfoContent(true)
	return p.Prepare(m.searchQuery)
}
