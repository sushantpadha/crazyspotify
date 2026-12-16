package fullscreen

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/sushantpadha/crazyspotify/ui/v1/common"
)

func rows(names ...string) []common.Entity {
	var out []common.Entity
	for _, n := range names {
		out = append(out, common.Entity{Name: n, ID: "spotify:track:" + n})
	}
	return out
}

func TestPinnedListsTracksAndFollowsCursor(t *testing.T) {
	var p Pinned
	p.Set("spotify:playlist:p", "Road trip")
	if p.URI != "spotify:playlist:p" || p.Name != "Road trip" {
		t.Fatalf("pin = %q %q", p.URI, p.Name)
	}
	p.StartLoading()
	p.SetContent(rows("alpha", "beta", "gamma"))
	v := ansi.Strip(p.View(60, 16))
	for _, want := range []string{"alpha", "beta", "gamma"} {
		if !strings.Contains(v, want) {
			t.Fatalf("view missing %q:\n%s", want, v)
		}
	}
	if e, ok := p.Selected(); !ok || e.Name != "alpha" {
		t.Fatalf("selected = %+v %v", e, ok)
	}
	p.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	if e, _ := p.Selected(); e.Name != "beta" {
		t.Fatalf("selected after down = %q", e.Name)
	}
}

func TestPinnedMoveSelectedReordersRows(t *testing.T) {
	var p Pinned
	p.Set("spotify:playlist:p", "P")
	p.SetContent(rows("alpha", "beta"))
	if !p.MoveSelected(1) {
		t.Fatal("move failed")
	}
	v := ansi.Strip(p.View(60, 16))
	if strings.Index(v, "beta") > strings.Index(v, "alpha") {
		t.Fatalf("alpha should follow beta:\n%s", v)
	}
	if p.MoveSelected(5) {
		t.Fatal("moving past the end should be refused")
	}
}

func TestPinnedSetEmptiesPreviousTracks(t *testing.T) {
	var p Pinned
	p.Set("spotify:playlist:a", "A")
	p.SetContent(rows("alpha"))
	p.Set("spotify:playlist:b", "B")
	if _, ok := p.Selected(); ok {
		t.Fatal("new pin should start empty")
	}
	p.Restyle()
}

func TestHintIsCentredInItsBox(t *testing.T) {
	h := Hint("press t", 21, 5)
	if lipgloss.Width(h) != 21 || lipgloss.Height(h) != 5 {
		t.Fatalf("hint is %dx%d", lipgloss.Width(h), lipgloss.Height(h))
	}
	lines := strings.Split(ansi.Strip(h), "\n")
	if !strings.Contains(lines[2], "press t") {
		t.Fatalf("hint not on the middle row: %q", lines)
	}
}

func TestColumnPutsTitleOnTopEdgeAndBodyInside(t *testing.T) {
	shell := "┌───────────┐\n│           │\n│           │\n└───────────┘"
	for _, focused := range []bool{false, true} {
		col := ansi.Strip(Column(shell, "Mix", "body", 13, focused))
		lines := strings.Split(col, "\n")
		if len(lines) != 4 || !strings.Contains(lines[0], "Mix") || !strings.HasPrefix(lines[1], "│body") {
			t.Fatalf("focused=%v:\n%s", focused, col)
		}
	}
}

func TestComposePlacesColumnsSideBySideAboveBar(t *testing.T) {
	out := ansi.Strip(Compose("L1\nL2", "R1\nR2", "BAR"))
	lines := strings.Split(out, "\n")
	if len(lines) != 3 || strings.TrimSpace(lines[0]) != "L1R1" || strings.TrimSpace(lines[2]) != "BAR" {
		t.Fatalf("compose:\n%s", out)
	}
}

func TestBarShowsIdleAndPausedStates(t *testing.T) {
	if got := ansi.Strip(Bar(40, NowPlaying{})); !strings.HasPrefix(got, "Nothing playing") {
		t.Fatalf("idle = %q", got)
	}
	if got := ansi.Strip(Bar(60, NowPlaying{Title: "T", Artist: "A", Position: -5, Length: 0})); !strings.HasPrefix(got, "⏸ T · A · 0:00 / 0:00") {
		t.Fatalf("paused = %q", got)
	}
}
