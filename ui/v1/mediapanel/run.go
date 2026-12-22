package mediapanel

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/medialist"
)

// Runs: rows selected together in Recent's Played view. The rules are in
// ui/v1/runselect; this file connects them to the list. Anything that leaves
// the view calls ClearRun.

// playedList is Recent's list while it shows Played.
func (m *Model) playedList() (*medialist.Model, bool) {
	l := m.panelForKind(common.Recent).activeList()
	return l, l.Request().Kind == common.GetRecentPlayed
}

// runKey handles m, and x and esc where they mean something for a run.
func (m *Model) runKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	l, played := m.playedList()
	if !played || m.activePanel().kind != common.Recent {
		return nil, false
	}
	cursor, _ := l.SelectedEntity()
	switch {
	case key.Matches(msg, m.keys.SelectRun):
		if l.FilterActive() {
			return l.SetStatus("Clear the filter to select"), true
		}
		m.run.Press(rowKeys(l), cursor.Key)
	case m.run.Active() && key.Matches(msg, m.keys.RemoveSong):
		m.run.Toggle(cursor.Key)
	case m.run.Active() && key.Matches(msg, m.keys.Cancel):
		m.run.Clear()
	default:
		return nil, false
	}
	m.showRun()
	return nil, true
}

// syncRun follows a moved cursor or changed rows.
func (m *Model) syncRun() {
	l, played := m.playedList()
	if !played || !m.run.Active() {
		return
	}
	cursor, _ := l.SelectedEntity()
	m.run.Update(rowKeys(l), cursor.Key)
	m.showRun()
}

// runAfterContent runs after a list was refilled: another Recent view ends the
// run, a refreshed Played gets its marks and title back.
func (m *Model) runAfterContent(request common.MediaRequest) {
	if request.PanelKind == common.Recent && request.Kind != common.GetRecentPlayed {
		m.ClearRun()
		return
	}
	m.syncRun()
}

// showRun puts the run on screen: marks, the title, and no wrapping while live
// (one key would select the whole list).
func (m *Model) showRun() {
	l, played := m.playedList()
	l.SetWrap(!m.run.Live())
	l.SetGutters(func(e common.Entity) medialist.Gutter {
		switch {
		case !m.run.Active():
			return medialist.GutterNone
		case !m.run.Has(e.Key):
			return medialist.GutterOutside
		case m.run.Dropped(e.Key):
			return medialist.GutterDropped
		}
		return medialist.GutterSelected
	})
	if !played {
		return
	}
	title := "Played"
	if m.run.Active() {
		title = fmt.Sprintf("Played, %d selected", m.run.Count())
	}
	l.SetTitle(title)
}

// ClearRun drops the run, if there is one.
func (m *Model) ClearRun() {
	if m.run.Active() {
		m.run.Clear()
		m.showRun()
	}
}

// RunActive is true while there is a run, even with every row dropped.
func (m *Model) RunActive() bool { return m.run.Active() }

// Run is the rows of the run that were not dropped, newest first.
func (m *Model) Run() []common.Entity {
	l, played := m.playedList()
	if !played {
		return nil
	}
	var out []common.Entity
	for _, e := range l.Rows() {
		if m.run.Has(e.Key) && !m.run.Dropped(e.Key) {
			out = append(out, e)
		}
	}
	return out
}

func rowKeys(l *medialist.Model) []string {
	return common.MapSlice(l.Rows(), func(e common.Entity) string { return e.Key })
}
