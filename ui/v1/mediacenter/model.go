package mediacenter

import (
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/displayscreen"
	"github.com/sushantpadha/crazyspotify/ui/v1/fullscreen"
	"github.com/sushantpadha/crazyspotify/ui/v1/mediapanel"
	"github.com/sushantpadha/crazyspotify/ui/v1/player"
	"github.com/sushantpadha/crazyspotify/ui/v1/workspace"
)

type Model struct {
	mediaPanel    mediapanel.Model
	player        player.Model
	displayScreen displayscreen.Model
	mode          workspace.Mode // closed, side or full; see workspace.go
	pinned        fullscreen.Pinned
	rightFocused  bool // full screen: keys go to the pinned column
	autoAdd       bool // the pinned column's title says auto-add is on
	np            fullscreen.NowPlaying
	zenMode       bool
	keys          common.AppKeyMap
}

func NewModel(keys common.AppKeyMap) Model {
	return Model{
		mediaPanel:    mediapanel.NewModel(keys),
		player:        player.NewModel(),
		displayScreen: displayscreen.NewModel(),
		keys:          keys,
	}
}

func (m *Model) SetDisplay(text string) {
	m.displayScreen.SetDisplay(text)
	m.np.Notice, m.np.Failed = text, false
}

// SetError is SetDisplay for a failed action.
func (m *Model) SetError(text string) {
	m.displayScreen.SetError(text)
	m.np.Notice, m.np.Failed = text, true
}

// Notice is the notice on screen, "" when the song is shown.
func (m *Model) Notice() string { return m.np.Notice }

func (m *Model) ResetDisplay() {
	m.displayScreen.ResetDisplay()
	m.player.SetTitle("")
	m.np = fullscreen.NowPlaying{Playing: m.np.Playing}
}

func (m *Model) SetDisplayFromSong(song common.SongInfo) {
	m.displayScreen.SetDisplayFromSong(song)
	m.player.SetTitle(song.Title)
	m.np.Title, m.np.Artist, m.np.Notice, m.np.Failed = song.Title, song.Artist, "", false
}

func (m *Model) UpdatePlayerStatus(status player.Status) {
	m.player.UpdateStatus(status)
	m.np.Playing, m.np.Position, m.np.Length = status.Playing, status.Position, status.Duration
}

func (m *Model) TickPlayer(playing bool) {
	m.player.NextFrame(playing)
}

func (m *Model) TickDisplay() tea.Cmd {
	return m.displayScreen.NextFrame()
}

func (m *Model) TickButtons() {
	m.player.NextButtonFrame()
}

func (m *Model) PressButton(kind player.ButtonKind) tea.Cmd {
	return m.player.HandleButtonPress(kind)
}

func (m *Model) ShowVolume() tea.Cmd {
	return m.player.ShowVolume()
}

func (m *Model) HideVolume() {
	m.player.HideVolume()
}

func (m *Model) StartLoading(kind common.ListKind) tea.Cmd {
	return m.mediaPanel.StartLoading(kind)
}

func (m *Model) SetContent(entities []common.Entity, kind common.ListKind, pagination common.PaginationInfo, request common.MediaRequest) tea.Cmd {
	return m.mediaPanel.SetContent(entities, kind, pagination, request)
}

// SongsChanged reloads the browser's list of playlist's songs: now if it is on
// screen, else when it next is.
func (m *Model) SongsChanged(playlist string) tea.Cmd {
	m.mediaPanel.MarkStale(playlist)
	if !m.IsOpen() {
		return nil
	}
	return m.mediaPanel.ReloadStale()
}

// RefreshRequest is the page on screen as a reload request; see mediapanel.
func (m *Model) RefreshRequest() (common.MediaRequest, bool) {
	if !m.IsOpen() {
		return common.MediaRequest{}, false
	}
	return m.mediaPanel.RefreshRequest()
}

// FilterLoadFailed ends a filter's full load that hit an error.
func (m *Model) FilterLoadFailed(request common.MediaRequest) {
	m.mediaPanel.FilterLoadFailed(request)
}

// TypingActive is true while a text input in the media panel has the keyboard.
func (m *Model) TypingActive() bool {
	return m.IsOpen() && m.mediaPanel.TypingActive()
}

func (m *Model) SetStatus(kind common.ListKind, message string) tea.Cmd {
	return m.mediaPanel.SetStatus(kind, message)
}

func (m *Model) RefreshRecent() tea.Cmd {
	return m.mediaPanel.RefreshRecent()
}

// CloseLibrary closes the side panel (playing a track brings the cassette
// back). Full screen stays: it has its own now-playing bar.
func (m *Model) CloseLibrary() {
	if m.mode == workspace.Side {
		m.mode = workspace.Closed
		m.mediaPanel.ClearRun()
	}
	m.mediaPanel.CloseInfo()
}

// IsOpen is true in side and full screen.
func (m *Model) IsOpen() bool {
	return m.mode != workspace.Closed
}

func (m *Model) InfoOpen() bool {
	return m.mediaPanel.InfoOpen()
}

// SearchFocused reports whether the panel's search input has keyboard focus.
func (m *Model) SearchFocused() bool {
	return m.mediaPanel.SearchFocused()
}

// Selection is the focused list's selected row and its kind; see mediapanel.Selection.
func (m *Model) Selection() (common.Entity, common.ListKind, bool) {
	if m.rightActive() {
		e, ok := m.pinned.Selected()
		return e, common.Tracks, ok
	}
	return m.mediaPanel.Selection()
}

func (m *Model) IsZenMode() bool {
	return m.zenMode
}

// Restyle re-applies the current theme after a live theme change.
func (m *Model) Restyle() {
	m.mediaPanel.Restyle()
	m.player.Restyle()
	m.displayScreen.Restyle()
	m.pinned.Restyle()
}
