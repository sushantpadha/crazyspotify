package mediapanel

import tea "charm.land/bubbletea/v2"

// MarkStale notes that playlist's songs changed in every list showing them.
// A hidden list is reloaded by ReloadStale when it is shown again.
func (m *Model) MarkStale(playlist string) {
	for i := range m.panels {
		lists := m.panels[i].lists.Items
		for j := range lists {
			lists[j].MarkStale(playlist)
		}
	}
}

// ReloadStale asks for the visible list again if it is stale, else nil.
func (m *Model) ReloadStale() tea.Cmd {
	req, ok := m.activePanel().activeList().TakeStale()
	if !ok {
		return nil
	}
	return func() tea.Msg { return req }
}
