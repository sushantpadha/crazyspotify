package autoadd

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/history"
	"github.com/sushantpadha/crazyspotify/core/playedrun"
)

type httpErr int

func (e httpErr) Error() string   { return "status" }
func (e httpErr) HTTPStatus() int { return int(e) }

func play(seq int, id string, listened time.Duration) history.Play {
	return history.Play{Seq: seq, URI: id, Name: "Song " + id, Duration: 200 * time.Second, Auto: true, Listened: listened}
}

const heard = 100 * time.Second

func on() *State {
	s := &State{}
	s.Start("pl", "Mix")
	return s
}

func wantJob(t *testing.T, s *State, uris ...string) Job {
	t.Helper()
	j, ok := s.Next()
	if !ok || !slices.Equal(j.Songs, uris) || j.URI != "pl" {
		t.Fatalf("job = %+v %v, want %v", j, ok, uris)
	}
	return j
}

func wantNoJob(t *testing.T, s *State) {
	t.Helper()
	if j, ok := s.Next(); ok {
		t.Fatalf("unexpected job %+v", j)
	}
}

func added(uris ...string) playedrun.Result {
	return playedrun.Result{Added: len(uris), ToAdd: len(uris), Sent: uris}
}

func failed(err error) playedrun.Result { return playedrun.Result{ToAdd: 1, Err: err} }

func TestThreshold(t *testing.T) {
	for _, tc := range []struct {
		name     string
		duration time.Duration
		listened time.Duration
		want     bool
	}{
		{"before half", 200 * time.Second, 99 * time.Second, false},
		{"at half", 200 * time.Second, 100 * time.Second, true},
		{"not capped at 30s", 200 * time.Second, 31 * time.Second, false},
		{"unknown, before 30s", 0, 29 * time.Second, false},
		{"unknown, at 30s", 0, 30 * time.Second, true},
	} {
		s := on()
		p := play(1, "a", tc.listened)
		p.Duration = tc.duration
		s.Observe(p)
		if _, ok := s.Next(); ok != tc.want {
			t.Errorf("%s: queued = %v", tc.name, ok)
		}
	}
}

func TestIgnoresOffAndNotAutoplayed(t *testing.T) {
	s := &State{}
	s.Observe(play(1, "a", heard))
	wantNoJob(t, s)
	s = on()
	p := play(1, "a", heard)
	p.Auto = false
	s.Observe(p)
	wantNoJob(t, s)
}

func TestSameSongIsNotQueuedTwice(t *testing.T) {
	s := on()
	s.Observe(play(1, "a", heard))
	s.Observe(play(2, "a", heard)) // still pending
	j := wantJob(t, s, "a")
	s.Observe(play(3, "a", heard)) // in flight
	s.Observe(play(1, "b", heard))
	wantNoJob(t, s) // one at a time
	s.Done(j, added("a"))
	wantJob(t, s, "b")
}

func TestPlayThroughCountsOnce(t *testing.T) {
	s := on()
	s.Observe(play(1, "a", heard))
	s.Done(wantJob(t, s, "a"), added("a"))
	s.Observe(play(1, "a", 2*heard))
	wantNoJob(t, s)
}

func TestNotices(t *testing.T) {
	s := on()
	s.Observe(play(1, "a", heard))
	if got := s.Done(wantJob(t, s, "a"), added("a")); got != "Added Song a to Mix" {
		t.Fatalf("notice %q", got)
	}
	s.Observe(play(2, "b", heard))
	if got := s.Done(wantJob(t, s, "b"), playedrun.Result{Present: 1}); got != "" {
		t.Fatalf("already there: notice %q", got)
	}
}

func TestFailureKeepsTheSongForTheNext(t *testing.T) {
	s := on()
	s.Observe(play(1, "a", heard))
	if got := s.Done(wantJob(t, s, "a"), failed(errors.New("boom"))); got != "" {
		t.Fatalf("notice %q", got)
	}
	wantNoJob(t, s) // no retry on its own
	s.Observe(play(2, "b", heard))
	s.Rename("New Mix")
	if got := s.Done(wantJob(t, s, "a", "b"), added("a", "b")); got != "Added 2 songs to New Mix" {
		t.Fatalf("notice %q", got)
	}
}

func TestThreeFailuresOneNotice(t *testing.T) {
	s := on()
	var got []string
	seq := 0
	fail := func() {
		seq++
		s.Observe(play(seq, string(rune('a'+seq)), heard))
		j, ok := s.Next()
		if !ok {
			t.Fatal("no job")
		}
		got = append(got, s.Done(j, failed(errors.New("boom"))))
	}
	for range 4 {
		fail()
	}
	want := []string{"", "", "Auto-add to Mix is failing, will keep trying", ""}
	if !slices.Equal(got, want) {
		t.Fatalf("notices %q", got)
	}
	s.Observe(play(99, "z", heard))
	j, _ := s.Next()
	s.Done(j, added(j.Songs...))
	got = nil
	for range 3 {
		fail()
	}
	if !slices.Equal(got, want[:3]) {
		t.Fatalf("after a success: %q", got)
	}
}

func TestForbiddenOrGoneTurnsOff(t *testing.T) {
	for _, code := range []int{403, 404} {
		s := on()
		s.Observe(play(1, "a", heard))
		if got := s.Done(wantJob(t, s, "a"), failed(httpErr(code))); got != "Can't add to Mix, auto-add off" || s.On() {
			t.Fatalf("%d: notice %q on %v", code, got, s.On())
		}
	}
}

func TestLateResultLeavesTheNewSession(t *testing.T) {
	s := on()
	s.Observe(play(1, "a", heard))
	old := wantJob(t, s, "a")
	s.Stop()
	s.Start("pl", "Mix")
	s.Observe(play(1, "a", heard)) // the current song counts again
	wantNoJob(t, s)                // still one add at a time
	if got := s.Done(old, failed(httpErr(403))); got != "" || !s.On() {
		t.Fatalf("notice %q on %v", got, s.On())
	}
	wantJob(t, s, "a") // checked again before it is sent
}
