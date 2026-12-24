package mediapanel

// Restyle re-applies the current theme to everything built at construction:
// panel styles, the search input, every list in every panel's stack and the
// info strip.
func (m *Model) Restyle() {
	m.styles = defaultStyles()
	in := newSearchInput()
	in.SetValue(m.searchInput.Value())
	in.SetWidth(m.searchInput.Width())
	if m.searchInput.Focused() {
		in.Focus()
	}
	m.searchInput = in
	for i := range m.panels {
		for j := range m.panels[i].lists.Items {
			m.panels[i].lists.Items[j].Restyle()
		}
	}
	m.infoSelection = "" // the info strip holds rendered text; redo it, keeping its scroll
	m.syncInfoContent(false)
}

// Shell is the empty bordered box of a w x h column, styled like the panel.
func Shell(w, h int) string {
	return panelStyle().Width(w).Height(h).Render("")
}
