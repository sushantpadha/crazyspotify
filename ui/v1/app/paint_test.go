package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	uiauth "github.com/sushantpadha/crazyspotify/ui/v1/auth"
	"github.com/sushantpadha/crazyspotify/ui/v1/theme"
)

// screens are every way View can return.
var screens = []struct {
	name string
	w, h int
	set  func(h *harness)
}{
	{"main", 120, 40, func(h *harness) { h.Emit(testSongEvent()) }},
	{"too small", 20, 5, func(h *harness) {}},
	{"fatal", 80, 24, func(h *harness) { h.m.setFatalError(errors.New("boom")) }},
	{"startup", 80, 24, func(h *harness) { h.m.startup.Begin(time.Now()) }},
	{"crash", 100, 40, func(h *harness) { h.Send(crashMsg()) }},
	{"pairing", 100, 30, func(h *harness) {
		h.m.deviceAuth = &models.DeviceAuth{URL: "https://spotify.com/pair", Code: "ABC123", ExpiresAt: time.Now().Add(time.Minute)}
	}},
	{"login", 100, 30, func(h *harness) { h.m.authModel.SetState(uiauth.Authenticating) }},
	{"paste", 100, 30, func(h *harness) {
		h.m.authModel.SetState(uiauth.Authenticating)
		h.m.authModel.Authenticator().AuthServer.Started.Store(true)
		h.Key("p")
	}},
}

// Themes with a background paint it, and their text colour, on every screen;
// the others leave the terminal's own colours.
func TestViewColours(t *testing.T) {
	kept := []string{utils.ThemeDefault, utils.ThemeGruvbox, utils.ThemeMono}
	for _, name := range utils.ThemeNames() {
		for _, sc := range screens {
			t.Run(name+"/"+sc.name, func(t *testing.T) {
				useTheme(t, name)
				h := newHarness(t, sc.w, sc.h)
				sc.set(h)
				th := theme.Builtin(name)
				v := h.m.View()
				if slices.Contains(kept, name) {
					if v.BackgroundColor != nil || v.ForegroundColor != nil {
						t.Fatalf("view sets %v on %v", v.ForegroundColor, v.BackgroundColor)
					}
					return
				}
				if v.BackgroundColor != th.Background || v.ForegroundColor != th.Text {
					t.Fatalf("view is %v on %v, want %v on %v", v.ForegroundColor, v.BackgroundColor, th.Text, th.Background)
				}
			})
		}
	}
}

// Bubble Tea resets the terminal's colours when a view stops setting them.
func TestSwitchingToDefaultClearsViewColours(t *testing.T) {
	useTheme(t, "catppuccin-latte")
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	if h.m.View().BackgroundColor == nil {
		t.Fatal("latte does not paint")
	}
	h.openSettings()
	for range slices.Index(utils.ThemeNames(), "catppuccin-latte") {
		h.Key("h")
	}
	if got := theme.Current().Name; got != utils.ThemeDefault {
		t.Fatalf("theme is %q", got)
	}
	if v := h.m.View(); v.BackgroundColor != nil || v.ForegroundColor != nil {
		t.Fatalf("still sets %v on %v", v.ForegroundColor, v.BackgroundColor)
	}
}
