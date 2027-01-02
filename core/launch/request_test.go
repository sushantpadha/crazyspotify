package launch

import (
	"errors"
	"strings"
	"testing"
)

const id = "4uLU6hMCjMI75M1A2tKUQC"

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		args string
		want Request
	}{
		{"karma police", Request{Kind: Song, Query: "karma police"}},
		{"song artist of the year", Request{Kind: Song, Query: "artist of the year"}},
		{"Artist radiohead", Request{Kind: Artist, Query: "radiohead"}},
		{"playlist late night", Request{Kind: Playlist, Query: "late night"}},
		{"album ok  computer", Request{Kind: Album, Query: "ok computer"}},
		{"song -- -1", Request{Kind: Song, Query: "-1"}},
		{"spotify:track:" + id, Request{Kind: Song, URI: "spotify:track:" + id}},
		{"artist spotify:track:" + id, Request{Kind: Song, URI: "spotify:track:" + id}},
		{"spotify:user:me:playlist:" + id, Request{Kind: Playlist, URI: "spotify:playlist:" + id}},
		{"https://open.spotify.com/playlist/" + id + "?si=abc&pi=1", Request{Kind: Playlist, URI: "spotify:playlist:" + id}},
		{"https://open.spotify.com/intl-de/artist/" + id + "/", Request{Kind: Artist, URI: "spotify:artist:" + id}},
		{"https://open.spotify.com/embed/album/" + id, Request{Kind: Album, URI: "spotify:album:" + id}},
		{"https://open.spotify.com/user/me/playlist/" + id, Request{Kind: Playlist, URI: "spotify:playlist:" + id}},
		{"open.spotify.com/track/" + id, Request{Kind: Song, URI: "spotify:track:" + id}},
	} {
		got, err := Parse(strings.Split(tc.args, " "))
		if err != nil || got != tc.want {
			t.Errorf("Parse(%q) = %+v, %v, want %+v", tc.args, got, err, tc.want)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for args, want := range map[string]string{
		"artist --shuffle x":                     "unknown flag --shuffle",
		"https://example.com/track/" + id:        "not a Spotify link",
		"https://spotify.link/abc":               "short spotify.link",
		"https://open.spotify.com/episode/" + id: "only links to songs",
		"https://open.spotify.com/":              "doesn't name",
		"https://open.spotify.com/track/short":   "incomplete",
		"spotify:track:" + id + " extra":         "incomplete",
	} {
		if r, err := Parse(strings.Split(args, " ")); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%q) = %+v, %v, want an error with %q", args, r, err, want)
		}
	}
	for _, args := range [][]string{nil, {"artist"}, {""}, {"song", " "}, {"--"}} {
		if _, err := Parse(args); !errors.Is(err, ErrUsage) {
			t.Errorf("Parse(%q) error = %v, want ErrUsage", args, err)
		}
	}
}
