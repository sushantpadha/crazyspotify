package app

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/skins"
	"github.com/sushantpadha/crazyspotify/core/ticker"
	"github.com/sushantpadha/crazyspotify/core/utils"
)

const artDrawing = "\x1b[38;2;250;0;250m/\\_/\\\x1b[0m\n( o.o )\n \x1b[33m> ^ <\x1b[0m\n\x1b]52;c;aGVsbG8=\x07\x1b[2J漢字"

const colourDrawing = "38;2;250;0;250"

func withArtFile(t *testing.T, value string) {
	t.Helper()
	cfg := utils.GetConfig()
	cfg.UI = utils.UIConfig{Cassette: utils.CassetteArt, PanelWidth: utils.PanelMedium, ArtFile: value}
	t.Cleanup(utils.SetConfig(cfg))
}

// withOwnArt is withArtFile for a scene whose file is made when it runs.
func withOwnArt(value func(*testing.T) string) func(*testing.T) {
	return func(t *testing.T) { t.Helper(); withArtFile(t, value(t)) }
}

func artPath(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func pngPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "own.png")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, image.Image(testCover(coverB))); err != nil {
		t.Fatal(err)
	}
	return p
}

// outlastNotice ticks past the end of the notice on screen.
func outlastNotice(h *harness) {
	h.t.Helper()
	h.m.now = func() time.Time { return time.Now().Add(noticeDuration) }
	h.Send(ticker.TickMsg{})
	h.m.now = nil
}

// The pictures ui.art_file can name, and a mark each one leaves on the view.
func artChoices(t *testing.T) map[string]struct{ value, mark string } {
	return map[string]struct{ value, mark string }{
		"cd":    {"cd", "▀"},
		"text":  {artPath(t, "cat.ans", artDrawing), colourDrawing},
		"image": {pngPath(t), colourB},
	}
}

func TestArtFileReplacesTheCover(t *testing.T) {
	for name, tc := range artChoices(t) {
		for _, theme := range []string{utils.ThemeDefault, utils.ThemeCatppuccinLatte} {
			t.Run(name+"/"+theme, func(t *testing.T) {
				withArtFile(t, tc.value)
				cfg := utils.GetConfig()
				cfg.Theme = utils.ThemeConfig{Name: theme}
				t.Cleanup(utils.SetConfig(cfg))
				h := newHarness(t, 80, 24)
				before := h.rawView() // shown before any track
				h.Emit(coverSong("spotify:track:a", coverA))
				if got := h.art.asked(); len(got) != 0 {
					t.Fatalf("fetched %v", got)
				}
				if !strings.Contains(before, tc.mark) || !strings.Contains(h.rawView(), tc.mark) || h.shows(colourA) {
					t.Fatalf("no picture:\n%s", h.View())
				}
				if h.m.mediaCenter.Notice() != "" {
					t.Fatalf("notice %q", h.m.mediaCenter.Notice())
				}
				assertGolden(t, "artfile_"+name+"_"+theme+"_80x24.ansi", h.rawView())
			})
		}
	}
}

func TestArtFileTextIsCleaned(t *testing.T) {
	withArtFile(t, artPath(t, "cat.txt", artDrawing))
	h := newHarness(t, 80, 24)
	v := h.rawView()
	for _, bad := range []string{"\x1b]52", "aGVsbG8", "\x1b[2J"} {
		if strings.Contains(v, bad) {
			t.Fatalf("%q reached the view", bad)
		}
	}
	if !strings.Contains(h.View(), "( o.o )") || !strings.Contains(h.View(), "漢字") {
		t.Fatalf("drawing missing:\n%s", h.View())
	}
}

func TestArtBuiltinVinylFetchesNothing(t *testing.T) {
	withArtFile(t, "Vinyl")
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	h.assertVinyl()
	if got := h.art.asked(); len(got) != 0 {
		t.Fatalf("fetched %v", got)
	}
}

func TestArtFileNeedsTheArtStyle(t *testing.T) {
	path := artPath(t, "cat.ans", artDrawing)
	withArtFile(t, path)
	cfg := utils.GetConfig()
	cfg.UI.Cassette = utils.CassetteClassic
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 80, 24)
	if strings.Contains(h.View(), "o.o") || h.m.artFeature().own.picture != nil {
		t.Fatalf("read with the classic cassette:\n%s", h.View())
	}
	h.run(h.m.stepSetting("ui.cassette", -1)) // classic wraps to art
	if !strings.Contains(h.View(), "o.o") {
		t.Fatalf("not read when the style turned on:\n%s", h.View())
	}
}

func TestArtFileReadOnce(t *testing.T) {
	path := artPath(t, "cat.txt", "first")
	withArtFile(t, path)
	h := newHarness(t, 80, 24)
	if err := os.WriteFile(path, []byte("second"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.Emit(coverSong("spotify:track:a", coverA))
	h.run(h.m.stepSetting("theme.name", 1))
	if !strings.Contains(h.View(), "first") {
		t.Fatalf("read again:\n%s", h.View())
	}
	cfg := utils.GetConfig()
	cfg.UI.ArtFile = artPath(t, "other.txt", "third")
	t.Cleanup(utils.SetConfig(cfg))
	h.run(h.m.settingsApplied())
	if !strings.Contains(h.View(), "third") {
		t.Fatalf("a new path was not read:\n%s", h.View())
	}
}

func TestArtFileRemovedFromConfigBringsBackTheCover(t *testing.T) {
	withArtFile(t, "cd")
	h := newHarness(t, 80, 24)
	h.Emit(coverSong("spotify:track:a", coverA))
	cfg := utils.GetConfig()
	cfg.UI.ArtFile = ""
	t.Cleanup(utils.SetConfig(cfg))
	h.run(h.m.settingsApplied())
	if got := h.art.asked(); !slices.Equal(got, []string{coverA}) || !h.shows(colourA) {
		t.Fatalf("fetched %v:\n%s", got, h.View())
	}
}

func TestArtFileBadFileWarnsOnceAndShowsVinyl(t *testing.T) {
	dir := t.TempDir()
	fifo := filepath.Join(dir, "pipe.txt")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	big := artPath(t, "big.ans", "")
	if err := os.Truncate(big, 1<<30); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing":   filepath.Join(dir, "none.png"),
		"directory": dir,
		"FIFO":      fifo,
		"oversized": big,
		"type":      artPath(t, "a.gif", "GIF89a"),
		"not image": artPath(t, "a.png", "hello"),
	} {
		t.Run(name, func(t *testing.T) {
			withArtFile(t, path)
			h := newHarness(t, 80, 24)
			h.assertVinyl()
			if got := h.m.mediaCenter.Notice(); got != artFileNotice {
				t.Fatalf("notice %q", got)
			}
			h.Emit(coverSong("spotify:track:a", coverA))
			outlastNotice(h)
			h.run(h.m.stepSetting("ui.cassette", 1))  // off
			h.run(h.m.stepSetting("ui.cassette", -1)) // and on
			h.assertVinyl()
			if got := h.m.mediaCenter.Notice(); got == artFileNotice {
				t.Fatal("warned twice")
			}
			if got := h.art.asked(); len(got) != 0 {
				t.Fatalf("fetched %v", got)
			}
		})
	}
}

// A result for a file no longer wanted is dropped.
func TestArtFileLateResultIsDropped(t *testing.T) {
	withArtFile(t, artPath(t, "cat.txt", "drawing"))
	cfg := utils.GetConfig()
	cfg.UI.Cassette = utils.CassetteClassic
	t.Cleanup(utils.SetConfig(cfg))
	h := newHarness(t, 80, 24)
	cfg.UI.Cassette = utils.CassetteArt
	t.Cleanup(utils.SetConfig(cfg))
	load := h.m.artFeature().sync(h.m)
	cfg.UI.ArtFile = "cd"
	t.Cleanup(utils.SetConfig(cfg))
	h.run(h.m.artFeature().sync(h.m))
	h.Send(load())
	if strings.Contains(h.View(), "drawing") {
		t.Fatalf("late file applied:\n%s", h.View())
	}
}

// Turning the style off and on reads the file again, so an edit can be picked
// up without restarting.
func TestArtFileReadAgainWhenTheStyleTurnsOn(t *testing.T) {
	path := artPath(t, "cat.txt", "first")
	withArtFile(t, path)
	h := newHarness(t, 80, 24)
	if err := os.WriteFile(path, []byte("second"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.run(h.m.stepSetting("ui.cassette", 1))  // off
	h.run(h.m.stepSetting("ui.cassette", -1)) // and on
	if !strings.Contains(h.View(), "second") {
		t.Fatalf("not read again:\n%s", h.View())
	}
}

// The resumed track loads just after the file fails. Its metadata must not
// cover the notice, which is shown only once.
func TestArtFileWarningSurvivesResume(t *testing.T) {
	withArtFile(t, filepath.Join(t.TempDir(), "none.png"))
	dir := t.TempDir()
	playAndQuit(t, dir)

	h := newHarnessIn(t, dir, 120, 40)
	h.Emit(trackMeta("spotify:track:one", "First Song", resumePlaylist))
	if got := h.m.mediaCenter.Notice(); got != artFileNotice {
		t.Fatalf("notice %q:\n%s", got, h.View())
	}
	outlastNotice(h)
	if got := h.m.mediaCenter.Notice(); got != "" || !strings.Contains(h.View(), "First Song") {
		t.Fatalf("song did not come back, notice %q:\n%s", got, h.View())
	}

	// Any other notice still gives way to a new track.
	h.m.showNotice("Repeat: off")
	h.Emit(trackMeta("spotify:track:two", "Second Song", resumePlaylist))
	if got := h.m.mediaCenter.Notice(); got != "" {
		t.Fatalf("notice %q kept over a new track", got)
	}
}

// core/skins cannot import ui, so it keeps its own list of the built-in pieces.
func TestBuiltinArtMatchesSkins(t *testing.T) {
	var got []string
	for name := range builtinArt {
		got = append(got, name)
	}
	slices.Sort(got)
	want := slices.Clone(skins.BuiltinArt)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("builtinArt %v, skins.BuiltinArt %v", got, want)
	}
}
