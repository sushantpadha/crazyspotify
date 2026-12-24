package medialist

import (
	"slices"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/paginator"
	"charm.land/bubbles/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

type State int

const (
	Initialized State = iota
	Loading
	Ready
)

type PaginationState struct {
	CurrentPage int
	TotalPages  int
	TotalItems  int
	HasNext     bool
	HasPrev     bool
	NextCursor  string
	PrevCursor  string
	history     []string
}

type Model struct {
	kind       common.ListKind
	items      []common.Entity
	list       list.Model
	pager      paginator.Model
	width      int
	height     int
	state      State
	pagination PaginationState
	request    common.MediaRequest
	filter     filterState
	fullSrc    []common.Entity // every page, once a filter has fetched them
	wide       bool            // see SetWide
	stale      bool            // edited since it was loaded; see MarkStale
}

// styleList gives l the current theme: the item delegate and the list chrome.
// It starts from a fresh list's styles so a switch back to the default theme
// leaves nothing behind.
func styleList(l *list.Model) {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(theme.Current().Text).PaddingLeft(1)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Foreground(theme.Current().Muted).PaddingLeft(1)
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(theme.Current().Accent).Bold(true).BorderLeft(false).PaddingLeft(1)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(theme.Current().AccentDim).BorderLeft(false).PaddingLeft(1)
	delegate.SetSpacing(1)
	l.SetDelegate(gutterDelegate{delegate})

	styles := list.New(nil, delegate, 0, 0).Styles
	theme.Current().StyleList(&styles)
	styles.Title = styles.Title.MarginLeft(1)
	styles.TitleBar = lipgloss.NewStyle().MarginBottom(1)
	styles.NoItems = styles.NoItems.Foreground(theme.Current().Muted)
	l.Styles = styles
	l.SetSpinner(themedSpinner(styles))
}

// themedSpinner colours the frames themselves: list.Model takes its spinner
// style only when it is built.
func themedSpinner(styles list.Styles) spinner.Spinner {
	sp := spinner.Line
	if !theme.Current().Themed {
		return sp
	}
	frames := make([]string, len(sp.Frames))
	for i, f := range sp.Frames {
		frames[i] = styles.Spinner.Render(f)
	}
	sp.Frames = frames
	return sp
}

// Restyle re-applies the current theme after a live theme change.
func (m *Model) Restyle() {
	styleList(&m.list)
	if m.filter.on { // an open filter's input is rebuilt too, keeping text and focus
		in := newFilterInput()
		in.SetValue(m.filter.input.Value())
		if m.filter.focused {
			in.Focus()
		}
		m.filter.input = in
	}
}

func NewModel(kind common.ListKind) Model {
	listModel := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	styleList(&listModel)
	listModel.SetShowHelp(false)
	listModel.SetShowStatusBar(false)
	listModel.SetShowFilter(false)
	listModel.SetShowPagination(false)
	listModel.DisableQuitKeybindings()
	listModel.InfiniteScrolling = true
	listModel.Title = common.ListTitle(kind)

	pager := paginator.New()
	pager.Type = paginator.Arabic
	pager.TotalPages = 1
	pager.Page = 0

	return Model{
		kind:       kind,
		list:       listModel,
		pager:      pager,
		state:      Initialized,
		request:    common.RootMediaRequestForListKind(kind, ""),
		pagination: PaginationState{CurrentPage: 1, history: []string{""}},
	}
}

func (m *Model) Kind() common.ListKind {
	return m.kind
}

func (m *Model) State() State {
	return m.state
}

func (m *Model) SelectedEntity() (common.Entity, bool) {
	item, ok := m.list.SelectedItem().(listItem)
	if !ok {
		return common.Entity{}, false
	}
	return item.entity, true
}

func (m *Model) Request() common.MediaRequest {
	return m.request
}

func (m *Model) SetTitle(title string) {
	m.list.Title = title
}

func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// MoveSelected swaps the selected row with its neighbour delta places away and
// keeps it selected; the two rows trade positions. False at the ends of the
// list and while a filter is on (the rows shown are not the playlist's order).
func (m *Model) MoveSelected(delta int) bool {
	items := m.list.Items()
	i := m.list.Index()
	j := i + delta
	if m.filter.on || i < 0 || i >= len(items) || j < 0 || j >= len(items) {
		return false
	}
	a, aok := items[i].(listItem)
	b, bok := items[j].(listItem)
	if !aok || !bok {
		return false
	}
	// m.items (what ClearFilter restores) trades the two rows as well. It is
	// copied first: the slice is shared with whoever delivered it.
	index := func(e common.Entity) int {
		return slices.IndexFunc(m.items, func(o common.Entity) bool { return sameEntity(o, e) && o.Pos == e.Pos })
	}
	ia, ib := index(a.entity), index(b.entity)
	a.entity.Pos, b.entity.Pos = b.entity.Pos, a.entity.Pos
	if ia >= 0 && ib >= 0 {
		m.items = slices.Clone(m.items)
		m.items[ia], m.items[ib] = b.entity, a.entity
	}
	m.fullSrc = nil
	items[i], items[j] = b, a
	m.list.SetItems(items)
	m.list.Select(j)
	return true
}
