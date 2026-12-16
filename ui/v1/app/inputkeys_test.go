package app

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"

	"github.com/sushantpadha/crazyspotify/ui/v1/common"
	"github.com/sushantpadha/crazyspotify/ui/v1/settingsmenu"
)

// featureLetters lists every single-character key bound in AppKeyMap, so a
// binding added later is covered without touching the test.
func featureLetters(t *testing.T) []string {
	t.Helper()
	v := reflect.ValueOf(common.NewAppKeyMap())
	var out []string
	for i := range v.NumField() {
		b, ok := v.Field(i).Interface().(key.Binding)
		if !ok {
			continue
		}
		for _, k := range b.Keys() {
			if k == " " || k == "space" {
				k = "space"
			} else if len([]rune(k)) != 1 {
				continue
			}
			if !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	slices.Sort(out)
	if len(out) < 30 {
		t.Fatalf("found only %d single-character keys: %v", len(out), out)
	}
	return out
}

// Every text input owns the keyboard: no feature key may fire, send a request
// or change anything but the typed text. Lane C's keys firing inside lane D's
// filter was this bug class.
func TestFeatureKeysTypeIntoTextInputs(t *testing.T) {
	cases := []struct {
		name string
		open func(t *testing.T) *harness
		// still reports that the input is still the thing on screen.
		still func(h *harness) bool
		// own: keys the input itself handles (not text), left out of the run.
		own []string
	}{
		{"search", func(t *testing.T) *harness { h := editHarness(t); h.Key("/"); return h },
			func(h *harness) bool { return h.m.mediaCenter.SearchFocused() && h.m.overlay == nil }, nil},
		{"filter", func(t *testing.T) *harness { h := editHarness(t); h.Key("f"); return h },
			func(h *harness) bool { return h.m.mediaCenter.TypingActive() && h.m.overlay == nil }, nil},
		{"create playlist name", func(t *testing.T) *harness { h := editHarness(t); h.Key("c"); return h },
			func(h *harness) bool { return h.m.overlayOpen(editNameOverlayID) }, nil},
		{"rename playlist name", func(t *testing.T) *harness { h := editHarness(t); h.Key("e"); return h },
			func(h *harness) bool { return h.m.overlayOpen(editNameOverlayID) }, nil},
		{"add to playlist filter", func(t *testing.T) *harness {
			h := newHarnessWith(t, t.TempDir(), 120, 40, wsDaemon)
			h.Emit(testSongEvent())
			h.Key("+")
			return h
		}, func(h *harness) bool { return h.m.overlayOpen(playlistOverlayID) }, nil},
		// The settings menu has no text input but is modal: it takes h/l/space to
		// change a row and j/k to move; everything else must stay out.
		{"settings menu", func(t *testing.T) *harness {
			h := newHarnessWith(t, t.TempDir(), 120, 40, wsDaemon)
			h.Emit(testSongEvent())
			h.Key(",")
			return h
		}, func(h *harness) bool { return h.m.overlayOpen(settingsmenu.ID) }, []string{"h", "l", "j", "k", "space"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := tc.open(t)
			if !tc.still(h) {
				t.Fatalf("input did not open:\n%s", h.View())
			}
			panelOpen := h.m.mediaCenter.IsOpen()
			h.daemon.Reset()
			webBefore := len(h.web.Requests())

			var typed []string
			for _, k := range featureLetters(t) {
				if slices.Contains(tc.own, k) {
					continue
				}
				h.Key(k)
				if k == "space" {
					k = " "
				}
				typed = append(typed, k)
				if !tc.still(h) {
					t.Fatalf("key %q closed or replaced the input:\n%s", k, h.View())
				}
				if got := h.daemon.Requests(); len(got) != 0 {
					t.Fatalf("key %q sent daemon requests: %+v", k, got)
				}
				if n := len(h.web.Requests()); n != webBefore {
					t.Fatalf("key %q sent %d Web API request(s)", k, n-webBefore)
				}
				if h.m.help.ShowAll || h.m.mediaCenter.IsZenMode() || h.m.mediaCenter.IsOpen() != panelOpen {
					t.Fatalf("key %q toggled help, zen or the panel", k)
				}
			}
			text := strings.Join(typed, "")
			after := h.View()
			if tc.name == "settings menu" {
				return
			}
			// The input may wrap or cut a long text: its start or its end must show.
			if !strings.Contains(after, text[:6]) && !strings.Contains(after, text[len(text)-5:]) {
				t.Fatalf("typed text %q not on screen:\n%s", text, after)
			}
		})
	}
}
