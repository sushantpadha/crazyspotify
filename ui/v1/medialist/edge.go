package medialist

import (
	"slices"

	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

// What a song move across a page edge needs from the list.

// Page is the number of the page on screen, from 1.
func (m *Model) Page() int { return m.pagination.CurrentPage }

// EdgeRow is the last row of the page (down) or its first one.
func (m *Model) EdgeRow(down bool) (common.Entity, bool) {
	items := m.list.Items()
	if len(items) == 0 {
		return common.Entity{}, false
	}
	i := 0
	if down {
		i = len(items) - 1
	}
	li, ok := items[i].(listItem)
	return li.entity, ok
}

// TakeRow puts e in the row holding its playlist position and selects it.
// False when no row has that position.
func (m *Model) TakeRow(e common.Entity) bool {
	at := func(o common.Entity) bool { return o.Pos == e.Pos }
	items := m.list.Items()
	for i, it := range items {
		if li, ok := it.(listItem); !ok || !at(li.entity) {
			continue
		}
		if j := slices.IndexFunc(m.items, at); j >= 0 {
			m.items = slices.Clone(m.items)
			m.items[j] = e
		}
		m.fullSrc = nil
		items[i] = listItem{entity: e, wide: m.wide}
		m.list.SetItems(items)
		m.list.Select(i)
		return true
	}
	return false
}
