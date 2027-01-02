// Package launch is what `crazyspotify play` asks for: it reads the command
// line and finds the song, album, artist or playlist to start with.
package launch

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Kind is what a request names.
type Kind string

const (
	Song     Kind = "song"
	Album    Kind = "album"
	Artist   Kind = "artist"
	Playlist Kind = "playlist"
)

// Request is one thing to play. A link gives URI, a name gives Query. The zero
// value asks for nothing.
type Request struct {
	Kind  Kind
	Query string
	URI   string
}

// IsZero reports whether r asks for nothing.
func (r Request) IsZero() bool { return r == Request{} }

// Linked is what a request with a URI plays. Its real name is not known.
func (r Request) Linked() Item {
	return Item{URI: r.URI, Name: "the linked " + string(r.Kind)}
}

// ErrUsage is returned for a command line that names nothing to play.
var ErrUsage = errors.New("nothing to play was named")

// Parse reads the words after `play`. The first may be a kind; without one the
// words name a song. A Spotify link plays what it points to, whatever the kind.
func Parse(args []string) (Request, error) {
	r := Request{Kind: Song}
	if len(args) > 0 {
		switch k := Kind(strings.ToLower(args[0])); k {
		case Song, Album, Artist, Playlist:
			r.Kind, args = k, args[1:]
		}
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if args[0] != "--" {
			return Request{}, fmt.Errorf("unknown flag %s", args[0])
		}
		args = args[1:]
	}
	name := strings.Join(strings.Fields(strings.Join(args, " ")), " ")
	if name == "" {
		return Request{}, ErrUsage
	}
	if isLink(name) {
		kind, uri, err := parseLink(name)
		return Request{Kind: kind, URI: uri}, err
	}
	r.Query = name
	return r, nil
}

var (
	linkRe = regexp.MustCompile(`(?i)^(https?://|(open|play)\.spotify\.com/|spotify\.link/|spotify:[a-z]+:)`)
	idRe   = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)
)

func isLink(s string) bool { return linkRe.MatchString(s) }

var linkKinds = map[string]Kind{"track": Song, "album": Album, "artist": Artist, "playlist": Playlist}

// parseLink turns an open.spotify.com address or a spotify: URI into a URI the
// daemon plays. Share parameters, a language prefix (/intl-de/), /embed/ and
// the old /user/<name>/playlist/ form are dropped.
func parseLink(s string) (Kind, string, error) {
	var parts []string
	if strings.HasPrefix(strings.ToLower(s), "spotify:") {
		s, _, _ = strings.Cut(s, "?")
		parts = strings.Split(s, ":")
	} else {
		if !strings.Contains(s, "://") {
			s = "https://" + s
		}
		u, err := url.Parse(s)
		if err != nil {
			return "", "", errors.New("that link can't be read")
		}
		switch strings.ToLower(u.Hostname()) {
		case "open.spotify.com", "play.spotify.com":
		case "spotify.link":
			return "", "", errors.New("short spotify.link addresses don't work here; open it in a browser and copy the open.spotify.com address")
		default:
			return "", "", errors.New("that is not a Spotify link")
		}
		parts = strings.Split(strings.Trim(u.Path, "/"), "/")
	}
	if len(parts) < 2 {
		return "", "", errors.New("that link doesn't name a song, album, artist or playlist")
	}
	typ, id := strings.ToLower(parts[len(parts)-2]), parts[len(parts)-1]
	kind, ok := linkKinds[typ]
	if !ok {
		return "", "", errors.New("only links to songs, albums, artists and playlists can be played")
	}
	if !idRe.MatchString(id) {
		return "", "", errors.New("that link is incomplete; copy it again from Spotify")
	}
	return kind, "spotify:" + typ + ":" + id, nil
}
