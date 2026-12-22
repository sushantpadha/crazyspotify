package playedrun

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestOrder(t *testing.T) {
	// played a, b, a, c: newest first is c a b a
	if got := Order([]string{"c", "a", "b", "a"}); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("Order = %v", got)
	}
}

// slowLib takes most of the timeout on every call and fails if the deadline it
// is given was started before the call.
type slowLib struct{ calls *int }

func (l slowLib) take(ctx context.Context) error {
	*l.calls++
	if d, ok := ctx.Deadline(); !ok || time.Until(d) < 50*time.Second {
		return errors.New("deadline is shared between calls")
	}
	time.Sleep(20 * time.Millisecond)
	return nil
}

func (l slowLib) PlaylistContains(ctx context.Context, _ string, _ []string) (map[string]bool, error) {
	return nil, l.take(ctx)
}

func (l slowLib) PlaylistAddTracks(ctx context.Context, _ string, _ []string) error {
	return l.take(ctx)
}

func TestAddTimesOutEachCall(t *testing.T) {
	uris := make([]string, 1000)
	for i := range uris {
		uris[i] = string(rune('a' + i))
	}
	calls := 0
	res := Add(slowLib{&calls}, 50*time.Second+100*time.Millisecond, "p", uris, true)
	if res.Err != nil || res.Added != 1000 || calls != 40 {
		t.Fatalf("res = %+v, calls = %d", res, calls)
	}
}

func TestNotice(t *testing.T) {
	for want, r := range map[string]Result{
		"Added 9 to X":                  {Added: 9, ToAdd: 9},
		"Added 9 to X, 3 already there": {Added: 9, ToAdd: 9, Present: 3},
		"All 12 already in X":           {Present: 12},
		"Already in X":                  {Present: 1},
		"Added 50 of 120 to X":          {Added: 50, ToAdd: 120, Present: 2, Err: errors.New("no")},
	} {
		if got := r.Notice("X"); got != want {
			t.Errorf("Notice = %q, want %q", got, want)
		}
	}
}

// sharedLib is a playlist whose check is slow enough for a second add to run
// into it.
type sharedLib struct {
	mu    sync.Mutex
	has   map[string]bool
	added []string
}

func (l *sharedLib) PlaylistContains(_ context.Context, _ string, uris []string) (map[string]bool, error) {
	l.mu.Lock()
	has := map[string]bool{}
	for _, u := range uris {
		has[u] = l.has[u]
	}
	l.mu.Unlock()
	time.Sleep(20 * time.Millisecond)
	return has, nil
}

func (l *sharedLib) PlaylistAddTracks(_ context.Context, _ string, uris []string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, u := range uris {
		l.has[u] = true
	}
	l.added = append(l.added, uris...)
	return nil
}

func TestAddsAtTheSameTimeSendASongOnce(t *testing.T) {
	lib := &sharedLib{has: map[string]bool{}}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Add(lib, time.Second, "pl", []string{"a"}, true)
		}()
	}
	wg.Wait()
	if !slices.Equal(lib.added, []string{"a"}) {
		t.Fatalf("added %v", lib.added)
	}
}
