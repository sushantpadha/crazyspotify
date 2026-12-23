package app

import (
	"context"
	"image"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/player"
)

// ArtFetcher gets the picture at a cover URL.
type ArtFetcher interface {
	Fetch(ctx context.Context, url string) (image.Image, error)
}

// newArtFetcher is replaced by tests and the demo, which must not use the
// network.
var newArtFetcher = func() ArtFetcher { return art.NewFetcher() }

// artFeature follows the track's cover for ui.cassette: art. It only asks for
// one while that style is on and ui.art_file is unset.
type artFeature struct {
	noFeature
	fetcher ArtFetcher
	uri     string        // the track
	url     string        // its cover, "" for none
	want    string        // the URL asked for; "" while the style is off
	cover   *player.Cover // want's picture, once it is in
	failed  bool          // want could not be fetched
	gen     int           // of the newest fetch; older results are dropped
	cancel  context.CancelFunc
	own     ownArt // ui.art_file, which takes the cover's place
}

type artMsg struct {
	gen int
	img image.Image
	err error
}

func (m *Model) artFeature() *artFeature {
	for _, f := range m.features {
		if a, ok := f.(*artFeature); ok {
			return a
		}
	}
	return nil
}

// picture chooses what the slot shows. nil is the built-in vinyl.
func (a *artFeature) picture() player.Picture {
	if a.own.value != "" {
		return a.own.picture
	}
	if a.cover == nil {
		return nil
	}
	return a.cover
}

// track notes the track now loaded. A source that leaves out the cover of the
// same track does not take it away.
func (a *artFeature) track(m *Model, uri, url string) tea.Cmd {
	if url == "" && uri == a.uri {
		return nil
	}
	if a.failed && uri != a.uri { // the next track tries again
		a.want, a.failed = "", false
	}
	a.uri, a.url = uri, url
	return a.sync(m)
}

// sync brings the fetch and the slot in line with the track and the style.
func (a *artFeature) sync(m *Model) tea.Cmd {
	want, own := "", ""
	if ui := utils.GetConfig().UI; ui.Cassette == utils.CassetteArt {
		if own = ui.ArtFile; own == "" {
			want = a.url
		}
	}
	if want == a.want && own == a.own.value {
		return nil
	}
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	a.gen++
	a.want, a.cover, a.failed = want, nil, false
	load := a.own.set(own, a.gen)
	m.mediaCenter.SetArt(a.picture())
	if load != nil {
		return load
	}
	if want == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	fetcher, gen := a.fetcher, a.gen
	return func() tea.Msg {
		img, err := fetcher.Fetch(ctx, want)
		return artMsg{gen: gen, img: img, err: err}
	}
}

func (a *artFeature) event(m *Model, ev models.PlayerEvent) tea.Cmd {
	if ev.Type != models.EventTypeMetadata || ev.Metadata == nil {
		return nil
	}
	return a.track(m, ev.Metadata.URI, coverURL(ev.Metadata.AlbumCoverURL))
}

func (a *artFeature) msg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		// Unknown keeps the blocks.
		p := msg.Profile
		m.mediaCenter.SetArtRamp(p == colorprofile.NoTTY || p == colorprofile.Ascii || p == colorprofile.ANSI)
	case ownArtMsg:
		if msg.gen != a.gen {
			return nil, true
		}
		if msg.err != nil {
			a.own.warn(m, msg.err)
			return nil, true
		}
		a.own.picture = msg.picture
		m.mediaCenter.SetArt(a.picture())
		return nil, true
	case artMsg:
		if msg.gen != a.gen {
			return nil, true
		}
		a.cancel()
		a.cancel = nil
		if msg.err != nil {
			a.failed = true
			logger.Log.Debug().Err(msg.err).Msg("fetching the cover failed")
			return nil, true
		}
		a.cover = &player.Cover{Image: msg.img}
		m.mediaCenter.SetArt(a.picture())
		return nil, true
	}
	return nil, false
}

func (a *artFeature) ready(m *Model) tea.Cmd { return a.sync(m) }

func coverURL(u *string) string {
	if u == nil {
		return ""
	}
	return *u
}
