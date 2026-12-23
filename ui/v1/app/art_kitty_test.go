package app

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/sushantpadha/crazyspotify/core/art"
	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const kittyName = "kitty(0.32.2)"

// outsideMux keeps the machine's own tmux or screen out of the test.
func outsideMux(t *testing.T) {
	t.Helper()
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	t.Setenv("TERM", "xterm-kitty")
}

// kittyHarness is an art-style app that a terminal has answered.
func kittyHarness(t *testing.T, profile colorprofile.Profile, name string) *harness {
	t.Helper()
	h := newHarness(t, 80, 24)
	h.Send(tea.ColorProfileMsg{Profile: profile})
	h.Send(tea.TerminalVersionMsg{Name: name})
	return h
}

// sent drains the graphics commands written since the last call.
func (h *harness) sent() (transmits, deletes int) {
	for _, s := range h.log {
		switch {
		case strings.HasPrefix(s, "raw:\x1b_Ga=d,"):
			deletes++
		case strings.HasPrefix(s, "raw:\x1b_G"):
			transmits++
			if _, payload, _ := strings.Cut(s, ";"); len(payload) < 16 {
				h.t.Fatalf("empty payload: %q", s)
			}
		}
	}
	h.log = nil
	return transmits, deletes
}

func (h *harness) assertSent(transmits, deletes int) {
	h.t.Helper()
	if tr, del := h.sent(); tr != transmits || del != deletes {
		h.t.Fatalf("sent %d images and %d deletes, want %d and %d", tr, del, transmits, deletes)
	}
}

func (h *harness) placeholders() int {
	return strings.Count(h.rawView(), string(kitty.Placeholder))
}

func (h *harness) assertImage() {
	h.t.Helper()
	if n := h.placeholders(); n != 24*12 || !strings.Contains(h.rawView(), "38;5;") {
		h.t.Fatalf("%d placeholder cells:\n%s", n, h.View())
	}
}

func (h *harness) assertBlocks() {
	h.t.Helper()
	if h.placeholders() != 0 || !(h.shows(colourA) || h.shows(colourB)) {
		h.t.Fatalf("want blocks:\n%s", h.View())
	}
}

func TestKittyDetection(t *testing.T) {
	for _, tc := range []struct {
		name    string
		profile colorprofile.Profile
		env     map[string]string
		mode    string
		want    bool
	}{
		{name: "kitty(0.32.2)", want: true},
		{name: "kitty(0.28.0)", want: true},
		{name: "kitty(1.0.0)", want: true},
		{name: "kitty(0.32.2)", profile: colorprofile.ANSI256, want: true},
		{name: "ghostty 1.3.0", want: true},
		{name: "ghostty", want: true},
		{name: "kitty(0.27.1)"},
		{name: "kitty"},
		{name: "kitty()"},
		{name: "kitty(0.32"},
		{name: "kitty(x.y.z)"},
		{name: "kitty(-1.99)"},
		{name: "kitty(0.99999999999999999999)"},
		{name: "kitty(0.32.2)" + strings.Repeat("x", 200)},
		{name: "kittyx(0.32.2)"},
		{name: "ghosttyish 1.0"},
		{name: "VTE(7600)"},
		{name: "XTerm(390)"},
		{name: "tmux 3.4"},
		{name: ""},
		{name: "kitty(0.32.2)", profile: colorprofile.ANSI},
		{name: "kitty(0.32.2)", env: map[string]string{"TMUX": "/tmp/tmux-0/default,1,0"}},
		{name: "kitty(0.32.2)", env: map[string]string{"STY": "1.pts-0.host"}},
		{name: "kitty(0.32.2)", env: map[string]string{"TERM": "screen-256color"}},
		{name: "kitty(0.32.2)", env: map[string]string{"TERM": "tmux-256color"}},
		{name: "kitty(0.32.2)", mode: utils.ArtBlocks},
	} {
		t.Run(fmt.Sprintf("%.20q %v %v %s", tc.name, tc.profile, tc.env, tc.mode), func(t *testing.T) {
			outsideMux(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			withArt(t)
			if tc.mode != "" {
				cfg := utils.GetConfig()
				cfg.UI.ArtMode = tc.mode
				t.Cleanup(utils.SetConfig(cfg))
			}
			if tc.profile == 0 {
				tc.profile = colorprofile.TrueColor
			}
			h := kittyHarness(t, tc.profile, tc.name)
			h.Emit(coverSong("spotify:track:a", coverA))
			if got := h.placeholders() > 0; got != tc.want {
				t.Fatalf("image = %v, want %v", got, tc.want)
			}
			if tr, _ := h.sent(); (tr == 1) != tc.want {
				t.Fatalf("%d transmissions", tr)
			}
		})
	}
}

// The terminal is asked once, at start, whatever the style; not where the
// answer could not be used.
func TestKittyAsksTheTerminalOnce(t *testing.T) {
	ask := func(p colorprofile.Profile) tea.Cmd {
		h := newHarness(t, 80, 24)
		_, cmd := h.m.Update(tea.ColorProfileMsg{Profile: p})
		if _, again := h.m.Update(tea.ColorProfileMsg{Profile: p}); asksVersion(again) {
			t.Fatal("asked twice")
		}
		return cmd
	}
	outsideMux(t)
	if !asksVersion(ask(colorprofile.TrueColor)) {
		t.Fatal("not asked")
	}
	if asksVersion(ask(colorprofile.ANSI)) {
		t.Fatal("asked with 16 colours")
	}
	t.Setenv("TMUX", "x")
	if asksVersion(ask(colorprofile.TrueColor)) {
		t.Fatal("asked inside tmux")
	}
}

func asksVersion(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			if asksVersion(c) {
				return true
			}
		}
		return false
	default:
		return msg == tea.RequestTerminalVersion()
	}
}

func TestKittySendsThenShows(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	h.assertVinyl()
	h.Emit(coverSong("spotify:track:a", coverA))
	h.assertSent(1, 0)
	h.assertImage()

	h.Emit(coverSong("spotify:track:a", coverA)) // nothing changed
	h.assertSent(0, 0)

	h.Emit(coverSong("spotify:track:b", coverB))
	h.assertSent(1, 0) // same id, so it replaces
	h.assertImage()
}

// Until the image has gone out the slot is blocks, and between tracks no
// placeholder is left to show the old cover.
func TestKittyNoPlaceholdersBeforeTheImage(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	fetch := h.held("spotify:track:a", coverA)
	_, encode := h.m.Update(fetch())
	h.assertBlocks()
	_, send := h.m.Update(encode())
	h.assertBlocks()
	h.run(send)
	h.assertSent(1, 0)
	h.assertImage()

	h.held("spotify:track:b", coverB)
	if h.placeholders() != 0 {
		t.Fatal("placeholders while the next cover loads")
	}
}

// A slow encode of the last track's cover must not overwrite this one's.
func TestKittyStaleEncodeIsDropped(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	_, encodeA := h.m.Update(h.held("spotify:track:a", coverA)())
	h.Emit(coverSong("spotify:track:b", coverB))
	h.assertSent(1, 0)
	h.run(encodeA)
	h.assertSent(0, 0)
	h.assertImage()
}

func TestKittyAnswerAfterTheCover(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := newHarness(t, 80, 24)
	h.Send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	h.Emit(coverSong("spotify:track:a", coverA))
	h.assertBlocks()
	h.assertSent(0, 0)
	h.Send(tea.TerminalVersionMsg{Name: kittyName})
	h.assertSent(1, 0)
	h.assertImage()
}

func TestKittyResendsAfterASizeChange(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.sent()
	h.Send(ticker.TickMsg{})
	h.assertSent(0, 0)
	h.Send(tea.WindowSizeMsg{Width: 160, Height: 48})
	h.Send(tea.WindowSizeMsg{Width: 120, Height: 40})
	h.Send(ticker.TickMsg{}) // a drag of the window edge sends once
	h.assertSent(1, 0)
	h.assertImage()
	h.Send(ticker.TickMsg{})
	h.assertSent(0, 0)
}

// Coming back to the alternate screen clears its images.
func TestKittyResendsAfterSuspend(t *testing.T) {
	outsideMux(t)
	withArt(t)
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.sent()
	h.Send(tea.ResumeMsg{})
	h.assertSent(1, 0)
	h.assertImage()
}

func TestKittyDeletesWhenSwitchedOff(t *testing.T) {
	outsideMux(t)
	for _, key := range []string{"ui.cassette", "ui.art_mode"} {
		t.Run(key, func(t *testing.T) {
			withArt(t)
			h := kittyHarness(t, colorprofile.TrueColor, kittyName)
			h.Emit(coverSong("spotify:track:a", coverA))
			h.sent()
			h.run(h.m.toggleSetting(key))
			h.assertSent(0, 1)
			if h.placeholders() != 0 {
				t.Fatal("placeholders left")
			}
			if key == "ui.art_mode" {
				h.assertBlocks()
			}
			h.run(h.m.toggleSetting(key)) // back on
			if key == "ui.cassette" {
				h.run(h.m.toggleSetting(key)) // classic, minimal, art
			}
			h.assertSent(1, 0)
			h.assertImage()
		})
	}
}

func TestKittyDeletesBeforeQuitting(t *testing.T) {
	outsideMux(t)
	for name, quit := range map[string]func(h *harness){
		"q":           func(h *harness) { h.Key("q") },
		"ctrl+c":      func(h *harness) { h.Key("ctrl+c") },
		"crash q":     func(h *harness) { h.m.Update(crashMsg()); h.Key("q") },
		"fatal error": func(h *harness) { h.Send(fatalQuitMsg{}) },
	} {
		t.Run(name, func(t *testing.T) {
			withArt(t)
			h := kittyHarness(t, colorprofile.TrueColor, kittyName)
			h.Emit(coverSong("spotify:track:a", coverA))
			h.log = nil
			quit(h)
			want := []string{"raw:" + art.Delete(artImageID), "quit"}
			if fmt.Sprintf("%q", h.log) != fmt.Sprintf("%q", want) {
				t.Fatalf("got %q, want %q", h.log, want)
			}
		})
	}
}

func TestQuitSendsNothingWithoutAnImage(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Key("q")
	if len(h.log) != 1 || h.log[0] != "quit" {
		t.Fatalf("got %q", h.log)
	}
}

// Overlays and a painted theme leave the cells' colour, which names the image.
func TestKittyUnderAnOverlayAndAPaintedTheme(t *testing.T) {
	outsideMux(t)
	withArt(t)
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: utils.ThemeCatppuccinLatte}
	t.Cleanup(utils.SetConfig(cfg))
	h := kittyHarness(t, colorprofile.TrueColor, kittyName)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.m.openOverlay(testOverlay())
	if n := h.placeholders(); n == 0 || n >= 24*12 || !strings.Contains(h.rawView(), fmt.Sprintf("38;5;%d", artImageID)) {
		t.Fatalf("%d placeholder cells", n)
	}
}
