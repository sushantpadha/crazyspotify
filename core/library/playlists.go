package library

import (
	"context"
	"time"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

const (
	// playlistPageSize is the largest limit the daemon accepts.
	playlistPageSize = 500
	// maxPlaylistPages stops a listing that keeps growing while it is read.
	maxPlaylistPages = 100
)

// PlaylistPage fetches one page of the daemon's playlist listing.
type PlaylistPage func(ctx context.Context, offset, limit int) (*models.LibraryPlaylists, error)

// AllPlaylists reads the whole listing page by page, each request with its own
// timeout. A failed page fails the load: a partial list would pass for complete
// and call an existing playlist unknown.
func AllPlaylists(timeout time.Duration, fetch PlaylistPage) ([]models.LibraryPlaylist, error) {
	var all []models.LibraryPlaylist
	seen := map[string]bool{} // a playlist added meanwhile shifts one onto the next page too
	offset := 0
	for range maxPlaylistPages {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		res, err := fetch(ctx, offset, playlistPageSize)
		cancel()
		if err != nil {
			return nil, err
		}
		before := len(all)
		for _, pl := range res.Items {
			if !seen[pl.URI] {
				seen[pl.URI] = true
				all = append(all, pl)
			}
		}
		// by the page size, not the rows received: a page can be short in the middle
		offset += playlistPageSize
		// nothing new also covers an empty page and a server that ignores offset
		if len(all) == before || offset >= res.Total {
			break
		}
	}
	return all, nil
}
