// Package playedrun adds the songs of a run to a playlist: their order, the
// duplicate check and the batches.
package playedrun

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

// BatchSize is the most URIs the daemon takes in one contains or add call.
const BatchSize = 50

// Library is the part of the player an add needs.
type Library interface {
	PlaylistContains(ctx context.Context, playlistURI string, uris []string) (map[string]bool, error)
	PlaylistAddTracks(ctx context.Context, playlistURI string, uris []string) error
}

// Result is how far an add got.
type Result struct {
	Added       int      // songs sent in batches that succeeded
	Sent        []string // those songs
	ToAdd       int      // songs that had to be sent
	Present     int      // songs skipped because the playlist holds them
	Err         error
	CheckFailed bool // Err is from the check, so nothing was sent
}

// Order turns the songs of a run, newest first, into the order to add them in:
// oldest first, a song played twice once, at its first play.
func Order(newestFirst []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, uri := range slices.Backward(newestFirst) {
		if !seen[uri] {
			seen[uri] = true
			out = append(out, uri)
		}
	}
	return out
}

// adding covers a check and its add, so two adds at once (auto-add and a run)
// cannot both find a song missing and both send it.
var adding sync.Mutex

// Add appends uris to the playlist, one batch after another, and stops at the
// first failure. With check set it first asks about every batch and sends only
// the missing songs. timeout bounds each call, not the whole add.
func Add(lib Library, timeout time.Duration, playlistURI string, uris []string, check bool) Result {
	adding.Lock()
	defer adding.Unlock()
	call := func(f func(context.Context) error) error {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		return f(ctx)
	}
	missing := uris
	if check {
		missing = nil
		for batch := range slices.Chunk(uris, BatchSize) {
			err := call(func(ctx context.Context) error {
				has, err := lib.PlaylistContains(ctx, playlistURI, batch)
				for _, uri := range batch {
					if !has[uri] {
						missing = append(missing, uri)
					}
				}
				return err
			})
			if err != nil {
				return Result{ToAdd: len(uris), Err: err, CheckFailed: true}
			}
		}
	}
	res := Result{ToAdd: len(missing), Present: len(uris) - len(missing)}
	for batch := range slices.Chunk(missing, BatchSize) {
		res.Err = call(func(ctx context.Context) error { return lib.PlaylistAddTracks(ctx, playlistURI, batch) })
		if res.Err != nil {
			break
		}
		res.Added += len(batch)
	}
	res.Sent = missing[:res.Added]
	return res
}

// Notice is the line to show for a result that added something or had nothing
// to add.
func (r Result) Notice(name string) string {
	switch {
	case r.Err != nil:
		return fmt.Sprintf("Added %d of %d to %s", r.Added, r.ToAdd, name)
	case r.ToAdd == 0 && r.Present == 1:
		return "Already in " + name
	case r.ToAdd == 0:
		return fmt.Sprintf("All %d already in %s", r.Present, name)
	case r.Present > 0:
		return fmt.Sprintf("Added %d to %s, %d already there", r.Added, name, r.Present)
	}
	return fmt.Sprintf("Added %d to %s", r.Added, name)
}
