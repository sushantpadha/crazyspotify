package app

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sushantpadha/crazyspotify/core/cache"
	corelyrics "github.com/sushantpadha/crazyspotify/core/lyrics"
	coreplayer "github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/spotify"
)

// demoModel skips Init's daemon start and login: the clients are injected.
type demoModel struct{ *Model }

func (d demoModel) Init() tea.Cmd {
	return tea.Batch(func() tea.Msg { return startupCompleteMsg{} }, ticker.StartTicker())
}

func (d demoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := d.Model.Update(msg)
	return d, cmd
}

// RunDemo runs the real UI on injected clients, with no daemon, login or network.
// Only cmd/crazyspotify-demo calls it. A nil lyrics keeps the configured provider.
func RunDemo(p *coreplayer.Player, api *spotify.SpotifyClient, lyrics corelyrics.Provider) error {
	if lyrics != nil {
		newLyricsProvider = func() corelyrics.Provider { return lyrics }
	}
	m := NewModel()
	m.player = p
	m.spotifyClient = cache.New(api, func() time.Time { return m.now() })
	_, err := tea.NewProgram(demoModel{m}).Run()
	m.shutdown()
	return err
}
