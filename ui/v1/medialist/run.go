package medialist

import (
	"io"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/textutil"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// Gutter is a row's place in a run selection, drawn in a column left of it.
type Gutter int

const (
	GutterNone    Gutter = iota // no run: rows look as usual
	GutterOutside               // a run is on, this row is not in it
	GutterSelected
	GutterDropped // inside the run, but left out
)

// Rows is the entities of the rows on screen, in order.
func (m *Model) Rows() []common.Entity {
	items := m.list.Items()
	rows := make([]common.Entity, 0, len(items))
	for _, it := range items {
		if li, ok := it.(listItem); ok {
			rows = append(rows, li.entity)
		}
	}
	return rows
}

// SetGutters gives every row the gutter of returns for it.
func (m *Model) SetGutters(of func(common.Entity) Gutter) {
	items := m.list.Items()
	for i, it := range items {
		if li, ok := it.(listItem); ok {
			li.gutter = of(li.entity)
			items[i] = li
		}
	}
	m.list.SetItems(items)
}

// SetWrap turns moving past either end of the list into jumping to the other.
func (m *Model) SetWrap(on bool) { m.list.InfiniteScrolling = on }

// gutterDelegate draws the gutter of a run; rows without one are the default's.
type gutterDelegate struct{ list.DefaultDelegate }

// cutItem is a row already truncated to leave room for the gutter.
type cutItem struct{ title, desc string }

func (i cutItem) Title() string       { return i.title }
func (i cutItem) Description() string { return i.desc }
func (i cutItem) FilterValue() string { return i.title }

// Render takes d by value, so the style changes last for this row only.
func (d gutterDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	li, ok := item.(listItem)
	if !ok || li.gutter == GutterNone {
		d.DefaultDelegate.Render(w, m, index, item)
		return
	}
	s := &d.Styles
	// The marker takes the first column, so names stay aligned across rows.
	blank := func(st lipgloss.Style) lipgloss.Style { return st.PaddingLeft(2) }
	bar := func(st lipgloss.Style, mark string) lipgloss.Style {
		return st.PaddingLeft(1).
			Border(lipgloss.Border{Left: mark}, false, false, false, true).
			BorderForeground(theme.Current().Accent)
	}
	title, desc := blank, blank
	switch li.gutter {
	case GutterSelected:
		title = func(st lipgloss.Style) lipgloss.Style { return bar(st, "▌") }
		desc = title
	case GutterDropped:
		title = func(st lipgloss.Style) lipgloss.Style { return bar(st, "-").BorderForeground(theme.Current().Muted) }
	}
	s.NormalTitle, s.SelectedTitle = title(s.NormalTitle), title(s.SelectedTitle)
	s.NormalDesc, s.SelectedDesc = desc(s.NormalDesc), desc(s.SelectedDesc)
	width := max(0, m.Width()-2)
	d.DefaultDelegate.Render(w, m, index, cutItem{textutil.Truncate(li.Title(), width), textutil.Truncate(li.Description(), width)})
}
