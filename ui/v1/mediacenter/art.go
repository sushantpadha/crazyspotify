package mediacenter

import "github.com/sushantpadha/crazyspotify/ui/v1/player"

// SetArt and SetArtRamp pass the art style's picture on to the player.
func (m *Model) SetArt(p player.Picture) { m.player.SetArt(p) }

func (m *Model) SetArtRamp(ramp bool) { m.player.SetArtRamp(ramp) }
