package player

import (
	"image"

	"charm.land/lipgloss/v2"
	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// The art style fills the classic cassette's size, so no layout changes: a
// square picture with the status row under it.
const (
	ArtCols = 24
	ArtRows = 12

	cassetteCols = 44
)

// Picture is something the art slot can show. Draw returns rows lines of cols
// cells. With ramp the terminal has 16 colours or fewer. The result is cached
// by the value of the picture, so implementations must be comparable.
type Picture interface {
	Draw(cols, rows int, ramp bool) string
}

// Cover is a fetched or loaded image.
type Cover struct{ Image image.Image }

func (c *Cover) Draw(cols, rows int, ramp bool) string {
	t := theme.Current()
	switch {
	case !ramp:
		return art.Blocks(c.Image, cols, rows, t.Background)
	case t.Light():
		return art.InvertedRamp(c.Image, cols, rows, t.Background)
	}
	return art.Ramp(c.Image, cols, rows, t.Background)
}

// artKey is everything a drawn picture depends on. The config generation stands
// for the theme.
type artKey struct {
	picture    Picture
	cols, rows int
	ramp       bool
	config     uint64
}

type artSlot struct {
	picture Picture // nil for the vinyl
	ramp    bool
	key     artKey
	drawn   string // for key; drawing is too slow for every frame
}

// SetArt chooses the picture; nil shows the vinyl.
func (m *Model) SetArt(p Picture) { m.art.picture = p }

// SetArtRamp draws with characters instead of colour blocks.
func (m *Model) SetArtRamp(ramp bool) { m.art.ramp = ramp }

func artStyle() bool { return utils.GetConfig().UI.Cassette == utils.CassetteArt }

func (s *artSlot) draw(cols, rows int) string {
	picture := s.picture
	if picture == nil {
		picture = Vinyl{}
	}
	key := artKey{picture, cols, rows, s.ramp, utils.ConfigGeneration()}
	if key != s.key {
		s.key, s.drawn = key, picture.Draw(cols, rows, s.ramp)
	}
	return s.drawn
}

// artView is the picture over the player's status, as wide as the cassette.
func (m *Model) artView() string {
	center := lipgloss.NewStyle().Width(cassetteCols).Align(lipgloss.Center)
	return lipgloss.JoinVertical(lipgloss.Left,
		center.Render(m.art.draw(ArtCols, ArtRows)),
		center.Render(cassetteStatusIndicator(m.cassette.playerStatus)))
}
