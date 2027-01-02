package launch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/sushantpadha/crazyspotify/internal/testkit/fakewebapi"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

type obj = map[string]any

// answer makes the fake Web API find items of typ for any query.
func answer(web *fakewebapi.Server, typ string, items ...any) {
	web.Handle("GET /search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("type") != typ {
			http.Error(w, "wrong type", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(obj{typ + "s": obj{"items": items, "total": len(items)}})
	})
}

func song(id, name, artist string) obj {
	return obj{"uri": "spotify:track:" + id, "name": name, "artists": []obj{{"name": artist}}, "album": obj{"name": "LP"}}
}

func catalog(web *fakewebapi.Server, names ...string) Catalog {
	var items []models.LibraryPlaylist
	for _, n := range names {
		items = append(items, models.LibraryPlaylist{URI: "spotify:playlist:" + n, Name: n, Length: 3})
	}
	return Catalog{
		Playlists: func(context.Context, int, int) (*models.LibraryPlaylists, error) {
			return &models.LibraryPlaylists{Items: items, Total: len(items)}, nil
		},
		Search: func() (Searcher, error) { return web.Client(), nil },
	}
}

func find(t *testing.T, c Catalog, k Kind, q string) Result {
	t.Helper()
	res, err := Find(c, Request{Kind: k, Query: q})
	if err != nil {
		t.Fatalf("Find(%s %q): %v", k, q, err)
	}
	return res
}

func TestFindSong(t *testing.T) {
	web := fakewebapi.New(t)
	answer(web, "track", song("1", "Karma Police", "Radiohead"), song("2", "Karma Police (Cover)", "Someone"))
	for _, q := range []string{"karma police", "karma police radiohead", "Karma Police by Radiohead", "radiohead karma"} {
		if res := find(t, catalog(web), Song, q); res.Play == nil || res.Play.URI != "spotify:track:1" {
			t.Errorf("%q = %+v, want the best match", q, res)
		}
	}
	res := find(t, catalog(web), Song, "karma chameleon")
	if res.Play != nil || len(res.Choices) != 2 || res.Question != "No exact match. Which song?" {
		t.Errorf("uncertain match = %+v, want a choice", res)
	}
	if got := res.Choices[0].String(); got != "Karma Police · Radiohead · LP" {
		t.Errorf("choice reads %q", got)
	}
}

func TestFindArtistAndAlbum(t *testing.T) {
	web := fakewebapi.New(t)
	answer(web, "artist", obj{"uri": "spotify:artist:b", "name": "Beyoncé"})
	if res := find(t, catalog(web), Artist, "beyonce"); res.Play == nil || res.Play.URI != "spotify:artist:b" {
		t.Errorf("artist = %+v", res)
	}
	answer(web, "album", obj{"uri": "spotify:album:o", "name": "OK Computer", "artists": []obj{{"name": "Radiohead"}}})
	if res := find(t, catalog(web), Album, "ok computer by radiohead"); res.Play == nil || res.Play.URI != "spotify:album:o" {
		t.Errorf("album = %+v", res)
	}
}

func TestFindNothing(t *testing.T) {
	web := fakewebapi.New(t)
	answer(web, "track")
	if res := find(t, catalog(web), Song, "zzz"); res.Play != nil || len(res.Choices) != 0 {
		t.Errorf("got %+v, want nothing", res)
	}
}

func TestFindOwnPlaylist(t *testing.T) {
	web := fakewebapi.New(t)
	c := catalog(web, "Gym", "Gym 2026", "🔥", "Late Night Drive", "Night Shift")
	for q, want := range map[string]string{"gym": "Gym", "late drive": "Late Night Drive", "🔥": "🔥"} {
		if res := find(t, c, Playlist, q); res.Play == nil || res.Play.Name != want {
			t.Errorf("%q = %+v, want %q", q, res, want)
		}
	}
	if res := find(t, c, Playlist, "night"); res.Play != nil || len(res.Choices) != 2 || res.Question != "Which playlist?" {
		t.Errorf("two matches = %+v, want a choice", res)
	}
	if n := len(web.Requests()); n != 0 {
		t.Errorf("own playlists cost %d Web API requests, want 0", n)
	}
	if res := find(t, catalog(web, "Gym", "gym 💪"), Playlist, "gym"); len(res.Choices) != 2 {
		t.Errorf("two equal names = %+v, want a choice", res)
	}
}

// Someone else's playlist is offered, never started. Spotify mixes null
// entries into playlist results.
func TestFindOtherPlaylistAsks(t *testing.T) {
	web := fakewebapi.New(t)
	answer(web, "playlist", nil, obj{"uri": "spotify:playlist:x", "name": "Gym", "owner": obj{"display_name": "Spotify"}})
	res := find(t, catalog(web, "Focus"), Playlist, "gym")
	if res.Play != nil || len(res.Choices) != 1 || res.Choices[0].String() != "Gym · Spotify" {
		t.Errorf("got %+v, want one choice", res)
	}
}

func TestFindErrors(t *testing.T) {
	c := catalog(fakewebapi.New(t))
	boom := errors.New("boom")
	c.Search = func() (Searcher, error) { return nil, boom }
	if _, err := Find(c, Request{Kind: Song, Query: "x"}); !errors.Is(err, boom) {
		t.Errorf("search error = %v", err)
	}
	c.Playlists = func(context.Context, int, int) (*models.LibraryPlaylists, error) { return nil, boom }
	if _, err := Find(c, Request{Kind: Playlist, Query: "x"}); !errors.Is(err, boom) {
		t.Errorf("playlist error = %v", err)
	}
}

func TestHolds(t *testing.T) {
	for _, tc := range []struct {
		text, query string
		want        bool
	}{
		{"AC/DC", "acdc", true}, {"AC/DC", "ac dc", true}, {"Don't Stop Me Now", "dont stop", true},
		{"Sigur Rós", "sigur ros", true}, {"Sigur Ro\u0301s", "sigur ros", true},
		{"तुम ही हो", "तुम ही", true}, {"Workout", "work", true},
		{"The Attic", "heat", false}, {"Party", "art", false}, {"The AC/DC Mix", "acdc", true}, {"AC/DC", "acd", false},
		{"🔥 Gym", "🔥", true},
		{"Karma Police", "karma chameleon", false}, {"Gym", "🔥", false},
	} {
		if got := holds(tc.text, tc.query); got != tc.want {
			t.Errorf("holds(%q, %q) = %v", tc.text, tc.query, got)
		}
	}
}
