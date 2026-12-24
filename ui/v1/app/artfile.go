package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/ui/v1/player"
)

const (
	artFileNotice = "Couldn't load ui.art_file, see the log"
	skinArtNotice = "Couldn't load the skin's art, see the log"
	skinArtPrefix = "skin:"
)

// The built-in pieces ui.art_file can name in place of a path.
var builtinArt = map[string]player.Picture{"vinyl": player.Vinyl{}, "cd": player.CD{}, "block": player.BlockArt()}

// ownArt is the picture of the user's choice.
type ownArt struct {
	value   string         // ui.art_file while the style is on, else ""
	picture player.Picture // nil shows the vinyl
	warned  string         // the value last reported as bad
}

type ownArtMsg struct {
	gen     int
	picture player.Picture
	err     error
}

// set takes a new value, and returns the command that reads it if it is a
// file.
func (o *ownArt) set(value string, gen int) tea.Cmd {
	if value == o.value {
		return nil
	}
	o.value, o.picture = value, nil
	if p, ok := builtinArt[strings.ToLower(value)]; ok {
		o.picture = p
		return nil
	}
	if value == "" {
		return nil
	}
	return func() tea.Msg {
		var file art.File
		var err error
		if strings.HasPrefix(value, skinArtPrefix) {
			file, err = skins.ResolveArt(value)
		} else {
			file, err = art.ReadFile(value)
		}
		switch {
		case err != nil:
			return ownArtMsg{gen: gen, err: err}
		case file.Text != nil:
			return ownArtMsg{gen: gen, picture: file.Text}
		}
		return ownArtMsg{gen: gen, picture: &player.Cover{Image: file.Image}}
	}
}

// forget drops the loaded picture, so that the next set reads the value again
// even when it is the same: a skin saved again keeps its name.
func (o *ownArt) forget() { o.value, o.picture, o.warned = "", nil, "" }

// warn reports a bad file once; the vinyl stays.
func (o *ownArt) warn(m *Model, err error) {
	if o.warned == o.value {
		return
	}
	o.warned = o.value
	// Error, so that it is in the log at the default level.
	logger.Log.Error().Err(err).Str("ui.art_file", o.value).Msg("loading the art file failed")
	if strings.HasPrefix(o.value, skinArtPrefix) {
		m.holdError(skinArtNotice)
		return
	}
	m.holdError(artFileNotice)
}
