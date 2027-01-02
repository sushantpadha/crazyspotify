package app

import (
	"time"

	"github.com/sushantpadha/crazyspotify/ui/v1/settingsmenu"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// noticeDuration is how long a notice stays in the player display before the
// song comes back.
const noticeDuration = 3 * time.Second

// showNotice shows a short message (a confirmation or a refusal) in the player
// display. The song returns after noticeDuration, on the next app tick.
func (m *Model) showNotice(text string) {
	m.mediaCenter.SetDisplay(text)
	m.noticeHeld = false
	m.noticeUntil = m.clock().Add(noticeDuration)
	m.menuStatus(text)
}

// menuStatus repeats a notice inside the settings overlays, which cover the
// player display.
func (m *Model) menuStatus(text string) {
	if m.overlayOpen(settingsmenu.ID) || m.overlayOpen(skinNameOverlayID) {
		m.overlay.SetStatus(text)
	}
}

// showError is showNotice for something that failed: it looks like an error.
func (m *Model) showError(text string) {
	m.mediaCenter.SetError(text)
	m.noticeUntil = m.clock().Add(noticeDuration)
	m.noticeHeld = false
	m.menuStatus(theme.Current().ErrorStyle().Render(text))
}

// holdError is showError for a failure found at startup: a track that loads
// while it runs, such as the resumed one, does not cover it.
func (m *Model) holdError(text string) {
	m.showError(text)
	m.noticeHeld = true
}

// expireNotice brings the song back once the notice has run its time.
func (m *Model) expireNotice() {
	if m.noticeUntil.IsZero() || m.clock().Before(m.noticeUntil) {
		return
	}
	m.noticeUntil, m.noticeHeld = time.Time{}, false
	m.restoreDisplay()
}

// restoreDisplay shows the song, or the idle text when there is none.
func (m *Model) restoreDisplay() {
	if m.songInfo.Title != "" {
		m.mediaCenter.SetDisplayFromSong(m.songInfo)
	} else {
		m.mediaCenter.ResetDisplay()
	}
}

// clock is the time source; tests set Model.now.
func (m *Model) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}
