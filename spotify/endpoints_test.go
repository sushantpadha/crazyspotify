package spotify

import (
	"context"
	"net/http"
	"testing"
)

// serve answers every request with body and records the last one.
func serve(t *testing.T, status int, body string) (*SpotifyClient, *http.Request) {
	t.Helper()
	last := new(http.Request)
	c, closeFn := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*last = *r.Clone(context.Background())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(closeFn)
	return c, last
}

func TestPagedLibraryEndpointsRequestOffsetAndPageSize(t *testing.T) {
	ctx := context.Background()
	t.Run("playlists", func(t *testing.T) {
		c, req := serve(t, 200, `{"total":1,"items":[{"id":"p1","name":"Mix"}]}`)
		page, err := c.GetUserPlaylists(ctx, 30)
		if err != nil || len(page.Playlists) != 1 || page.Playlists[0].Name != "Mix" {
			t.Fatalf("page = %+v, %v", page, err)
		}
		if req.URL.Path != "/me/playlists" || req.URL.Query().Get("offset") != "30" || req.URL.Query().Get("limit") != "10" {
			t.Fatalf("request = %s", req.URL)
		}
	})
	t.Run("saved tracks", func(t *testing.T) {
		c, req := serve(t, 200, `{"total":1,"items":[{"track":{"id":"t1","name":"Song","uri":"spotify:track:t1"}}]}`)
		page, err := c.GetSavedTracks(ctx, 10)
		if err != nil || len(page.Tracks) != 1 || page.Tracks[0].Name != "Song" {
			t.Fatalf("page = %+v, %v", page, err)
		}
		if req.URL.Path != "/me/tracks" || req.URL.Query().Get("offset") != "10" {
			t.Fatalf("request = %s", req.URL)
		}
	})
	t.Run("saved albums", func(t *testing.T) {
		c, req := serve(t, 200, `{"total":1,"items":[{"album":{"id":"a1","name":"Record"}}]}`)
		page, err := c.GetSavedAlbums(ctx, 0)
		if err != nil || len(page.Albums) != 1 || page.Albums[0].Name != "Record" {
			t.Fatalf("page = %+v, %v", page, err)
		}
		if req.URL.Path != "/me/albums" {
			t.Fatalf("path = %s", req.URL.Path)
		}
	})
}

func TestFollowedArtistsSendsCursorOnlyWhenGiven(t *testing.T) {
	ctx := context.Background()
	body := `{"artists":{"total":1,"items":[{"id":"r1","name":"Band"}],"cursors":{"after":"r1"}}}`
	c, req := serve(t, 200, body)
	page, err := c.GetFollowedArtists(ctx, "")
	if err != nil || len(page.Artists) != 1 || page.Artists[0].Name != "Band" {
		t.Fatalf("page = %+v, %v", page, err)
	}
	if req.URL.Path != "/me/following" || req.URL.Query().Get("type") != "artist" || req.URL.Query().Has("after") {
		t.Fatalf("first request = %s", req.URL)
	}
	if _, err := c.GetFollowedArtists(ctx, "r1"); err != nil {
		t.Fatal(err)
	}
	if req.URL.Query().Get("after") != "r1" {
		t.Fatalf("second request = %s", req.URL)
	}
}

func TestArtistAndAlbumEndpointsParseTheURI(t *testing.T) {
	ctx := context.Background()
	c, req := serve(t, 200, `{"total":1,"items":[{"id":"x","name":"Thing"}]}`)
	albums, err := c.GetArtistAlbums(ctx, "spotify:artist:art1", 20)
	if err != nil || len(albums.Albums) != 1 {
		t.Fatalf("albums = %+v, %v", albums, err)
	}
	if req.URL.Path != "/artists/art1/albums" || req.URL.Query().Get("offset") != "20" {
		t.Fatalf("request = %s", req.URL)
	}
	tracks, err := c.GetAlbumTracks(ctx, "spotify:album:alb1", 50)
	if err != nil || len(tracks.Tracks) != 1 {
		t.Fatalf("tracks = %+v, %v", tracks, err)
	}
	if req.URL.Path != "/albums/alb1/tracks" || req.URL.Query().Get("limit") != "50" {
		t.Fatalf("request = %s", req.URL)
	}
	if _, err := c.GetArtistAlbums(ctx, "bogus", 0); err == nil {
		t.Fatal("bad artist uri should error")
	}
	if _, err := c.GetAlbumTracks(ctx, "bogus", 0); err == nil {
		t.Fatal("bad album uri should error")
	}
}

func TestSearchEndpointsSendTypeQueryAndPaging(t *testing.T) {
	ctx := context.Background()
	c, req := serve(t, 200, `{
		"playlists":{"total":1,"items":[{"id":"p","name":"PL"}]},
		"tracks":{"total":1,"items":[{"id":"t","name":"TR"}]},
		"albums":{"total":1,"items":[{"id":"a","name":"AL"}]},
		"artists":{"total":1,"items":[{"id":"r","name":"AR"}]}}`)
	check := func(typ string, offset, limit string) {
		t.Helper()
		q := req.URL.Query()
		if req.URL.Path != "/search" || q.Get("type") != typ || q.Get("q") != "hello" || q.Get("offset") != offset || q.Get("limit") != limit {
			t.Fatalf("%s request = %s", typ, req.URL)
		}
	}
	if p, err := c.SearchPlaylists(ctx, "hello", 5, 7); err != nil || p.Playlists[0].Name != "PL" {
		t.Fatalf("playlists = %+v, %v", p, err)
	}
	check("playlist", "5", "7")
	if p, err := c.SearchTracks(ctx, "hello", 5, 7); err != nil || p.Tracks[0].Name != "TR" {
		t.Fatalf("tracks = %+v, %v", p, err)
	}
	check("track", "5", "7")
	if p, err := c.SearchAlbums(ctx, "hello", 0, 3); err != nil || p.Albums[0].Name != "AL" {
		t.Fatalf("albums = %+v, %v", p, err)
	}
	check("album", "0", "3")
	if p, err := c.SearchArtists(ctx, "hello", 0, 3); err != nil || p.Artists[0].Name != "AR" {
		t.Fatalf("artists = %+v, %v", p, err)
	}
	check("artist", "0", "3")
}

func TestSearchReturnsEmptyPagesWhenTypeIsMissingFromResponse(t *testing.T) {
	ctx := context.Background()
	c, _ := serve(t, 200, `{}`)
	if p, err := c.SearchPlaylists(ctx, "q", 0, 5); err != nil || p == nil || len(p.Playlists) != 0 {
		t.Fatalf("playlists = %+v, %v", p, err)
	}
	if p, err := c.SearchAlbums(ctx, "q", 0, 5); err != nil || p == nil || len(p.Albums) != 0 {
		t.Fatalf("albums = %+v, %v", p, err)
	}
	if p, err := c.SearchArtists(ctx, "q", 0, 5); err != nil || p == nil || len(p.Artists) != 0 {
		t.Fatalf("artists = %+v, %v", p, err)
	}
}

func TestAPIFailuresSurfaceAsErrorsAndAuthErrors(t *testing.T) {
	ctx := context.Background()
	c, _ := serve(t, http.StatusUnauthorized, `{"error":{"status":401,"message":"The access token expired"}}`)
	calls := map[string]func() error{
		"user":      func() error { _, err := c.GetUserID(ctx); return err },
		"playlists": func() error { _, err := c.GetUserPlaylists(ctx, 0); return err },
		"tracks":    func() error { _, err := c.GetSavedTracks(ctx, 0); return err },
		"albums":    func() error { _, err := c.GetSavedAlbums(ctx, 0); return err },
		"artists":   func() error { _, err := c.GetFollowedArtists(ctx, ""); return err },
		"plitems":   func() error { _, err := c.GetPlaylistTracks(ctx, "spotify:playlist:p", 0); return err },
		"artalbums": func() error { _, err := c.GetArtistAlbums(ctx, "spotify:artist:a", 0); return err },
		"albtracks": func() error { _, err := c.GetAlbumTracks(ctx, "spotify:album:a", 0); return err },
		"s-pl":      func() error { _, err := c.SearchPlaylists(ctx, "q", 0, 1); return err },
		"s-tr":      func() error { _, err := c.SearchTracks(ctx, "q", 0, 1); return err },
		"s-al":      func() error { _, err := c.SearchAlbums(ctx, "q", 0, 1); return err },
		"s-ar":      func() error { _, err := c.SearchArtists(ctx, "q", 0, 1); return err },
	}
	for name, call := range calls {
		err := call()
		if err == nil {
			t.Errorf("%s: want error", name)
		} else if !IsAuthError(err) {
			t.Errorf("%s: 401 should be an auth error, got %v", name, err)
		}
	}
}

func TestGetUserIDReturnsCurrentUser(t *testing.T) {
	c, req := serve(t, 200, `{"id":"someone","display_name":"Some One"}`)
	id, err := c.GetUserID(context.Background())
	if err != nil || id != "someone" || req.URL.Path != "/me" {
		t.Fatalf("id = %q, %v, path %s", id, err, req.URL.Path)
	}
}
