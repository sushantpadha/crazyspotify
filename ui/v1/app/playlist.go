package app

import (
	"context"
	"fmt"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/library"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
	"github.com/sushantpadha/crazyspotify/core/playlistedit"
	"github.com/sushantpadha/crazyspotify/ui/v1/overlay"
)

// C4 add to playlist (ticket 05): + opens the playlist picker overlay. Its
// first row creates a playlist and takes that one (H05).

const (
	playlistOverlayID = "playlist"
	playlistTimeout   = 15 * time.Second
	// each contains lookup has its own timeout; a slow one must not hold up the rest.
	playlistContainsTimeout = 5 * time.Second
	playlistConcurrency     = 8
	// its own id, so that editFeature does not take the typed name
	newPlaylistOverlayID = "plpickname"
	newPlaylistRowID     = "new"
)

type playlistFeature struct {
	noFeature
	trackURI string
	seq      int // bumped per open; drops results of a closed picker
	rows     []overlay.Row
	sem      chan struct{} // bounds the in-flight contains calls of this picker
	// pick, when set, takes the chosen playlist instead of adding trackURI: the
	// picker then neither checks the playlists nor asks (run.go).
	// created says the playlist was just made, so it holds nothing.
	pick     func(uri, name string, created bool) tea.Cmd
	creating bool // a create from the picker is in flight
}

// playlistRow is the payload of a picker row: whether its contains lookup
// answered (checked) or failed.
type playlistRow struct{ checked, failed bool }

type playlistsLoadedMsg struct {
	seq  int
	rows []overlay.Row
	err  error
}

// playlistContainsMsg is one contains answer for the playlist uri.
type playlistContainsMsg struct {
	seq      int
	uri      string
	contains bool
	err      error
}

type playlistAddedMsg struct {
	uri, name string
	err       error
	created   bool // the playlist was made for this add
	already   bool // the re-check found the song there
}

func (f *playlistFeature) key(m *Model, msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !key.Matches(msg, m.keys.AddToPlaylist) {
		return nil, false
	}
	t, ok := m.target()
	if !ok || !t.IsTrack() {
		m.showNotice("Select a track to add")
		return nil, true
	}
	f.trackURI = t.Entity.ID
	return f.open(m, "Add to playlist", nil), true
}

// open shows the picker and loads the editable playlists into it.
func (f *playlistFeature) open(m *Model, title string, pick func(uri, name string, created bool) tea.Cmd) tea.Cmd {
	f.pick = pick
	f.seq++
	f.rows = nil
	f.sem = make(chan struct{}, playlistConcurrency)
	m.openOverlay(overlay.New(overlay.Config{
		ID: playlistOverlayID, Title: title, Filter: true,
		Empty: "Loading playlists…", Hint: "enter add  esc close",
	}))
	return loadPlaylistsCmd(m, f.seq)
}

func loadPlaylistsCmd(m *Model, seq int) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		items, err := library.AllPlaylists(playlistTimeout, p.Playlists)
		if err != nil {
			return playlistsLoadedMsg{seq: seq, err: err}
		}
		rows := make([]overlay.Row, 0, len(items))
		for _, pl := range items {
			if pl.CanEdit { // owned or collaborative, as the daemon judges it
				rows = append(rows, overlay.Row{ID: pl.URI, Label: pl.Name, Data: playlistRow{}})
			}
		}
		return playlistsLoadedMsg{seq: seq, rows: rows}
	}
}

// containsCmd looks up one playlist with its own timeout, at most
// playlistConcurrency at a time (the timeout starts once a slot is free).
func (f *playlistFeature) containsCmd(m *Model, uri string) tea.Cmd {
	p, track, seq, sem := m.player, f.trackURI, f.seq, f.sem
	return func() tea.Msg {
		sem <- struct{}{}
		defer func() { <-sem }()
		ctx, cancel := context.WithTimeout(context.Background(), playlistContainsTimeout)
		defer cancel()
		has, err := p.PlaylistContains(ctx, uri, []string{track})
		return playlistContainsMsg{seq: seq, uri: uri, contains: has[track], err: err}
	}
}

func (f *playlistFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case playlistsLoadedMsg:
		if msg.seq != f.seq || !m.overlayOpen(playlistOverlayID) {
			return nil, true
		}
		if msg.err != nil {
			m.closeOverlay()
			m.showActionError("Load playlists", msg.err)
			return nil, true
		}
		f.rows = msg.rows
		f.show(m)
		if f.pick != nil {
			return nil, true
		}
		cmds := make([]tea.Cmd, len(f.rows))
		for i, r := range f.rows {
			cmds[i] = f.containsCmd(m, r.ID)
		}
		return tea.Batch(cmds...), true
	case playlistContainsMsg:
		if msg.seq != f.seq {
			return nil, true
		}
		for i := range f.rows {
			if f.rows[i].ID != msg.uri {
				continue
			}
			f.rows[i].Data = playlistRow{checked: msg.err == nil, failed: msg.err != nil}
			if msg.contains {
				f.rows[i].Mark = overlay.MarkContains
			}
		}
		if m.overlayOpen(playlistOverlayID) {
			f.show(m)
		}
	case playlistAddedMsg:
		if msg.err != nil && msg.created {
			logger.Log.Error().Err(msg.err).Msg("adding to the new playlist failed")
			m.showError(fmt.Sprintf("Created %s, but couldn't add the song", msg.name))
		} else if msg.err != nil {
			m.showActionError("Add to playlist", msg.err)
		} else if msg.already {
			m.showNotice("Already in " + msg.name)
		} else {
			m.showNotice("Added to " + msg.name)
			return m.reloadPinned(msg.uri), true
		}
	case overlay.SelectMsg:
		if msg.Overlay != playlistOverlayID {
			return nil, false
		}
		if !m.overlayOpen(playlistOverlayID) { // a second enter
			return nil, true
		}
		if msg.Row.Always {
			f.askName(m)
			return nil, true
		}
		if f.pick != nil {
			m.closeOverlay()
			return f.pick(msg.Row.ID, msg.Row.Label, false), true
		}
		if st, _ := msg.Row.Data.(playlistRow); !st.checked {
			// the lookup failed or has not answered yet
			m.overlay.Ask(fmt.Sprintf("Couldn't check %s, add anyway?", msg.Row.Label), msg.Row)
			return nil, true
		}
		if msg.Row.Mark == overlay.MarkContains {
			m.overlay.Ask(fmt.Sprintf("Already in %s, add again?", msg.Row.Label), msg.Row)
			return nil, true
		}
		return f.add(m, msg.Row, true), true
	case overlay.InputMsg:
		if msg.Overlay != newPlaylistOverlayID {
			return nil, false
		}
		if !m.overlayOpen(newPlaylistOverlayID) { // a second enter
			return nil, true
		}
		name, ok := playlistedit.CleanName(msg.Text)
		if !ok {
			m.showNotice("Name can't be empty")
			return nil, true
		}
		m.closeOverlay()
		return f.create(m, name), true
	case overlay.ConfirmMsg:
		if msg.Overlay != playlistOverlayID {
			return nil, false
		}
		if msg.Yes && m.overlayOpen(playlistOverlayID) { // not a second y
			return f.add(m, msg.Row, false), true
		}
		return nil, true
	default:
		return nil, false
	}
	return nil, true
}

// show puts the loaded playlists, and the row that makes a new one, on screen.
func (f *playlistFeature) show(m *Model) {
	rows := []overlay.Row{{ID: newPlaylistRowID, Label: "+ New playlist", Always: true}}
	m.overlay.SetSections(overlay.Section{Rows: append(rows, f.rows...)})
}

func (f *playlistFeature) askName(m *Model) {
	m.closeOverlay()
	if f.creating {
		m.showNotice("Still adding")
		return
	}
	m.openOverlay(overlay.New(overlay.Config{ID: newPlaylistOverlayID, Title: "New playlist", Prompt: "Name:", Hint: "enter create  esc cancel"}))
}

// create makes the playlist, then does with it what the picker was opened for.
func (f *playlistFeature) create(m *Model, name string) tea.Cmd {
	// taken now: another picker may be opened before the daemon answers
	pick, track := f.pick, f.trackURI
	f.creating = true
	return createPlaylistCmd(m, name, func(uri, name string, err error) tea.Cmd {
		f.creating = false
		switch {
		case err != nil:
			return nil
		case pick != nil:
			return pick(uri, name, true)
		}
		return addSongCmd(m, uri, name, track, true, false)
	})
}

// add sends the song; check re-asks the daemon under the playedrun lock, unless
// the user said yes to a duplicate or the playlist is new.
func (f *playlistFeature) add(m *Model, row overlay.Row, check bool) tea.Cmd {
	m.closeOverlay()
	return addSongCmd(m, row.ID, row.Label, f.trackURI, false, check)
}

func addSongCmd(m *Model, uri, name, track string, created, check bool) tea.Cmd {
	p := m.player
	return func() tea.Msg {
		res := playedrun.Add(p, playlistTimeout, uri, []string{track}, check)
		return playlistAddedMsg{uri, name, res.Err, created, res.Err == nil && res.ToAdd == 0}
	}
}
