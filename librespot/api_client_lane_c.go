package librespot

// Client methods for the playback and library endpoints (lane C): status,
// repeat, queue, output and the /library/* endpoints. POST methods return the
// HTTP status like Play and Seek do; GET methods decode the body.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sushantpadha/crazyspotify/librespot/models"
)

const (
	statusPath              = "/status"
	repeatContextPath       = "/player/repeat_context"
	repeatTrackPath         = "/player/repeat_track"
	addToQueuePath          = "/player/add_to_queue"
	queuePath               = "/player/queue"
	queueRemovePath         = "/player/queue/remove"
	skipToPath              = "/player/skip_to"
	outputPath              = "/player/output"
	likedPath               = "/library/liked"
	playlistsPath           = "/library/playlists"
	playlistAddTracksPath   = "/library/playlists/add_tracks"
	playlistContainsPath    = "/library/playlists/contains"
	playlistCreatePath      = "/library/playlists/create"
	playlistRenamePath      = "/library/playlists/rename"
	playlistRemoveTrackPath = "/library/playlists/remove_track"
	playlistMoveTrackPath   = "/library/playlists/move_track"
	playlistRemovePath      = "/library/playlists/remove"
	maxURIsPerLibraryQuery  = 50
)

// ErrNoSession is returned when the daemon answers 204: no active Spotify session.
var ErrNoSession = errors.New("daemon has no active session")

// GetError is a GET the daemon answered with status >= 400.
type GetError struct {
	Path string
	Code int
}

func (e *GetError) Error() string {
	return fmt.Sprintf("GET %s: daemon returned status %d", e.Path, e.Code)
}

// HTTPStatus lets a caller read the code of a GET or a POST error alike.
func (e *GetError) HTTPStatus() int { return e.Code }

func (l *LibrespotApiClient) postJSON(ctx context.Context, path string, body any) int {
	raw, err := json.Marshal(body)
	if err != nil {
		return http.StatusInternalServerError
	}
	// A 5xx may follow a half-done action (a failed device reopen, a partial
	// add), so only transport errors are retried.
	return l.doPost(ctx, path, raw, false)
}

func getJSON[T any](l *LibrespotApiClient, ctx context.Context, path string, query url.Values) (*T, error) {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	resp, err := l.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent {
		return nil, ErrNoSession
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, &GetError{Path: path, Code: resp.StatusCode}
	}
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	return &out, nil
}

func uriList(uris []string) (string, error) {
	if len(uris) == 0 || len(uris) > maxURIsPerLibraryQuery {
		return "", fmt.Errorf("need 1 to %d uris, got %d", maxURIsPerLibraryQuery, len(uris))
	}
	return strings.Join(uris, ","), nil
}

func (l *LibrespotApiClient) GetStatus(ctx context.Context) (*models.Status, error) {
	return getJSON[models.Status](l, ctx, statusPath, nil)
}

func (l *LibrespotApiClient) SetRepeatContext(ctx context.Context, repeat bool) int {
	return l.postJSON(ctx, repeatContextPath, models.RepeatContextRequest{RepeatContext: repeat})
}

func (l *LibrespotApiClient) SetRepeatTrack(ctx context.Context, repeat bool) int {
	return l.postJSON(ctx, repeatTrackPath, models.RepeatTrackRequest{RepeatTrack: repeat})
}

func (l *LibrespotApiClient) AddToQueue(ctx context.Context, uri string) int {
	return l.postJSON(ctx, addToQueuePath, models.AddToQueueRequest{URI: uri})
}

// GetQueue lists the user-queued items plus up to limit context items.
func (l *LibrespotApiClient) GetQueue(ctx context.Context, limit int) (*models.QueueResponse, error) {
	return getJSON[models.QueueResponse](l, ctx, queuePath, url.Values{"limit": {strconv.Itoa(limit)}})
}

// RemoveFromQueue removes the user-queued item at index of the GetQueue list.
func (l *LibrespotApiClient) RemoveFromQueue(ctx context.Context, index int, uri string) int {
	return l.postJSON(ctx, queueRemovePath, models.QueueItemRequest{Index: index, URI: uri})
}

// SkipTo plays the item at index of the GetQueue list.
func (l *LibrespotApiClient) SkipTo(ctx context.Context, index int, uri string) int {
	return l.postJSON(ctx, skipToPath, models.QueueItemRequest{Index: index, URI: uri})
}

// SetOutput switches the audio output device; "" selects the default one.
func (l *LibrespotApiClient) SetOutput(ctx context.Context, device string) int {
	return l.postJSON(ctx, outputPath, models.OutputRequest{Device: device})
}

// GetLiked reports for each of 1 to 50 track URIs whether it is in Liked Songs.
func (l *LibrespotApiClient) GetLiked(ctx context.Context, uris []string) (*models.LikedStates, error) {
	list, err := uriList(uris)
	if err != nil {
		return nil, err
	}
	return getJSON[models.LikedStates](l, ctx, likedPath, url.Values{"uris": {list}})
}

func (l *LibrespotApiClient) SetLiked(ctx context.Context, uris []string, liked bool) int {
	return l.postJSON(ctx, likedPath, models.SetLikedRequest{URIs: uris, Liked: liked})
}

func (l *LibrespotApiClient) GetPlaylists(ctx context.Context, offset int, limit int) (*models.LibraryPlaylists, error) {
	return getJSON[models.LibraryPlaylists](l, ctx, playlistsPath, url.Values{
		"offset": {strconv.Itoa(max(offset, 0))},
		"limit":  {strconv.Itoa(limit)},
	})
}

// PlaylistAddTracks appends, so it is sent once and never retried: a request
// that failed on the way back may already have been applied.
func (l *LibrespotApiClient) PlaylistAddTracks(ctx context.Context, playlistURI string, uris []string) int {
	raw, err := json.Marshal(models.PlaylistAddTracksRequest{PlaylistURI: playlistURI, URIs: uris})
	if err != nil {
		return http.StatusInternalServerError
	}
	return l.doOnce(ctx, playlistAddTracksPath, raw)
}

// PlaylistContains reports for each of 1 to 50 URIs whether the playlist holds it.
func (l *LibrespotApiClient) PlaylistContains(ctx context.Context, playlistURI string, uris []string) (*models.PlaylistContains, error) {
	list, err := uriList(uris)
	if err != nil {
		return nil, err
	}
	return getJSON[models.PlaylistContains](l, ctx, playlistContainsPath, url.Values{"playlist_uri": {playlistURI}, "uris": {list}})
}

// PlaylistCreate makes an empty private playlist at the top of the library and
// returns its URI. It is sent once and never retried, on any failure: a request
// whose answer was lost may already have created the playlist.
func (l *LibrespotApiClient) PlaylistCreate(ctx context.Context, name string) (string, int) {
	raw, _ := json.Marshal(models.PlaylistCreateRequest{Name: name})
	resp, code := l.doOnceResponse(ctx, playlistCreatePath, raw)
	if resp == nil {
		return "", code
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest || resp.StatusCode == http.StatusNoContent {
		return "", resp.StatusCode
	}
	var out models.PlaylistCreated
	if json.NewDecoder(resp.Body).Decode(&out) != nil || out.URI == "" {
		return "", http.StatusInternalServerError
	}
	return out.URI, resp.StatusCode
}

func (l *LibrespotApiClient) PlaylistRename(ctx context.Context, playlistURI, name string) int {
	return l.postJSON(ctx, playlistRenamePath, models.PlaylistRenameRequest{PlaylistURI: playlistURI, Name: name})
}

// PlaylistRemoveTrack removes the entry of uri at position; 409 means it moved.
func (l *LibrespotApiClient) PlaylistRemoveTrack(ctx context.Context, playlistURI, uri string, position int) int {
	return l.postJSON(ctx, playlistRemoveTrackPath, models.PlaylistRemoveTrackRequest{PlaylistURI: playlistURI, URI: uri, Position: position})
}

// PlaylistMoveTrack moves the entry of uri from one position to another; 409 means it moved.
func (l *LibrespotApiClient) PlaylistMoveTrack(ctx context.Context, playlistURI, uri string, from, to int) int {
	return l.postJSON(ctx, playlistMoveTrackPath, models.PlaylistMoveTrackRequest{PlaylistURI: playlistURI, URI: uri, From: from, To: to})
}

// PlaylistRemove deletes an owned playlist or unfollows any other.
func (l *LibrespotApiClient) PlaylistRemove(ctx context.Context, playlistURI string) int {
	return l.postJSON(ctx, playlistRemovePath, models.PlaylistRemoveRequest{PlaylistURI: playlistURI})
}
