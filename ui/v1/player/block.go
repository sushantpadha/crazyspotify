package player

import (
	"image"
	"image/color"
	"sync"
)

// blockSize is the side of the block drawing in pixels. Half blocks give one
// pixel per cell column and two per cell row, so it fills the 24x12 art slot
// with no scaling.
const blockSize = 24

// blockScale makes the image kitty gets: each pixel becomes a square of this
// side, so the terminal shrinks a crisp picture and nothing is blurred up.
const blockScale = 20

// blockColours are fixed, so the block looks the same in every theme.
var blockColours = map[byte]color.RGBA{
	'G': {0x8f, 0xcb, 0x68, 0xff}, // grass
	'D': {0x3f, 0x6b, 0x35, 0xff}, // dark grass
	'O': {0xee, 0x95, 0x60, 0xff}, // earth
	'S': {0xc8, 0x75, 0x45, 0xff}, // earth speckle
	'B': {0x0d, 0x13, 0x22, 0xff}, // cassette window
	'Y': {0xf0, 0xca, 0x62, 0xff}, // reel
	'U': {0x7f, 0xd4, 0xe8, 0xff}, // tape
}

// blockRows is a grass-topped block with a dark cassette window and two gold
// reels, drawn by hand.
var blockRows = [blockSize]string{
	"GGGGGGGGGGGGGGGGGGGGGGGG",
	"GGDGGGGGGGGDGGGGGGGGDGGG",
	"GGGGGGDGGGGGGGGGGDGGGGGG",
	"GGGGGGGGGGGDGGGGGGGGGGDG",
	"GGGDGGGGGGGGGGGDGGGGGGGG",
	"GGGGGOOGGGGGGGGOOGGGGGOO",
	"GGOOOOOOOOGGOOOOOOOGGOOO",
	"OOOOSOOOOOOOOOOOOOOOSOOO",
	"OOOOBBBBBBBBBBBBBBBBOOOO",
	"OOOBBBBBBBBBBBBBBBBBBOOO",
	"OOOBBBBBBBBBBBBBBBBBBOOO",
	"OOOBBYYYYBBBBBBYYYYBBOOO",
	"OOOBYYYYYYBBBBYYYYYYBOOO",
	"OOOBYYBBYYUUUUYYBBYYBOOO",
	"OOOBYYBBYYUUUUYYBBYYBOOO",
	"OOOBYYYYYYBBBBYYYYYYBOOO",
	"OOOBBYYYYBBBBBBYYYYBBOOO",
	"OOOBBBBBBBBBBBBBBBBBBOOO",
	"OOOBBBBBBBBBBBBBBBBBBOOO",
	"OOOOBBBBBBBBBBBBBBBBOOOO",
	"OSOOOOOOOOOOOOOOOOOOOSOO",
	"OOOOOOOOSOOOOOOOOOSOOOOO",
	"OOOOOSOOOOOOOOOOOOOOOOSO",
	"OOOOOOOOOOOOOOOOOOOOOOOO",
}

// blockArt is built once; it is the same *Cover each time, so the picture
// cache and the kitty sender see one value.
var blockArt = sync.OnceValue(func() *Cover {
	img := image.NewRGBA(image.Rect(0, 0, blockSize*blockScale, blockSize*blockScale))
	for y, row := range blockRows {
		for x := range row {
			c := blockColours[row[x]]
			for dy := range blockScale {
				for dx := range blockScale {
					img.SetRGBA(x*blockScale+dx, y*blockScale+dy, c)
				}
			}
		}
	}
	return &Cover{Image: img}
})

// BlockArt is the built-in `block` piece. It is a Cover, so it takes the same
// path as a fetched cover: half blocks, an ASCII ramp at 16 colours, and the
// kitty image.
func BlockArt() *Cover { return blockArt() }
