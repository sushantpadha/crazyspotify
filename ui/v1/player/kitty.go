package player

import "github.com/sushantpadha/crazyspotify/core/art"

// Placed is an image the terminal already holds under ID, drawn as the cells
// that show it.
type Placed struct{ ID int }

func (p Placed) Draw(cols, rows int, _ bool) string { return art.Placeholders(p.ID, cols, rows) }
