package medialist

import "github.com/sushantpadha/crazyspotify/ui/v1/common"

// MarkStale notes that playlist was edited, if this list shows its songs.
func (m *Model) MarkStale(playlist string) {
	if m.request.Kind == common.GetPlaylistTracks && m.request.EntityURI == playlist {
		m.stale = true
	}
}

// TakeStale is the reload of a stale list, handed out once. It has no spinner:
// the old rows stay until the answer.
func (m *Model) TakeStale() (common.MediaRequest, bool) {
	if !m.stale {
		return common.MediaRequest{}, false
	}
	r, ok := m.EditRequest()
	if ok {
		m.stale, r.ShowLoading = false, false
	}
	return r, ok
}

// Shows reports whether the page req reloads is still the one in this list.
func (m *Model) Shows(req common.MediaRequest) bool {
	return m.request.Kind == req.Kind && m.request.EntityURI == req.EntityURI && m.pagination.CurrentPage == req.Page
}
