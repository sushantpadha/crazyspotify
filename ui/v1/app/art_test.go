package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// fakeArt stands in for the cover fetcher, so no test reaches the network. Each
// URL gets a picture of its own.
type fakeArt struct {
	mu    sync.Mutex
	err   error
	calls []string
	ctxs  []context.Context
}

func (f *fakeArt) Fetch(ctx context.Context, url string) (image.Image, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, url)
	f.ctxs = append(f.ctxs, ctx)
	if f.err != nil {
		return nil, f.err
	}
	return testCover(url), nil
}

func (f *fakeArt) asked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

const (
	coverA = "https://i.scdn.co/image/a"
	coverB = "https://i.scdn.co/image/b"
)

// testCover is four flat quadrants, in colours the other cover does not have.
func testCover(url string) image.Image {
	cs := []color.RGBA{{200, 30, 30, 255}, {30, 160, 60, 255}, {30, 60, 200, 255}, {240, 220, 90, 255}}
	if url == coverB {
		cs = []color.RGBA{{150, 40, 160, 255}, {20, 140, 150, 255}, {230, 120, 20, 255}, {90, 90, 90, 255}}
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			img.SetRGBA(x, y, cs[2*(y/32)+x/32])
		}
	}
	return img
}

// The top left of each cover as a 24-bit colour.
const (
	colourA = "38;2;200;30;30"
	colourB = "38;2;150;40;160"
)

func withArt(t *testing.T) {
	t.Helper()
	withUI(t, utils.CassetteArt, utils.PanelMedium)
}

func coverSong(uri, url string) models.PlayerEvent {
	ev := testSongEvent()
	ev.Metadata.URI = uri
	if url != "" {
		ev.Metadata.AlbumCoverURL = &url
	}
	return ev
}

// shows reports whether the view draws with this colour as a foreground.
func (h *harness) shows(colour string) bool {
	return strings.Contains(h.rawView(), colour+";48;2;") || strings.Contains(h.rawView(), "["+colour+"m")
}

func (h *harness) assertVinyl() {
	h.t.Helper()
	if h.shows(colourA) || h.shows(colourB) {
		h.t.Fatalf("a cover is shown:\n%s", h.View())
	}
	if v := h.View(); strings.Contains(v, "CRAZYSPOTIFY") || !strings.Contains(v, "▀") {
		h.t.Fatalf("no vinyl:\n%s", v)
	}
}

func TestArtShowsCover(t *testing.T) {
	withArt(t)
	for _, sz := range [][2]int{{80, 24}, {160, 48}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			h := newHarness(t, sz[0], sz[1])
			h.assertVinyl()
			assertGolden(t, fmt.Sprintf("art_vinyl_%dx%d.ansi", sz[0], sz[1]), h.rawView())
			h.Emit(coverSong("spotify:track:a", coverA))
			if got := h.art.asked(); !slices.Equal(got, []string{coverA}) {
				t.Fatalf("fetched %v", got)
			}
			if !h.shows(colourA) {
				t.Fatalf("no cover:\n%s", h.View())
			}
			assertGolden(t, fmt.Sprintf("art_cover_%dx%d.ansi", sz[0], sz[1]), h.rawView())
		})
	}
}

func TestArtSlotKeepsTheCassetteSize(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {160, 48}} {
		var classic, pictured []string
		for style, into := range map[string]*[]string{utils.CassetteClassic: &classic, utils.CassetteArt: &pictured} {
			withUI(t, style, utils.PanelMedium)
			h := newHarness(t, sz[0], sz[1])
			h.Emit(coverSong("spotify:track:a", coverA))
			*into = strings.Split(h.View(), "\n")
		}
		if len(classic) != len(pictured) {
			t.Fatalf("%v: %d rows, classic has %d", sz, len(pictured), len(classic))
		}
	}
}

func TestArtStyleOffFetchesNothing(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	if got := h.art.asked(); len(got) != 0 {
		t.Fatalf("fetched %v with the classic cassette", got)
	}
}

// held runs a track change and hands back the fetch without running it.
func (h *harness) held(uri, url string) tea.Cmd {
	return h.m.artFeature().track(h.m, uri, url)
}

func TestArtFastTrackChangesDropTheEarlierResult(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	first := h.held("spotify:track:a", coverA)
	second := h.held("spotify:track:b", coverB)
	h.Send(second())
	if !h.shows(colourB) {
		t.Fatalf("no cover B:\n%s", h.View())
	}
	h.Send(first()) // late
	if h.art.ctxs[1].Err() == nil {
		t.Fatal("the earlier fetch was not cancelled")
	}
	if h.shows(colourA) || !h.shows(colourB) {
		t.Fatalf("the earlier result was applied:\n%s", h.View())
	}
}

// A, B, A again: the cancelled first fetch of A must not count as a failure.
func TestArtCancelledFetchOfTheWantedURL(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	first := h.held("spotify:track:a", coverA)
	h.held("spotify:track:b", coverB)
	third := h.held("spotify:track:a", coverA)
	good := third()
	h.art.err = context.Canceled
	h.Send(good)
	h.Send(first())
	if !h.shows(colourA) {
		t.Fatalf("no cover A:\n%s", h.View())
	}
}

func TestArtFailureShowsVinylUntilTheNextTrack(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	h.art.err = errors.New("boom")
	h.Emit(coverSong("spotify:track:a", coverA))
	h.assertVinyl()
	if h.m.mediaCenter.Notice() != "" {
		t.Fatalf("notice %q", h.m.mediaCenter.Notice())
	}
	h.art.err = nil
	h.Emit(coverSong("spotify:track:a", coverA)) // the same track
	if got := h.art.asked(); len(got) != 1 {
		t.Fatalf("retried: %v", got)
	}
	h.Emit(coverSong("spotify:track:next", coverA))
	if !h.shows(colourA) {
		t.Fatalf("the next track did not retry:\n%s", h.View())
	}
}

func TestArtTrackWithoutCover(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.Emit(coverSong("spotify:track:a", "")) // the same track keeps it
	if !h.shows(colourA) {
		t.Fatalf("cover dropped:\n%s", h.View())
	}
	h.Emit(coverSong("spotify:track:b", ""))
	h.assertVinyl()
}

func TestArtSwitchedOnAndOffMidSong(t *testing.T) {
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.openSettings()
	for range 6 { // lyrics, layout, lines, visualizer, colours, cassette
		h.Key("down")
	}
	h.Key("h") // classic wraps back to art
	h.Key("esc")
	if got := utils.GetConfig().UI.Cassette; got != utils.CassetteArt {
		t.Fatalf("cassette = %q", got)
	}
	if !h.shows(colourA) {
		t.Fatalf("the current cover was not fetched:\n%s", h.View())
	}
	h.openSettings()
	for range 6 {
		h.Key("down")
	}
	h.Key("l")
	h.Key("esc")
	if h.shows(colourA) || h.art.ctxs[0].Err() == nil || h.m.artFeature().cover != nil {
		t.Fatal("switching off did not cancel and drop the cover")
	}
}

func TestArtSwitchedOffBeforeTheFetchEnds(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	fetch := h.held("spotify:track:a", coverA)
	h.run(h.m.toggleSetting("ui.cassette")) // art to classic
	h.Send(fetch())
	if h.art.ctxs[0].Err() == nil || h.m.artFeature().cover != nil {
		t.Fatal("a fetch outlived the style")
	}
}

func TestArtUnderAnOverlay(t *testing.T) {
	withArt(t)
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.m.openOverlay(testOverlay())
	assertGolden(t, "art_overlay_80x24.ansi", h.rawView())
}

func TestArtSideFullAndZen(t *testing.T) {
	withArt(t)
	for _, sz := range [][2]int{{80, 24}, {160, 48}} {
		h := newHarness(t, sz[0], sz[1])
		h.Emit(coverSong("spotify:track:a", coverA))
		h.Key("P")
		if !h.shows(colourA) {
			t.Fatalf("side panel:\n%s", h.View())
		}
		assertGolden(t, fmt.Sprintf("art_side_%dx%d.ansi", sz[0], sz[1]), h.rawView())
		h.Key("P")
		if sz[0] == 160 && h.shows(colourA) {
			t.Fatalf("full screen shows the art:\n%s", h.View())
		}
		h.Key("P")
		h.Key("z")
		if !h.shows(colourA) || strings.Contains(h.View(), "|<") {
			t.Fatalf("zen:\n%s", h.View())
		}
		assertGolden(t, fmt.Sprintf("art_zen_%dx%d.ansi", sz[0], sz[1]), h.rawView())
	}
}

func TestArtRampOnFewColours(t *testing.T) {
	withArt(t)
	for _, p := range []colorprofile.Profile{colorprofile.ANSI, colorprofile.Ascii, colorprofile.NoTTY} {
		h := newHarness(t, 80, 24)
		h.Emit(coverSong("spotify:track:a", coverA))
		h.Send(tea.ColorProfileMsg{Profile: p})
		if v := h.View(); h.shows(colourA) || strings.Contains(v, "▀") || !strings.Contains(v, "####") {
			t.Fatalf("%v: no ramp:\n%s", p, v)
		}
		h.Emit(coverSong("spotify:track:b", "")) // the vinyl is characters too
		if v := h.View(); strings.Contains(v, "▀") || !strings.Contains(v, "####") {
			t.Fatalf("%v: vinyl:\n%s", p, v)
		}
		h.Send(tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
		h.assertVinyl()
	}
}

func TestArtRampIsInvertedOnLightThemes(t *testing.T) {
	withArt(t)
	rows := map[string]string{}
	for _, name := range []string{utils.ThemeDefault, utils.ThemeCatppuccinLatte} {
		cfg := utils.GetConfig()
		cfg.Theme = utils.ThemeConfig{Name: name}
		t.Cleanup(utils.SetConfig(cfg))
		h := newHarness(t, 80, 24)
		h.Send(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
		h.Emit(coverSong("spotify:track:a", coverA))
		rows[name] = h.View()
	}
	// The yellow quadrant is bright: dense on dark, sparse on light.
	if !strings.Contains(rows[utils.ThemeDefault], "####") || strings.Contains(rows[utils.ThemeCatppuccinLatte], "####") {
		t.Fatalf("not inverted:\n%s\n%s", rows[utils.ThemeDefault], rows[utils.ThemeCatppuccinLatte])
	}
}

func TestArtFollowsTheTrackAfterReconnect(t *testing.T) {
	withArt(t)
	url := coverB
	for name, tc := range map[string]struct {
		uri   string
		url   *string
		shows string // "" for the vinyl
	}{
		"new track":               {"spotify:track:b", &url, colourB},
		"new track without cover": {"spotify:track:b", nil, ""},
		"same track without":      {"spotify:track:a", nil, colourA},
		"same track with cover":   {"spotify:track:a", &url, colourB},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, 80, 24)
			h.Emit(coverSong("spotify:track:a", coverA))
			h.daemon.SetPlayerStatus(models.Status{Track: &models.StatusTrack{URI: tc.uri, Name: "Song", Duration: 1000, AlbumCoverURL: tc.url}})
			h.Send(playerEventMsg{models.PlayerEvent{Type: models.EventTypeDisconnected}})
			h.Send(playerEventMsg{models.PlayerEvent{Type: models.EventTypeReconnected}})
			if tc.shows == "" {
				h.assertVinyl()
			} else if !h.shows(tc.shows) {
				t.Fatalf("cover not followed:\n%s", h.View())
			}
		})
	}
}

// A restarted daemon sends metadata again, as resume at startup does.
func TestArtAfterRestart(t *testing.T) {
	withArt(t)
	dir := t.TempDir()
	h := newHarnessIn(t, dir, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.m.Update(crashMsg())
	h.m.Update(daemonRestartedMsg{}) // its cmds wait on a real daemon
	h.m.Update(playerReadyMsg{gen: h.m.startup.Gen()})
	h.Emit(coverSong("spotify:track:b", coverB))
	if !h.shows(colourB) {
		t.Fatalf("after a daemon restart:\n%s", h.View())
	}
	h.m.shutdown()

	h = newHarnessIn(t, dir, 80, 24) // resume
	h.Emit(coverSong("spotify:track:b", coverB))
	if !h.shows(colourB) {
		t.Fatalf("after an app restart:\n%s", h.View())
	}
}
