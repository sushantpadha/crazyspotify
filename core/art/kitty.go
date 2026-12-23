package art

import (
	"bytes"
	"fmt"
	"image"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

// The kitty graphics protocol with Unicode placeholders: the image is sent
// once, out of band, and ordinary cells say where it goes. The cells are text,
// so overlays and redraws need nothing from us. The image id is their
// foreground colour, so it must be 16-255 to survive the 256-colour profile.

// maxSent is the longest side sent, enough for the art slot on a dense screen.
const maxSent = 480

// Transmit is the escape sequence that stores img as image id, to be shown in
// cols by rows placeholder cells. Another image under the same id is replaced.
// The terminal sends no answer.
func Transmit(img image.Image, id, cols, rows int) (string, error) {
	if img == nil || img.Bounds().Empty() {
		return "", fmt.Errorf("no image")
	}
	if w, h := img.Bounds().Dx(), img.Bounds().Dy(); max(w, h) > maxSent {
		long := max(w, h)
		img = resize(img, max(1, w*maxSent/long), max(1, h*maxSent/long), nil)
	}
	var b bytes.Buffer
	err := kitty.EncodeGraphics(&b, img, &kitty.Options{
		Action:           kitty.TransmitAndPut,
		Transmission:     kitty.Direct, // without it nothing is encoded
		Format:           kitty.PNG,
		ID:               id,
		Columns:          cols,
		Rows:             rows,
		VirtualPlacement: true,
		Quite:            2,
		Chunk:            true,
	})
	return b.String(), err
}

// Delete is the escape sequence that frees image id.
func Delete(id int) string {
	return ansi.KittyGraphics(nil, "a=d", "d=I", fmt.Sprintf("i=%d", id), "q=2")
}

// Placeholders is rows lines of cols cells showing image id. Every cell names
// its own row and column, so one still fits when its neighbours are covered.
func Placeholders(id, cols, rows int) string {
	var b strings.Builder
	for row := range rows {
		if row > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "\x1b[38;5;%dm", id)
		for col := range cols {
			b.WriteRune(kitty.Placeholder)
			b.WriteRune(kitty.Diacritic(row))
			b.WriteRune(kitty.Diacritic(col))
		}
		b.WriteString("\x1b[39m")
	}
	return b.String()
}
