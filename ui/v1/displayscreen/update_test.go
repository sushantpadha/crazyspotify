package displayscreen

import (
	"testing"

	ansi "github.com/charmbracelet/x/ansi"
	"github.com/dubeyKartikay/lazyspotify/ui/v1/common"
)

func TestScrollTextDoesNotGoBlankAcrossTicks(t *testing.T) {
	m := NewModel()
	m.SetDisplayFromSong(common.SongInfo{
		Title:  "A Very Long Track Title",
		Artist: "A Verbose Artist",
		Album:  "An Even Longer Album Name",
	})

	const width = 12
	frames := len(m.display) * 2
	if frames == 0 {
		t.Fatal("expected non-empty display")
	}

	for i := 0; i < frames; i++ {
		frame := m.scrollText(m.display, width)
		if ansi.StringWidth(frame) == 0 {
			t.Fatalf("blank frame at tick %d with offset %d", i, m.scrollOffset)
		}
		m.NextFrame()
	}
}

func TestScrollStartsWithFirstWordCentred(t *testing.T) {
	m := NewModel()
	m.SetDisplayFromSong(common.SongInfo{Title: "Liked Songs Forever And Ever", Artist: "Someone", Album: "Something"})
	const width = 20
	m.SetSize(width+2, 3)
	got := ansi.Strip(m.scrollText(m.display, width))
	if want := "       Liked"; got[:len(want)] != want {
		t.Fatalf("first frame %q, want it to start with %q", got, want)
	}
	if w := ansi.StringWidth(got); w != width {
		t.Fatalf("frame width %d, want %d", w, width)
	}
	for i := 0; i < 7; i++ {
		m.NextFrame()
	}
	if got := ansi.Strip(m.scrollText(m.display, width)); got[:5] != "Liked" {
		t.Fatalf("after lead-in %q, want it to start with Liked", got)
	}
}
