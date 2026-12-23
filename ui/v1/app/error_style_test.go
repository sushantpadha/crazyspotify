package app

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/core/utils"
	uiauth "github.com/sushantpadha/crazyspotify/ui/v1/auth"
)

var sgr = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func useTheme(t *testing.T, name string) {
	t.Helper()
	cfg := utils.GetConfig()
	cfg.Theme = utils.ThemeConfig{Name: name}
	t.Cleanup(utils.SetConfig(cfg))
}

// failRepeat makes a short failed-action notice.
func failRepeat(h *harness) {
	h.t.Helper()
	h.daemon.SetStatus("/player/repeat_context", http.StatusInternalServerError)
	h.Key("r")
}

// lineWith is the first raw line whose text contains s.
func lineWith(t *testing.T, view, s string) string {
	t.Helper()
	for _, l := range strings.Split(view, "\n") {
		if strings.Contains(ansi.Strip(l), s) {
			return l
		}
	}
	t.Fatalf("no line with %q:\n%s", s, ansi.Strip(view))
	return ""
}

// reversedRuns are the stretches of text shown in reverse video. It follows the
// SGR state, as the compositor re-encodes the escapes it is given.
func reversedRuns(view string) []string {
	var runs []string
	var run strings.Builder
	on, last := false, 0
	flush := func() {
		if run.Len() > 0 {
			runs = append(runs, run.String())
			run.Reset()
		}
	}
	for _, at := range append(sgr.FindAllStringIndex(view, -1), []int{len(view), len(view)}) {
		if on {
			run.WriteString(view[last:at[0]])
		}
		last = at[1]
		if at[0] == len(view) {
			break
		}
		params := strings.Split(view[at[0]+2:at[1]-1], ";")
		for i := 0; i < len(params); i++ {
			switch params[i] {
			case "", "0", "27":
				on = false
			case "7":
				on = true
			case "38", "48": // skip the colour's own numbers
				if i+1 < len(params) && params[i+1] == "2" {
					i += 4
				} else {
					i += 2
				}
			}
		}
		if !on {
			flush()
		}
	}
	flush()
	return runs
}

func reversed(view string) string { return strings.Join(reversedRuns(view), "") }

func pasteError(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t, 120, 40)
	h.m.authModel.SetState(uiauth.Authenticating)
	h.m.authModel.Authenticator().AuthServer.Started.Store(true)
	h.Key("p")
	h.typeText("nonsense")
	h.Key("enter")
	return h
}

// The default theme's error titles keep the bytes they had before ErrorStyle.
func TestDefaultErrorTitlesUnchanged(t *testing.T) {
	red := lipgloss.NewStyle().Foreground(lipgloss.BrightRed)
	t.Run("crash", func(t *testing.T) {
		h := newHarness(t, 100, 40)
		h.Send(crashMsg())
		assertGolden(t, "error_crash_default_100x40.ansi", h.rawView())
		lineWith(t, h.rawView(), "daemon stopped")
		if !strings.Contains(h.rawView(), red.Bold(true).Render("The Spotify daemon stopped")) {
			t.Fatal("crash title changed")
		}
	})
	t.Run("fatal", func(t *testing.T) {
		h := newHarness(t, 80, 24)
		h.m.setFatalError(errors.New("boom"))
		assertGolden(t, "error_fatal_default_80x24.ansi", h.rawView())
		if !strings.Contains(h.rawView(), red.Bold(true).Render("Error")) {
			t.Fatal("fatal title changed")
		}
	})
	t.Run("paste", func(t *testing.T) {
		h := pasteError(t)
		// the screen holds a random auth URL, so only the error line is pinned
		lines := strings.Split(strings.TrimRight(h.rawView(), "\n"), "\n")
		assertGolden(t, "error_paste_default.ansi", lines[len(lines)-1])
	})
}

func TestMonoErrorTitles(t *testing.T) {
	useTheme(t, utils.ThemeMono)
	t.Run("crash", func(t *testing.T) {
		h := newHarness(t, 100, 40)
		h.Send(crashMsg())
		if got := reversed(lineWith(t, h.rawView(), "daemon stopped")); got != "The Spotify daemon stopped" {
			t.Fatalf("reversed %q", got)
		}
		assertGolden(t, "error_crash_mono_100x40.ansi", h.rawView())
	})
	t.Run("fatal", func(t *testing.T) {
		h := newHarness(t, 80, 24)
		h.m.setFatalError(errors.New("boom"))
		if got := reversed(lineWith(t, h.rawView(), "Error")); got != "Error" {
			t.Fatalf("reversed %q", got)
		}
	})
	t.Run("paste", func(t *testing.T) {
		h := pasteError(t)
		lines := strings.Split(strings.TrimRight(h.rawView(), "\n"), "\n")
		last := lines[len(lines)-1]
		if reversed(last) == "" {
			t.Fatalf("paste error not reversed: %q", last)
		}
		assertGolden(t, "error_paste_mono.ansi", last)
	})
}

func TestErrorNoticeGoldens(t *testing.T) {
	for _, name := range []string{utils.ThemeDefault, utils.ThemeMono} {
		t.Run(name, func(t *testing.T) {
			useTheme(t, name)
			h := newHarness(t, 120, 40)
			h.Emit(testSongEvent())
			failRepeat(h)
			assertGolden(t, "error_notice_"+name+"_120x40.ansi", h.rawView())
		})
	}
}

// The reverse block covers the text only, and leaves with the notice.
func TestErrorNoticeStyleEndsWithNotice(t *testing.T) {
	useTheme(t, utils.ThemeMono)
	for _, tc := range []struct {
		name string
		end  func(h *harness, c *fakeClock)
	}{
		{"expired", func(h *harness, c *fakeClock) { h.listen(c, noticeDuration+time.Second) }},
		{"replaced by a notice", func(h *harness, _ *fakeClock) { h.m.showNotice("Plain words") }},
		{"replaced by a song", func(h *harness, _ *fakeClock) { h.Emit(testSongEvent()) }},
		{"reset", func(h *harness, _ *fakeClock) { h.m.mediaCenter.ResetDisplay() }},
	} {
		for _, full := range []bool{false, true} {
			t.Run(tc.name, func(t *testing.T) {
				h := newHarness(t, 120, 40)
				clk := useFakeClock(t, h)
				h.Emit(testSongEvent())
				if full {
					h.Key("P")
					h.Key("P")
				}
				h.m.showActionError("Do it", errors.New("no"))
				if got := reversed(lineWith(t, h.rawView(), "Do it: no")); got != "Do it: no" {
					t.Fatalf("full=%v: reversed %q", full, got)
				}
				tc.end(h, clk)
				if v := h.rawView(); reversed(v) != "" {
					t.Fatalf("full=%v: reverse video left:\n%s", full, ansi.Strip(v))
				}
			})
		}
	}
}

// A long error scrolls like any long text, and only its characters reverse.
func TestLongErrorNoticeScrolls(t *testing.T) {
	text := "Add to playlist: " + strings.Repeat("abcdefghij", 12)
	plain := newHarness(t, 120, 40)
	useTheme(t, utils.ThemeMono)
	h := newHarness(t, 120, 40)
	plain.m.showNotice(text)
	h.m.showActionError("Add to playlist", errors.New(strings.Repeat("abcdefghij", 12)))
	for step := range 200 {
		if got, want := h.View(), plain.View(); got != want {
			t.Fatalf("step %d: scrolling differs:\n%s\nwant:\n%s", step, got, want)
		}
		runs := reversedRuns(h.rawView())
		if len(runs) == 0 && h.m.mediaCenter.Notice() != "" && strings.Contains(h.View(), "abc") {
			t.Fatalf("step %d: visible text is not reversed", step)
		}
		for _, r := range runs {
			// a run that took in the gap or the lead-in would not be part of the text
			if !strings.Contains(text, r) {
				t.Fatalf("step %d: reversed %q", step, r)
			}
		}
		plain.m.mediaCenter.TickDisplay()
		h.m.mediaCenter.TickDisplay()
	}
}

// Failures that word their own notice look like errors; refusals do not.
func TestWhichNoticesAreErrors(t *testing.T) {
	useTheme(t, utils.ThemeMono)
	h := newHarness(t, 120, 40)
	h.Emit(testSongEvent())
	failRepeat(h)
	if reversed(h.rawView()) == "" {
		t.Fatalf("failed repeat is plain:\n%s", h.View())
	}
	for _, refusal := range []string{"Can't edit Mix", "Can't move there"} {
		h.m.showNotice(refusal)
		if reversed(h.rawView()) != "" {
			t.Fatalf("%q looks like an error", refusal)
		}
	}
}
