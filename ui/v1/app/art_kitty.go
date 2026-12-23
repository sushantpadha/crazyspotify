package app

import (
	"io"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/logger"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/ui/v1/player"
)

// In kitty and Ghostty the art slot shows the real picture; everywhere else,
// and until the image has been sent, it shows blocks. See core/art/kitty.go.

// artImageID is the one image the app holds in the terminal.
const artImageID = 181

type kittyArt struct {
	asked   bool
	colours bool // 256 or more, so the id survives in a cell's colour
	capable bool // the terminal is one that has placeholders

	cover      *player.Cover // on the terminal or on its way
	shown      bool          // cover has been written out
	onTerminal bool          // there is an image to delete
	sent       bool          // an image was ever sent; see releaseImage
	seq        int           // of the newest send; older ones are dropped
	w, h       int           // the window size at that send
}

type kittyEncodedMsg struct {
	seq  int
	data string
	err  error
}

type kittyShownMsg struct{ seq int }

// multiplexed reports tmux or screen, which answer for the terminal and do not
// pass images through by default.
func multiplexed() bool {
	term := os.Getenv("TERM")
	return os.Getenv("TMUX") != "" || os.Getenv("STY") != "" ||
		strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen")
}

// hasPlaceholders reads the answer to the terminal version query. Terminals are
// allowed by name: some answer the graphics query and lack placeholders.
func hasPlaceholders(version string) bool {
	if len(version) > 64 {
		return false
	}
	if version == "ghostty" || strings.HasPrefix(version, "ghostty ") {
		return true
	}
	v, ok := strings.CutPrefix(version, "kitty(") // kitty(0.32.2)
	if !ok {
		return false
	}
	v, ok = strings.CutSuffix(v, ")")
	parts := strings.Split(v, ".")
	if !ok || len(parts) < 2 {
		return false
	}
	major, err1 := strconv.ParseUint(parts[0], 10, 16)
	minor, err2 := strconv.ParseUint(parts[1], 10, 16)
	return err1 == nil && err2 == nil && (major > 0 || minor >= 28)
}

// images reports whether the slot should show a real image now.
func (k *kittyArt) images() bool {
	cfg := utils.GetConfig().UI
	return k.capable && k.colours && cfg.Cassette == utils.CassetteArt && cfg.ArtMode != utils.ArtBlocks
}

// show puts the chosen picture in the slot, sending or deleting the terminal's
// image to match.
func (a *artFeature) show(m *Model) tea.Cmd {
	k := &a.kitty
	p := a.picture()
	if !k.images() {
		m.mediaCenter.SetArt(p)
		return k.drop()
	}
	cover, ok := p.(*player.Cover)
	switch {
	case !ok:
		m.mediaCenter.SetArt(p)
		return nil
	case cover == k.cover && k.shown:
		m.mediaCenter.SetArt(player.Placed{ID: artImageID})
		return nil
	}
	m.mediaCenter.SetArt(cover) // blocks until it has been sent
	if cover == k.cover {
		return nil
	}
	k.cover, k.shown = cover, false
	return k.send(m)
}

// send encodes the cover off the update loop.
func (k *kittyArt) send(m *Model) tea.Cmd {
	k.seq++
	k.w, k.h = m.width, m.height
	seq, img := k.seq, k.cover.Image
	return func() tea.Msg {
		data, err := art.Transmit(img, artImageID, player.ArtCols, player.ArtRows)
		return kittyEncodedMsg{seq: seq, data: data, err: err}
	}
}

// drop frees the terminal's image, if there is one.
func (k *kittyArt) drop() tea.Cmd {
	k.cover, k.shown = nil, false
	k.seq++
	if !k.onTerminal {
		return nil
	}
	k.onTerminal = false
	return tea.Raw(art.Delete(artImageID))
}

// tick sends the image again after a size change, where the terminal may have
// lost it: at most once a tick while the window edge is being dragged.
func (a *artFeature) tick(m *Model) tea.Cmd {
	k := &a.kitty
	if !k.shown || !k.images() || (k.w == m.width && k.h == m.height) {
		return nil
	}
	return k.send(m)
}

func (a *artFeature) kittyMsg(m *Model, msg tea.Msg) (tea.Cmd, bool) {
	k := &a.kitty
	switch msg := msg.(type) {
	case tea.TerminalVersionMsg:
		k.capable = !multiplexed() && hasPlaceholders(msg.Name)
		return a.show(m), true
	case kittyEncodedMsg:
		if msg.seq != k.seq {
			return nil, true
		}
		if msg.err != nil {
			logger.Log.Debug().Err(msg.err).Msg("encoding the cover failed")
			return nil, true
		}
		k.onTerminal, k.sent = true, true
		seq := msg.seq
		return tea.Sequence(tea.Raw(msg.data), func() tea.Msg { return kittyShownMsg{seq} }), true
	case kittyShownMsg:
		if msg.seq != k.seq {
			return nil, true
		}
		k.shown = true
		return a.show(m), true
	}
	return nil, false
}

// askTerminal asks for the terminal's name once, whatever the style, so that
// switching the style on later works.
func (a *artFeature) askTerminal() tea.Cmd {
	if a.kitty.asked || !a.kitty.colours || multiplexed() {
		return nil
	}
	a.kitty.asked = true
	return tea.RequestTerminalVersion
}

// releaseImage frees the terminal's image. It runs once the program has stopped,
// so it covers every way out: a key, a signal, an error. kitty keeps images per
// screen and Bubble Tea has left the alternate one by now, so this goes back to
// it (mode 47 does not clear it). The first delete is for a transmission that
// was still queued and landed on this screen.
func (m *Model) releaseImage(w io.Writer) {
	a := m.artFeature()
	if a == nil || !a.kitty.sent {
		return
	}
	del := art.Delete(artImageID)
	_, _ = io.WriteString(w, del+"\x1b[?47h"+del+"\x1b[?47l")
}
