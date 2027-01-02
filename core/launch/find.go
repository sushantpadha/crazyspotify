package launch

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sushantpadha/crazyspotify/core/library"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	zspotify "github.com/zmb3/spotify/v2"
)

const (
	// Timeout bounds one lookup on Spotify or in the daemon.
	Timeout     = 15 * time.Second
	searchLimit = 10 // the most the Web API gives an app in development mode
)

// Item is one thing that can be played.
type Item struct {
	URI, Name string
	Detail    string // who it is by, to tell equal names apart
}

// String is the item as one line.
func (i Item) String() string {
	if i.Detail == "" {
		return i.Name
	}
	return i.Name + " · " + i.Detail
}

// Result is the answer to a request: Play when one thing matches, else Choices
// for the user to pick from, with the Question that goes with them. Neither
// means nothing was found.
type Result struct {
	Play     *Item
	Choices  []Item
	Question string
}

// Searcher is the part of the Web API client a lookup needs.
type Searcher interface {
	SearchTracks(ctx context.Context, query string, offset, limit int) (*zspotify.FullTrackPage, error)
	SearchAlbums(ctx context.Context, query string, offset, limit int) (*zspotify.SimpleAlbumPage, error)
	SearchArtists(ctx context.Context, query string, offset, limit int) (*zspotify.FullArtistPage, error)
	SearchPlaylists(ctx context.Context, query string, offset, limit int) (*zspotify.SimplePlaylistPage, error)
}

// Catalog is where names are looked up. Search is a func because a second
// crazyspotify signs in to the Web API only when it has to search.
type Catalog struct {
	Playlists library.PlaylistPage // the user's own library, from the daemon
	Search    func() (Searcher, error)
}

// Find looks up a request that names something. Playlists are looked for in the
// user's library first. Spotify's best match is played when it has every word
// of the name; anything less certain is left to the user.
func Find(c Catalog, r Request) (Result, error) {
	if r.Kind == Playlist {
		mine, err := library.AllPlaylists(Timeout, c.Playlists)
		if err != nil {
			return Result{}, fmt.Errorf("loading your playlists: %w", err)
		}
		if res := ownPlaylist(mine, r.Query); res.Play != nil || len(res.Choices) > 0 {
			return res, nil
		}
	}
	items, err := search(c, r)
	if err != nil {
		return Result{}, fmt.Errorf("searching Spotify: %w", err)
	}
	switch {
	case len(items) == 0:
		return Result{}, nil
	case r.Kind == Playlist: // a stranger's playlist is never started unasked
		return Result{Choices: items, Question: "Not one of your playlists. Play one from Spotify?"}, nil
	case matches(r.Kind, items[0], r.Query):
		return Result{Play: &items[0]}, nil
	}
	return Result{Choices: items, Question: fmt.Sprintf("No exact match. Which %s?", r.Kind)}, nil
}

// ownPlaylist picks by full name, else by the words the name holds.
func ownPlaylist(mine []models.LibraryPlaylist, query string) Result {
	var exact, partial []Item
	for _, pl := range mine {
		it := Item{URI: pl.URI, Name: pl.Name, Detail: songs(pl.Length)}
		switch {
		case fold(pl.Name) == fold(query):
			exact = append(exact, it)
		case holds(pl.Name, query):
			partial = append(partial, it)
		}
	}
	found := exact
	if len(found) == 0 {
		found = partial
	}
	if len(found) == 1 {
		return Result{Play: &found[0]}
	}
	return Result{Choices: found, Question: "Which playlist?"}
}

func songs(n int) string {
	if n == 1 {
		return "1 song"
	}
	return fmt.Sprintf("%d songs", n)
}

func search(c Catalog, r Request) ([]Item, error) {
	api, err := c.Search()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	var items []Item
	add := func(uri zspotify.URI, name, detail string) {
		if uri != "" { // Spotify leaves empty entries in playlist results
			items = append(items, Item{URI: string(uri), Name: name, Detail: detail})
		}
	}
	switch r.Kind {
	case Artist:
		page, err := api.SearchArtists(ctx, r.Query, 0, searchLimit)
		if err != nil {
			return nil, err
		}
		for _, a := range page.Artists {
			add(a.URI, a.Name, strings.Join(a.Genres, ", "))
		}
	case Album:
		page, err := api.SearchAlbums(ctx, r.Query, 0, searchLimit)
		if err != nil {
			return nil, err
		}
		for _, a := range page.Albums {
			add(a.URI, a.Name, artists(a.Artists))
		}
	case Playlist:
		page, err := api.SearchPlaylists(ctx, r.Query, 0, searchLimit)
		if err != nil {
			return nil, err
		}
		for _, p := range page.Playlists {
			add(p.URI, p.Name, p.Owner.DisplayName)
		}
	default:
		page, err := api.SearchTracks(ctx, r.Query, 0, searchLimit)
		if err != nil {
			return nil, err
		}
		for _, t := range page.Tracks {
			detail := artists(t.Artists)
			if t.Album.Name != "" {
				detail += " · " + t.Album.Name
			}
			add(t.URI, t.Name, detail)
		}
	}
	return items, nil
}

func artists(list []zspotify.SimpleArtist) string {
	names := make([]string, len(list))
	for i, a := range list {
		names[i] = a.Name
	}
	return strings.Join(names, ", ")
}

// matches reports whether every word of query is in the item. For a song or an
// album that covers the artist too, so "karma police by radiohead" works.
func matches(k Kind, it Item, query string) bool {
	if k == Artist {
		return holds(it.Name, query)
	}
	text := it.Name + " " + it.Detail
	return holds(text, query) || holds(text, withoutBy(query))
}

// withoutBy drops the word "by" between a title and an artist.
func withoutBy(query string) string {
	words := strings.Fields(query)
	for i := len(words) - 2; i > 0; i-- {
		if strings.EqualFold(words[i], "by") {
			return strings.Join(append(words[:i:i], words[i+1:]...), " ")
		}
	}
	return query
}
