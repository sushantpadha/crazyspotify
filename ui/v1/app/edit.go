package app

import (
	"context"
	"errors"
	"net/http"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/cache"
	"github.com/sushantpadha/crazyspotify/core/library"
	"github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/core/playlistedit"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

// G02 playlist editing: c create, e rename, x remove song, J/K move song,
// D delete or unfollow. The rules live in core/playlistedit; this file turns
// keys into requests and results into messages.

const (
	editNameOverlayID    = "plname"
	editConfirmOverlayID = "plconfirm"
)

type editFeature struct {
	noFeature
	lib     playlistedit.Library // the daemon's playlist listing, fetched at startup and after each change
	moves   playlistedit.MoveQueue
	reloads songReloads // see reloads.go
	rename  string      // URI the open name prompt renames; "" while it creates
}

// editLibMsg is the library listing, loaded for the key pressed meanwhile.
type editLibMsg struct {
	lib   playlistedit.Library
	err   error
	retry *tea.KeyPressMsg // the key to replay; nil for the prefetch at startup
}

type editCreatedMsg struct {
	uri, name string
	err       error
	// then, when set, is the picker waiting for the playlist: it is called with
	// the outcome and replaces the notice and the pin.
	then func(uri, name string, err error) tea.Cmd
}

type editRenamedMsg struct {
	uri, name string
	err       error
}

type editRemovedSongMsg struct {
	playlist, name string
	err            error
}

type editMovedMsg struct {
	playlist string
	err      error
}

type editDeletedMsg struct {
	uri, name string
	owned     bool
	err       error
}

func (f *editFeature) action(m *Model, msg tea.KeyPressMsg) (playlistedit.Action, bool) {
	switch {
	case key.Matches(msg, m.keys.CreatePlaylist):
		return playlistedit.Create, true
	case key.Matches(msg, m.keys.RenamePlaylist):
		return playlistedit.Rename, true
	case key.Matches(msg, m.keys.RemoveSong):
		return playlistedit.RemoveSong, true
	case key.Matches(msg, m.keys.MoveSongDown), key.Matches(msg, m.keys.MoveSongUp):
		return playlistedit.MoveSong, true
	case key.Matches(msg, m.keys.DeletePlaylist):
		return playlistedit.Delete, true
	}
	return 0, false
}

// selection describes the focused row for playlistedit.Check.
func (f *editFeature) selection(m *Model) playlistedit.Selection {
	entity, kind, ok := m.mediaCenter.Selection()
	if !ok {
		return playlistedit.Selection{}
	}
	if uri, name := m.mediaCenter.SongsOf(); uri != "" {
		return playlistedit.Selection{Playlist: uri, Name: name, Song: true}
	}
	if kind == common.Playlists {
		return playlistedit.Selection{Playlist: entity.ID, Name: entity.Name}
	}
	return playlistedit.Selection{}
}

// ready fetches the library listing, so that the first key needs no request of its own.
func (f *editFeature) ready(m *Model) tea.Cmd { return f.loadLib(m, nil) }

func (f *editFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	return f.run(m, msg, false)
}

// run handles one key. loaded means the listing was just fetched for this key,
// so a playlist missing from it is not worth another fetch.
func (f *editFeature) run(m *Model, msg tea.KeyPressMsg, loaded bool) (tea.Cmd, bool) {
	a, ok := f.action(m, msg)
	if !ok || !m.mediaCenter.IsOpen() || m.player == nil {
		return nil, false
	}
	sel := playlistedit.Selection{}
	if a != playlistedit.Create {
		if sel = f.selection(m); sel.Playlist == "" {
			return nil, true // Liked Songs, albums, artists: nothing to do, nothing to say
		}
		if _, known := f.lib[sel.Playlist]; !known && !loaded {
			return f.loadLib(m, &msg), true // never loaded, or stale
		}
	}
	v := playlistedit.Check(a, sel, f.lib)
	if !v.Go {
		if v.Notice != "" {
			m.showNotice(v.Notice)
		}
		return nil, true
	}
	switch a {
	case playlistedit.Create:
		f.rename = ""
		m.openOverlay(overlay.New(overlay.Config{ID: editNameOverlayID, Title: "New playlist", Prompt: "Name:", Hint: "enter create  esc cancel"}))
	case playlistedit.Rename:
		f.rename = v.Target.URI
		m.openOverlay(overlay.New(overlay.Config{ID: editNameOverlayID, Title: "Rename playlist", Prompt: "Name:", Hint: "enter save  esc cancel"}))
		m.overlay.SetInput(v.Target.Name)
	case playlistedit.Delete:
		m.openOverlay(overlay.New(overlay.Config{ID: editConfirmOverlayID, Title: "Playlist"}))
		m.overlay.Ask(playlistedit.DeletePrompt(v.Target), overlay.Row{ID: v.Target.URI, Label: v.Target.Name, Data: v.Target.Owned})
	case playlistedit.RemoveSong:
		return f.removeSong(m, v.Target), true
	case playlistedit.MoveSong:
		return f.moveSong(m, v.Target, key.Matches(msg, m.keys.MoveSongDown)), true
	}
	return nil, true
}

// loadLib fetches the library listing, then replays the key that needed it.
func (f *editFeature) loadLib(m *Model, retry *tea.KeyPressMsg) tea.Cmd {
	p := m.player
	if p == nil {
		return nil
	}
	return func() tea.Msg {
		items, err := library.AllPlaylists(playlistTimeout, p.Playlists)
		if err != nil {
			return editLibMsg{err: err, retry: retry}
		}
		return editLibMsg{lib: playlistedit.NewLibrary(items), retry: retry}
	}
}

func (f *editFeature) removeSong(m *Model, pl playlistedit.Playlist) tea.Cmd {
	m.edge = nil
	if f.moves.Busy() { // the row's position counts moves the daemon has not seen yet
		m.showNotice("Still saving moves, try again")
		return nil
	}
	e, _, _ := m.mediaCenter.Selection()
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return editRemovedSongMsg{playlist: pl.URI, name: e.Name, err: p.PlaylistRemoveTrack(ctx, pl.URI, e.ID, e.Pos)}
	}
}

// moveSong moves the row on screen at once and queues the request. See
// edgemove.go for a move off the page.
func (f *editFeature) moveSong(m *Model, pl playlistedit.Playlist, down bool) tea.Cmd {
	if m.edge != nil {
		return nil // one held move at a time
	}
	e, _, _ := m.mediaCenter.Selection()
	delta := -1
	if down {
		delta = 1
	}
	if !m.mediaCenter.MoveSelected(delta) {
		return f.startEdgeMove(m, pl, down)
	}
	if f.moves.Add(playlistedit.Move{Playlist: pl.URI, URI: e.ID, From: e.Pos, To: e.Pos + delta}) {
		return f.sendMove(m)
	}
	return nil
}

func (f *editFeature) sendMove(m *Model) tea.Cmd {
	p, mv := m.player, f.moves.Head()
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return editMovedMsg{playlist: mv.Playlist, err: p.PlaylistMoveTrack(ctx, mv.Playlist, mv.URI, mv.From, mv.To)}
	}
}

func (f *editFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case editLibMsg:
		if msg.err != nil {
			if msg.retry != nil {
				m.showActionError("Load playlists", msg.err)
			}
			return nil, true
		}
		f.lib = msg.lib
		if msg.retry == nil {
			return nil, true
		}
		cmd, _ := f.run(m, *msg.retry, true)
		return cmd, true
	case overlay.InputMsg:
		if msg.Overlay != editNameOverlayID {
			return nil, false
		}
		if !m.overlayOpen(editNameOverlayID) { // a second enter
			return nil, true
		}
		name, ok := playlistedit.CleanName(msg.Text)
		if !ok {
			m.showNotice("Name can't be empty")
			return nil, true
		}
		m.closeOverlay()
		return f.submitName(m, name), true
	case editCreatedMsg:
		if msg.err != nil {
			m.showActionError("Create playlist", msg.err)
			// the answer may be lost although the playlist was made
			cmds := []tea.Cmd{f.libraryChanged(m)}
			if msg.then != nil {
				cmds = append(cmds, msg.then("", msg.name, msg.err))
			}
			return tea.Batch(cmds...), true
		}
		cmds := []tea.Cmd{f.libraryChanged(m)}
		if msg.then != nil {
			return tea.Batch(append(cmds, msg.then(msg.uri, msg.name, nil))...), true
		}
		m.showNotice("Created " + msg.name)
		if m.mediaCenter.Full() { // the next thing to do is add songs to it
			cmds = append(cmds, m.mediaCenter.Pin(msg.uri, msg.name), loadPinnedCmd(m, msg.uri))
		}
		return tea.Batch(cmds...), true
	case editRenamedMsg:
		if msg.err != nil {
			return f.failed(m, "Rename playlist", msg.uri, msg.err), true
		}
		m.showNotice("Renamed to " + msg.name)
		m.mediaCenter.RenamePinned(msg.uri, msg.name)
		return f.libraryChanged(m), true
	case editRemovedSongMsg:
		if msg.err != nil {
			return f.failed(m, "Remove song", msg.playlist, msg.err), true
		}
		m.showNotice("Removed " + msg.name)
		return f.refetchSongs(m, msg.playlist), true
	case editMovedMsg:
		over := []string{msg.playlist}
		if msg.err != nil { // the whole queue is dropped
			over = append(over, f.moves.Playlists()...)
		}
		_, more := f.moves.Done(msg.err == nil)
		for _, uri := range over {
			f.finish(uri) // settle reloads it
		}
		switch {
		case msg.err != nil:
			m.edge = nil
			f.report(m, "Move song", msg.err)
		case more:
			return f.sendMove(m), true
		case m.edge != nil && !m.edge.loading:
			return m.fetchEdgePage(), true
		}
		return nil, true
	case mediaLoadedMsg:
		return nil, f.skip(m, msg.request) // else update.go shows it
	case edgePageMsg:
		return f.edgeLoaded(m, msg), true
	case overlay.ConfirmMsg:
		if msg.Overlay != editConfirmOverlayID {
			return nil, false
		}
		if !m.overlayOpen(editConfirmOverlayID) { // a second y
			return nil, true
		}
		m.closeOverlay()
		if !msg.Yes {
			return nil, true
		}
		owned, _ := msg.Row.Data.(bool)
		return f.remove(m, msg.Row.ID, msg.Row.Label, owned), true
	case editDeletedMsg:
		if msg.err != nil {
			m.showActionError("Remove playlist", msg.err)
			return nil, true
		}
		if msg.owned {
			m.showNotice("Deleted " + msg.name)
		} else {
			m.showNotice("Unfollowed " + msg.name)
		}
		if uri, _ := m.mediaCenter.Pinned(); uri == msg.uri {
			m.mediaCenter.Unpin()
		}
		return f.libraryChanged(m), true
	default:
		return nil, false
	}
}

func (f *editFeature) submitName(m *Model, name string) tea.Cmd {
	p, uri := m.player, f.rename
	if uri == "" {
		return createPlaylistCmd(m, name, nil)
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return editRenamedMsg{uri: uri, name: name, err: p.PlaylistRename(ctx, uri, name)}
	}
}

// createPlaylistCmd creates a playlist; editFeature takes the result.
func createPlaylistCmd(m *Model, name string, then func(uri, name string, err error) tea.Cmd) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		uri, err := p.PlaylistCreate(ctx, name)
		return editCreatedMsg{uri: uri, name: name, err: err, then: then}
	}
}

func (f *editFeature) remove(m *Model, uri, name string, owned bool) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), playlistTimeout)
		defer cancel()
		return editDeletedMsg{uri: uri, name: name, owned: owned, err: p.PlaylistRemove(ctx, uri)}
	}
}

// libraryChanged runs after a create, rename or remove: refetch the daemon's
// listing and the playlist list on screen.
func (f *editFeature) libraryChanged(m *Model) tea.Cmd {
	_ = cache.Invalidate(cache.Playlists)
	return tea.Batch(f.loadLib(m, nil), m.mediaCenter.ReloadPlaylists())
}

// failed reports a failed edit and leaves the lists as Spotify has them.
func (f *editFeature) failed(m *Model, action, playlist string, err error) tea.Cmd {
	f.report(m, action, err)
	return f.refetchSongs(m, playlist)
}

// report says why an edit failed. A 409 means the playlist changed under us.
func (f *editFeature) report(m *Model, action string, err error) {
	var se *player.StatusError
	if errors.As(err, &se) && se.Code == http.StatusConflict {
		m.showError("Playlist changed, refreshed")
	} else {
		m.showActionError(action, err)
	}
}

// refetchSongs reloads the song lists that show playlist: the pinned column
// and the browser's list, each keeping its cursor. A hidden browser list is
// reloaded when it is shown again.
func (f *editFeature) refetchSongs(m *Model, playlist string) tea.Cmd {
	var cmds []tea.Cmd
	if uri, _ := m.mediaCenter.Pinned(); uri == playlist {
		cmds = append(cmds, loadPinnedCmd(m, uri))
	}
	cmds = append(cmds, m.mediaCenter.SongsChanged(playlist))
	return tea.Batch(cmds...)
}
