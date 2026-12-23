package fullscreen

import (
	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/medialist"
)

// Pinned is the right column: the target playlist's tracks.
type Pinned struct {
	URI, Name string
	list      medialist.Model
}

// Set pins a playlist and empties the list until its tracks arrive.
func (p *Pinned) Set(uri, name string) {
	p.URI, p.Name = uri, name
	p.list = medialist.NewModel(common.Tracks)
	p.list.SetWide(true)
	p.list.SetTitle("Tracks")
}

func (p *Pinned) StartLoading() tea.Cmd { return p.list.StartLoading() }

func (p *Pinned) SetContent(entities []common.Entity) tea.Cmd {
	return p.list.SetContent(entities, common.Tracks)
}

func (p *Pinned) Append(entities []common.Entity) tea.Cmd { return p.list.Append(entities) }

func (p *Pinned) SetWrap(on bool) { p.list.SetWrap(on) }

func (p *Pinned) RowsBelow() int { return p.list.RowsBelow() }

func (p *Pinned) Update(msg tea.Msg) tea.Cmd { return p.list.Update(msg) }

func (p *Pinned) MoveSelected(delta int) bool { return p.list.MoveSelected(delta) }

func (p *Pinned) Selected() (common.Entity, bool) { return p.list.SelectedEntity() }

// View is the list for a column w x h outside, border included; the caller
// draws it one cell in from the corner, under the title row.
func (p *Pinned) View(w, h int) string {
	p.list.SetSize(w, h-1)
	return p.list.View()
}

// Restyle re-applies the current theme to the list.
func (p *Pinned) Restyle() { p.list.Restyle() }
