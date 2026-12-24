package mediacenter

import (
	"slices"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/fullscreen"
	"github.com/sushantpadha/crazyspotify/ui/v1/mediapanel"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
	"github.com/sushantpadha/crazyspotify/ui/v1/workspace"
)

func (m *Model) Mode() workspace.Mode { return m.mode }

func (m *Model) SetMode(mode workspace.Mode) { m.mode = mode }

// Full is true while the two-column view is on screen. Zen keeps meaning
// "only the player", so it takes the layout back to the side view.
func (m *Model) Full() bool { return m.mode == workspace.Full && !m.zenMode }

// Pin makes uri the target playlist; the app then asks for its tracks.
func (m *Model) Pin(uri, name string) tea.Cmd {
	m.pinned.Set(uri, name)
	return m.pinned.StartLoading()
}

// Pinned is the target playlist, "" when nothing is pinned.
func (m *Model) Pinned() (uri, name string) { return m.pinned.URI, m.pinned.Name }

func (m *Model) SetPinnedContent(entities []common.Entity) tea.Cmd {
	return m.pinned.SetContent(entities)
}

// AppendPinned adds the next page of the pin's tracks.
func (m *Model) AppendPinned(entities []common.Entity) tea.Cmd { return m.pinned.Append(entities) }

// SetPinnedWrap is off while the pin has tracks still to load: moving past the
// last row must not jump to the top.
func (m *Model) SetPinnedWrap(on bool) { m.pinned.SetWrap(on) }

// PinnedRowsBelow is the number of loaded rows under the pin's selected one.
func (m *Model) PinnedRowsBelow() int { return m.pinned.RowsBelow() }

// PinnedKey reports whether k moves through the pinned column.
func PinnedKey(k string) bool { return slices.Contains(pinnedKeys, k) }

// rightActive: the pinned column has the keyboard.
func (m *Model) rightActive() bool {
	return m.Full() && m.rightFocused && m.pinned.URI != ""
}

// pinnedKeys are the keys the right column's list understands.
var pinnedKeys = []string{"up", "down", "j", "k", "pgup", "pgdown", "home", "end", "g", "G"}

// updateFullScreen handles the keys that are new in full screen: tab moves
// between the columns (shift+tab cycles the library tabs while a playlist is
// pinned), and the right column takes the list keys.
func (m *Model) updateFullScreen(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.Full() {
		return nil, false
	}
	pinned := m.pinned.URI != ""
	switch {
	case pinned && key.Matches(msg, m.keys.CycleLibrary):
		m.rightFocused = !m.rightFocused
		return nil, true
	case pinned && msg.String() == "shift+tab":
		m.rightFocused = false
		return m.mediaPanel.NextPanel(), true
	case !m.rightActive():
		return nil, false
	case key.Matches(msg, m.keys.Select):
		e, ok := m.pinned.Selected()
		if !ok {
			return nil, true
		}
		req := common.MediaRequest{Kind: common.PlayTrack, PanelKind: common.Tracks, EntityURI: e.ID, ContextURI: m.pinned.URI, ContextName: m.pinned.Name}
		return func() tea.Msg { return req }, true
	case slices.Contains(pinnedKeys, msg.String()):
		return m.pinned.Update(msg), true
	}
	return nil, true // the left column's keys do nothing while the right one is focused
}

// updatePinnedMsg feeds non-key messages (spinner ticks) to the pinned list.
func (m *Model) updatePinnedMsg(msg tea.Msg) tea.Cmd {
	if _, isKey := msg.(tea.KeyPressMsg); isKey || m.pinned.URI == "" {
		return nil
	}
	return m.pinned.Update(msg)
}

// fullView is the whole screen minus the help line: browser left, pinned
// playlist right, now-playing bar under both. It is exactly w x h.
func (m *Model) fullView(w, h int) string {
	bodyH := max(3, h-1)
	lw, rw := fullscreen.Split(w)
	m.mediaPanel.SetWide(true)
	m.mediaPanel.SetSize(lw, bodyH)
	left := m.mediaPanel.View()

	title, body := "Pinned playlist", fullscreen.Hint(fullscreen.HintNoPin, rw-2, bodyH-2)
	if m.pinned.URI != "" {
		title, body = m.pinned.Name, m.pinned.View(rw, bodyH-1)
	}
	if m.autoAdd && m.pinned.URI != "" {
		style := lipgloss.NewStyle().Foreground(theme.Current().Muted)
		if m.rightActive() {
			style = style.Foreground(theme.Current().Accent).Bold(true)
		}
		title = fullscreen.AutoAdd(m.pinned.Name, rw-4, style)
	}
	right := fullscreen.Column(mediapanel.Shell(rw, bodyH), title, body, rw, m.rightActive())
	return fullscreen.Compose(left, right, fullscreen.Bar(w, m.np))
}

// RightFocused is true while the pinned column has the keyboard.
func (m *Model) RightFocused() bool { return m.rightActive() }

// Unpin clears the target playlist.
func (m *Model) Unpin() {
	m.pinned.Set("", "")
	m.rightFocused = false
}

// SetAutoAdd shows or hides the auto-add indicator on the pinned column.
func (m *Model) SetAutoAdd(on bool) { m.autoAdd = on }

// RenamePinned follows a rename of the target playlist.
func (m *Model) RenamePinned(uri, name string) {
	if m.pinned.URI == uri {
		m.pinned.Name = name
	}
}

// SongsOf is the playlist whose songs the keyboard's list shows, "" if none.
func (m *Model) SongsOf() (uri, name string) {
	if m.rightActive() {
		return m.pinned.URI, m.pinned.Name
	}
	return m.mediaPanel.SongsOf()
}

// MoveSelected moves the selected song of the keyboard's list by delta places.
func (m *Model) MoveSelected(delta int) bool {
	if m.rightActive() {
		return m.pinned.MoveSelected(delta)
	}
	return m.mediaPanel.MoveSelected(delta)
}

// ReloadPlaylists refreshes the playlist list after the library changed.
func (m *Model) ReloadPlaylists() tea.Cmd { return m.mediaPanel.ReloadPlaylists() }

// Run, RunActive and ClearRun are the selection in Recent's Played view; see mediapanel.
func (m *Model) Run() []common.Entity { return m.mediaPanel.Run() }
func (m *Model) RunActive() bool      { return m.mediaPanel.RunActive() }
func (m *Model) ClearRun()            { m.mediaPanel.ClearRun() }
