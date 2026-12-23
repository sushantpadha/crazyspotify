package library

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// page serves entries [from, from+n) and reports total.
func page(from, n, total int) *models.LibraryPlaylists {
	res := &models.LibraryPlaylists{Total: total}
	for i := from; i < from+n; i++ {
		res.Items = append(res.Items, models.LibraryPlaylist{URI: fmt.Sprint(i)})
	}
	return res
}

func TestAllPlaylistsStops(t *testing.T) {
	for _, tc := range []struct {
		name         string
		fetch        func(offset int) *models.LibraryPlaylists
		calls, items int
	}{
		{"empty library", func(int) *models.LibraryPlaylists { return page(0, 0, 0) }, 1, 0},
		{"total reached on a full page", func(o int) *models.LibraryPlaylists { return page(o, 500, 1000) }, 2, 1000},
		{"short page in the middle", func(o int) *models.LibraryPlaylists {
			if o == 0 {
				return page(0, 490, 1100)
			}
			return page(o, min(500, 1100-o), 1100)
		}, 3, 1090},
		{"offset ignored", func(int) *models.LibraryPlaylists { return page(0, 500, 1100) }, 2, 500},
		{"list shrank", func(o int) *models.LibraryPlaylists {
			if o > 0 {
				return page(o, 0, 400)
			}
			return page(0, 500, 1100)
		}, 2, 500},
		{"one inserted between pages", func(o int) *models.LibraryPlaylists {
			if o > 0 {
				return page(o-1, 101, 601)
			}
			return page(0, 500, 600)
		}, 2, 600},
		{"grows forever", func(o int) *models.LibraryPlaylists { return page(o, 500, o+1000) }, maxPlaylistPages, 500 * maxPlaylistPages},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got, err := AllPlaylists(time.Second, func(_ context.Context, offset, _ int) (*models.LibraryPlaylists, error) {
				calls++
				return tc.fetch(offset), nil
			})
			if err != nil || calls != tc.calls || len(got) != tc.items {
				t.Fatalf("calls %d items %d err %v, want %d and %d", calls, len(got), err, tc.calls, tc.items)
			}
		})
	}
}

func TestAllPlaylistsFailsWhole(t *testing.T) {
	boom := errors.New("boom")
	got, err := AllPlaylists(time.Second, func(_ context.Context, offset, _ int) (*models.LibraryPlaylists, error) {
		if offset > 0 {
			return nil, boom
		}
		return page(0, 500, 600), nil
	})
	if !errors.Is(err, boom) || got != nil {
		t.Fatalf("got %d items, err %v", len(got), err)
	}
}
