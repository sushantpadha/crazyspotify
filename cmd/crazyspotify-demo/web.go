package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakewebapi"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

type obj = map[string]any

func artistObj(name, id string) obj {
	return obj{"id": id, "name": name, "uri": "spotify:artist:" + id, "type": "artist"}
}

func (t *track) web(c *catalog) obj {
	return obj{
		"type": "track", "id": strings.TrimPrefix(t.URI, "spotify:track:"), "name": t.Name, "uri": t.URI, "duration_ms": t.DurMs,
		"artists": []obj{artistObj(t.Artist, t.artistID)},
		"album":   obj{"id": t.albumID, "name": t.Album, "uri": "spotify:album:" + t.albumID},
	}
}

func (a *album) web() obj {
	return obj{
		"id": a.ID, "name": a.Name, "uri": "spotify:album:" + a.ID, "album_type": "album",
		"artists": []obj{artistObj(a.Artist, a.artistID)},
	}
}

// webPlaylists lists the daemon's playlists, so that one made, renamed or
// deleted in the app shows in the Playlists tab.
func webPlaylists(d *fakedaemon.Server) []obj {
	return mapSlice(d.Playlists(), func(p models.LibraryPlaylist) obj {
		return obj{
			"id": strings.TrimPrefix(p.URI, "spotify:playlist:"), "name": p.Name, "description": p.Description, "uri": p.URI,
			"owner":  obj{"id": "demo", "display_name": "Demo"},
			"tracks": obj{"total": len(d.PlaylistTracks(p.URI))},
		}
	})
}

func page[T any](r *http.Request, items []T) obj {
	q := r.URL.Query()
	off, _ := strconv.Atoi(q.Get("offset"))
	lim, err := strconv.Atoi(q.Get("limit"))
	if err != nil {
		lim = 20
	}
	off = min(max(off, 0), len(items))
	return obj{"items": items[off:min(off+lim, len(items))], "offset": off, "limit": lim, "total": len(items)}
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// serveWeb replaces the fake Web API's generic fixtures with the demo library.
func serveWeb(s *fakewebapi.Server, c *catalog, d *fakedaemon.Server) {
	list := func(pattern string, items func(r *http.Request) any) {
		s.Handle(pattern, func(w http.ResponseWriter, r *http.Request) { jsonOut(w, items(r)) })
	}
	list("GET /me", func(*http.Request) any {
		return obj{"id": "demo", "display_name": "Demo", "uri": "spotify:user:demo"}
	})
	list("GET /me/playlists", func(r *http.Request) any {
		return page(r, webPlaylists(d))
	})
	list("GET /me/tracks", func(r *http.Request) any {
		return page(r, mapSlice(c.Liked, func(t *track) obj { return obj{"added_at": "2026-03-01T00:00:00Z", "track": t.web(c)} }))
	})
	list("GET /me/albums", func(r *http.Request) any {
		return page(r, mapSlice(c.Albums, func(a *album) obj { return obj{"added_at": "2026-03-01T00:00:00Z", "album": a.web()} }))
	})
	list("GET /me/following", func(r *http.Request) any {
		return obj{"artists": obj{"items": mapSlice(c.Artists, func(n string) obj { return artistObj(n, c.artistID(n)) }), "limit": 50, "total": len(c.Artists), "cursors": obj{}}}
	})
	list("GET /albums/{id}/tracks", func(r *http.Request) any {
		for _, a := range c.Albums {
			if a.ID == r.PathValue("id") {
				return page(r, mapSlice(a.Tracks, func(t *track) obj { return t.web(c) }))
			}
		}
		return page(r, []obj{})
	})
	list("GET /artists/{id}/albums", func(r *http.Request) any {
		var out []obj
		for _, a := range c.Albums {
			if a.artistID == r.PathValue("id") {
				out = append(out, a.web())
			}
		}
		return page(r, out)
	})
	list("GET /search", func(r *http.Request) any {
		q := strings.ToLower(r.URL.Query().Get("q"))
		var out []obj
		switch typ := r.URL.Query().Get("type"); typ {
		case "track":
			for _, t := range c.Tracks {
				if t.matches(q) {
					out = append(out, t.web(c))
				}
			}
		case "album":
			for _, a := range c.Albums {
				if strings.Contains(strings.ToLower(a.Name+" "+a.Artist), q) {
					out = append(out, a.web())
				}
			}
		case "artist":
			for _, n := range c.Artists {
				if strings.Contains(strings.ToLower(n), q) {
					out = append(out, artistObj(n, c.artistID(n)))
				}
			}
		case "playlist":
			for _, p := range webPlaylists(d) {
				if strings.Contains(strings.ToLower(p["name"].(string)), q) {
					out = append(out, p)
				}
			}
		}
		if out == nil {
			out = []obj{}
		}
		return obj{r.URL.Query().Get("type") + "s": page(r, out)}
	})
}

func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
