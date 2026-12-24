package app

import (
	"strings"
	"testing"

	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

// switchTheme picks name in the , menu and closes it.
func (h *harness) switchTheme(name string) {
	h.t.Helper()
	h.openSettings()
	for i := 0; utils.GetConfig().Theme.Name != name; i++ {
		if i == len(utils.ThemeNames()) {
			h.t.Fatalf("theme %q not reached from the menu", name)
		}
		h.Key("l")
	}
	h.Key("esc")
}

func longSong(h *harness) {
	ev := testSongEvent()
	ev.Metadata.Name = strings.Repeat("A Very Long Song Name ", 6)
	h.Emit(ev)
}

// Switching theme live gives the same bytes as starting in that theme: nothing
// keeps the colours it was rendered with.
func TestLiveThemeSwitchMatchesFreshStart(t *testing.T) {
	type scene struct {
		name  string
		setup func(t *testing.T)
		drive func(h *harness)
		after func(h *harness) // run after the switch, on both
	}
	scenes := []scene{
		{name: "start", drive: func(*harness) {}},
		{name: "art_vinyl", setup: withArt, drive: func(h *harness) { h.Emit(testSongEvent()) }},
		{name: "art_cover", setup: withArt, drive: func(h *harness) { h.Emit(coverSong("spotify:track:a", coverA)) }},
		{name: "art_cd", setup: withOwnArt(func(*testing.T) string { return "cd" }), drive: func(*harness) {}},
		{name: "art_own_image", setup: withOwnArt(pngPath), drive: func(*harness) {}},
		{name: "art_own_text", setup: withOwnArt(func(t *testing.T) string { return artPath(t, "cat.ans", artDrawing) }), drive: func(*harness) {}},
		{name: "marquee", drive: func(h *harness) {
			longSong(h)
			for range 40 {
				h.Send(ticker.TickMsg{})
			}
		}},
		{name: "notice", drive: func(h *harness) { h.Emit(testSongEvent()); h.m.showNotice("Added to queue") }},
		{name: "error", drive: func(h *harness) { h.Emit(testSongEvent()); h.m.showError("Couldn't skip") }},
		{name: "info", drive: func(h *harness) { h.Emit(testSongEvent()); h.Key("P"); h.Key("i") }},
		{name: "filter", drive: func(h *harness) { h.Emit(testSongEvent()); h.Key("P"); h.Key("f"); h.typeText("1"); h.Key("enter") }},
		{name: "search", drive: func(h *harness) { h.Key("P"); h.Key("/"); h.typeText("x"); h.Key("enter") }},
		{name: "help", drive: func(h *harness) { h.Emit(testSongEvent()); h.Key("?") }},
		{name: "full", drive: func(h *harness) { h.Emit(testSongEvent()); h.Key("P"); h.Key("t"); h.Key("P") }},
		{name: "recent", drive: func(h *harness) { h.Emit(testSongEvent()); h.openRecent() }},
		{name: "queue", drive: func(h *harness) { h.Emit(testSongEvent()) }, after: func(h *harness) { h.Key("Q") }},
		{name: "settings", drive: func(h *harness) { h.Emit(testSongEvent()) }, after: func(h *harness) { h.Key(",") }},
	}
	for _, sc := range themeScenes {
		if sc.name != "overlay" && sc.name != "panel" { // the overlay and the focused filter take the , key
			scenes = append(scenes, scene{name: "theme_" + sc.name, setup: sc.setup, drive: sc.drive})
		}
	}

	themes := []struct{ from, to string }{
		{utils.ThemeDefault, utils.ThemeCatppuccinLatte},
		{utils.ThemeDefault, utils.ThemeMono},
		{utils.ThemeCatppuccinLatte, utils.ThemeDefault},
	}
	for _, th := range themes {
		for _, sc := range scenes {
			t.Run(th.from+"_"+th.to+"/"+sc.name, func(t *testing.T) {
				if sc.setup != nil {
					sc.setup(t)
				}
				run := func(t *testing.T, start string, switchTo string) string {
					cfg := utils.GetConfig()
					cfg.Theme = utils.ThemeConfig{Name: start}
					t.Cleanup(utils.SetConfig(cfg))
					h := newHarness(t, 120, 40)
					sc.drive(h)
					if switchTo != "" {
						h.switchTheme(switchTo)
					}
					if sc.after != nil {
						sc.after(h)
					}
					return h.rawView()
				}
				var want string
				t.Run("fresh", func(t *testing.T) { want = run(t, th.to, "") })
				got := run(t, th.from, th.to)
				if got == want {
					return
				}
				g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
				for i := range min(len(g), len(w)) {
					if g[i] != w[i] {
						t.Fatalf("row %d differs from a fresh start:\n got %q\nwant %q", i, g[i], w[i])
					}
				}
				t.Fatalf("got %d rows, want %d", len(g), len(w))
			})
		}
	}
}
