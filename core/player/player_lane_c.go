package player

// Playback and library calls for lane C. Each is a thin wrapper over the
// librespot client that turns a bad HTTP status into an error.

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sushantpadha/crazyspotify/librespot"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

// StatusError is a POST the daemon answered with status >= 400. Check it with errors.As.
type StatusError struct {
	Action string
	Code   int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("failed to %s: daemon returned status %d", e.Action, e.Code)
}

// HTTPStatus is the code, as on librespot.GetError.
func (e *StatusError) HTTPStatus() int { return e.Code }

// post runs a client call that returns an HTTP status and turns >= 400 into a
// *StatusError. 204 means the daemon has no session: librespot.ErrNoSession.
func (p *Player) post(action string, call func(*librespot.LibrespotApiClient) int) error {
	l, err := p.requireLibrespot()
	if err != nil {
		return err
	}
	res := call(l.Client)
	if res == http.StatusNoContent {
		return librespot.ErrNoSession
	}
	if res >= 400 {
		return &StatusError{Action: action, Code: res}
	}
	return nil
}

func (p *Player) Status(ctx context.Context) (*models.Status, error) {
	l, err := p.requireLibrespot()
	if err != nil {
		return nil, err
	}
	return l.Client.GetStatus(ctx)
}

func (p *Player) SetRepeatContext(ctx context.Context, repeat bool) error {
	return p.post("set repeat", func(c *librespot.LibrespotApiClient) int { return c.SetRepeatContext(ctx, repeat) })
}

func (p *Player) SetRepeatTrack(ctx context.Context, repeat bool) error {
	return p.post("set repeat track", func(c *librespot.LibrespotApiClient) int { return c.SetRepeatTrack(ctx, repeat) })
}

func (p *Player) AddToQueue(ctx context.Context, uri string) error {
	return p.post("add to queue", func(c *librespot.LibrespotApiClient) int { return c.AddToQueue(ctx, uri) })
}

func (p *Player) Queue(ctx context.Context, limit int) (*models.QueueResponse, error) {
	l, err := p.requireLibrespot()
	if err != nil {
		return nil, err
	}
	return l.Client.GetQueue(ctx, limit)
}

// RemoveFromQueue removes the user-queued item at index of the Queue list.
func (p *Player) RemoveFromQueue(ctx context.Context, index int, uri string) error {
	return p.post("remove from queue", func(c *librespot.LibrespotApiClient) int { return c.RemoveFromQueue(ctx, index, uri) })
}

// SkipTo plays the item at index of the Queue list.
func (p *Player) SkipTo(ctx context.Context, index int, uri string) error {
	return p.post("skip to queue item", func(c *librespot.LibrespotApiClient) int { return c.SkipTo(ctx, index, uri) })
}

// SetOutput switches the audio output device; "" selects the default one.
func (p *Player) SetOutput(ctx context.Context, device string) error {
	return p.post("set output", func(c *librespot.LibrespotApiClient) int { return c.SetOutput(ctx, device) })
}

// Liked reports for each of 1 to 50 track URIs whether it is in Liked Songs.
func (p *Player) Liked(ctx context.Context, uris []string) (map[string]bool, error) {
	l, err := p.requireLibrespot()
	if err != nil {
		return nil, err
	}
	res, err := l.Client.GetLiked(ctx, uris)
	if err != nil {
		return nil, err
	}
	liked := make(map[string]bool, len(res.Items))
	for _, it := range res.Items {
		liked[it.URI] = it.Liked
	}
	return liked, nil
}

func (p *Player) SetLiked(ctx context.Context, uris []string, liked bool) error {
	return p.post("update Liked Songs", func(c *librespot.LibrespotApiClient) int { return c.SetLiked(ctx, uris, liked) })
}

func (p *Player) Playlists(ctx context.Context, offset int, limit int) (*models.LibraryPlaylists, error) {
	l, err := p.requireLibrespot()
	if err != nil {
		return nil, err
	}
	return l.Client.GetPlaylists(ctx, offset, limit)
}

func (p *Player) PlaylistAddTracks(ctx context.Context, playlistURI string, uris []string) error {
	return p.post("add to playlist", func(c *librespot.LibrespotApiClient) int { return c.PlaylistAddTracks(ctx, playlistURI, uris) })
}

// PlaylistContains reports for each of 1 to 50 URIs whether the playlist holds it.
func (p *Player) PlaylistContains(ctx context.Context, playlistURI string, uris []string) (map[string]bool, error) {
	l, err := p.requireLibrespot()
	if err != nil {
		return nil, err
	}
	res, err := l.Client.PlaylistContains(ctx, playlistURI, uris)
	if err != nil {
		return nil, err
	}
	contained := make(map[string]bool, len(res.Items))
	for _, it := range res.Items {
		contained[it.URI] = it.Contained
	}
	return contained, nil
}

// PlaylistCreate makes a private playlist and returns its URI.
func (p *Player) PlaylistCreate(ctx context.Context, name string) (string, error) {
	var uri string
	err := p.post("create playlist", func(c *librespot.LibrespotApiClient) (code int) {
		uri, code = c.PlaylistCreate(ctx, name)
		return code
	})
	return uri, err
}

func (p *Player) PlaylistRename(ctx context.Context, playlistURI, name string) error {
	return p.post("rename playlist", func(c *librespot.LibrespotApiClient) int { return c.PlaylistRename(ctx, playlistURI, name) })
}

func (p *Player) PlaylistRemoveTrack(ctx context.Context, playlistURI, uri string, position int) error {
	return p.post("remove from playlist", func(c *librespot.LibrespotApiClient) int {
		return c.PlaylistRemoveTrack(ctx, playlistURI, uri, position)
	})
}

func (p *Player) PlaylistMoveTrack(ctx context.Context, playlistURI, uri string, from, to int) error {
	return p.post("move in playlist", func(c *librespot.LibrespotApiClient) int { return c.PlaylistMoveTrack(ctx, playlistURI, uri, from, to) })
}

// PlaylistRemove deletes an owned playlist or unfollows any other.
func (p *Player) PlaylistRemove(ctx context.Context, playlistURI string) error {
	return p.post("remove playlist", func(c *librespot.LibrespotApiClient) int { return c.PlaylistRemove(ctx, playlistURI) })
}
