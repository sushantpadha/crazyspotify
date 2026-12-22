package runselect

import (
	"slices"
	"testing"
)

var keys = []string{"a", "b", "c", "d", "e"}

func selected(s *Selection, keys []string) []string {
	var out []string
	for _, k := range keys {
		if s.Has(k) && !s.Dropped(k) {
			out = append(out, k)
		}
	}
	return out
}

func want(t *testing.T, s *Selection, keys []string, sel ...string) {
	t.Helper()
	if got := selected(s, keys); !slices.Equal(got, sel) {
		t.Fatalf("selected %v, want %v", got, sel)
	}
	if s.Count() != len(sel) {
		t.Fatalf("count %d, want %d", s.Count(), len(sel))
	}
}

func TestLiveRunFollowsCursorBothWays(t *testing.T) {
	var s Selection
	s.Press(keys, "c")
	want(t, &s, keys, "c")
	s.Update(keys, "e")
	want(t, &s, keys, "c", "d", "e")
	s.Update(keys, "d")
	want(t, &s, keys, "c", "d")
	s.Update(keys, "a")
	want(t, &s, keys, "a", "b", "c")
}

func TestSecondPressFixesThirdStartsAgain(t *testing.T) {
	var s Selection
	s.Press(keys, "b")
	s.Update(keys, "c")
	s.Press(keys, "c")
	if s.Live() || !s.Active() {
		t.Fatal("want a fixed run")
	}
	s.Update(keys, "e")
	want(t, &s, keys, "b", "c")
	s.Toggle("b")
	s.Press(keys, "e")
	if !s.Live() {
		t.Fatal("want a new live run")
	}
	want(t, &s, keys, "e")
	s.Update(keys, "b")
	want(t, &s, keys, "b", "c", "d", "e") // the old drop is forgotten
}

func TestToggle(t *testing.T) {
	var s Selection
	s.Toggle("a") // no run
	want(t, &s, keys)
	s.Press(keys, "a")
	s.Update(keys, "c")
	s.Toggle("e") // outside
	s.Toggle("b")
	want(t, &s, keys, "a", "c")
	s.Toggle("b")
	want(t, &s, keys, "a", "b", "c")
	for _, k := range keys[:3] {
		s.Toggle(k)
	}
	want(t, &s, keys)
	if !s.Active() {
		t.Fatal("a run with every row dropped is still a run")
	}
}

func TestRowsAddedOutsideDoNotChangeTheRun(t *testing.T) {
	var s Selection
	s.Press(keys, "a")
	s.Update(keys, "b")
	more := append([]string{"new"}, keys...)
	s.Update(more, "b")
	want(t, &s, more, "a", "b")
}

func TestEvictedRowsShrinkTheRun(t *testing.T) {
	for _, live := range []bool{true, false} {
		var s Selection
		s.Press(keys, "c")
		s.Update(keys, "e")
		if !live {
			s.Press(keys, "e")
		}
		s.Update(keys[:4], "d")
		want(t, &s, keys, "c", "d")

		// the anchor can go too
		var up Selection
		up.Press(keys, "e")
		up.Update(keys, "c")
		if !live {
			up.Press(keys, "c")
		}
		up.Update(keys[:4], "c")
		want(t, &up, keys, "c", "d")

		s.Update(keys[:2], "b")
		if s.Active() {
			t.Fatalf("live=%v: run not cleared when nothing is left", live)
		}
	}
}

func TestClear(t *testing.T) {
	var s Selection
	s.Press(keys, "a")
	s.Clear()
	if s.Active() || s.Count() != 0 || s.Has("a") {
		t.Fatal("not cleared")
	}
}
