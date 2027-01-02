package app

import (
	"errors"
	"io"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sushantpadha/crazyspotify/core/cache"
	"github.com/sushantpadha/crazyspotify/core/launch"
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
// covers stands in for the cover fetcher and is required.
func RunDemo(p *coreplayer.Player, api *spotify.SpotifyClient, lyrics corelyrics.Provider, covers ArtFetcher, start launch.Request) error {
	if lyrics != nil {
		newLyricsProvider = func() corelyrics.Provider { return lyrics }
	}
	newArtFetcher = func() ArtFetcher { return covers }
	m := NewModel()
	m.player = p
	m.spotifyClient = cache.New(api, func() time.Time { return m.now() })
	m.playAtStart(start)
	_, err := tea.NewProgram(demoModel{m}).Run()
	m.releaseImage(os.Stdout)
	m.shutdown()
	return err
}

// smokeModel quits as soon as startup has finished and the first frame is drawn.
type smokeModel struct {
	demoModel
	frame string
}

func (s *smokeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := s.demoModel.Update(msg)
	if s.playerReady {
		s.frame = s.View().Content
		return s, tea.Quit
	}
	return s, cmd
}

// SmokeDemo starts the real UI on injected clients without a terminal, renders
// one frame at w x h and quits. It returns that frame, escapes included.
func SmokeDemo(p *coreplayer.Player, api *spotify.SpotifyClient, lyrics corelyrics.Provider, covers ArtFetcher, w, h int) (string, error) {
	if lyrics != nil {
		newLyricsProvider = func() corelyrics.Provider { return lyrics }
	}
	newArtFetcher = func() ArtFetcher { return covers }
	m := NewModel()
	m.player = p
	m.spotifyClient = cache.New(api, func() time.Time { return m.now() })
	sm := &smokeModel{demoModel: demoModel{m}}
	_, err := tea.NewProgram(sm, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithWindowSize(w, h)).Run()
	m.shutdown()
	if err == nil && sm.frame == "" {
		err = errors.New("no frame was rendered")
	}
	return sm.frame, err
}
