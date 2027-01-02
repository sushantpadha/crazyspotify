package cli

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sushantpadha/crazyspotify/core/auth"
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakewebapi"
	"github.com/sushantpadha/crazyspotify/librespot/models"
)

func TestParsePlayUsage(t *testing.T) {
	for _, tc := range []struct {
		args      []string
		code      int
		out, errw string
	}{
		{[]string{"--help"}, 0, "Usage: crazyspotify play", ""},
		{nil, 1, "", "Usage: crazyspotify play"},
		{[]string{"artist"}, 1, "", "Usage: crazyspotify play"},
		{[]string{"https://example.com/x"}, 1, "", "play: that is not a Spotify link"},
	} {
		var out, errw bytes.Buffer
		_, code, done := parsePlay(tc.args, &out, &errw)
		if !done || code != tc.code || !strings.HasPrefix(out.String(), tc.out) || !strings.HasPrefix(errw.String(), tc.errw) ||
			(out.Len() > 0) != (tc.out != "") || (errw.Len() > 0) != (tc.errw != "") {
			t.Errorf("%q: done %v, code %d, out %q, err %q", tc.args, done, code, out.String(), errw.String())
		}
	}
	if req, _, done := parsePlay([]string{"artist", "x"}, nil, nil); done || req.Query != "x" {
		t.Errorf("good arguments: %+v, done %v", req, done)
	}
}

type playRig struct {
	daemon    *fakedaemon.Server
	env       playEnv
	out, errw bytes.Buffer
}

func remote(t *testing.T, addr string) *player.Player {
	t.Helper()
	u, err := url.Parse(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(u.Port())
	return player.Remote(u.Hostname(), port)
}

func newPlayRig(t *testing.T, in string, term bool) *playRig {
	t.Helper()
	r := &playRig{daemon: fakedaemon.New(t)}
	r.daemon.SetPlaylists([]models.LibraryPlaylist{
		{URI: "spotify:playlist:gym", Name: "Gym\x1b[2J", Length: 3},
		{URI: "spotify:playlist:n1", Name: "Night Drive", Length: 12},
		{URI: "spotify:playlist:n2", Name: "Night Shift", Length: 1},
	})
	web := fakewebapi.New(t)
	r.env = playEnv{in: strings.NewReader(in), out: &r.out, err: &r.errw, isTerminal: func() bool { return term },
		daemon: remote(t, r.daemon.URL()), readyWait: time.Second,
		search: func() (launch.Searcher, error) { return web.Client(), nil }}
	return r
}

// played is what the daemon was asked to play.
func (r *playRig) played() (uris []string) {
	for _, q := range r.daemon.Requests() {
		if q.Path == "/player/play" {
			uris = append(uris, q.Body["uri"].(string))
		}
	}
	return uris
}

func TestPlayInRunning(t *testing.T) {
	own := launch.Request{Kind: launch.Playlist, Query: "night"}
	for name, tc := range map[string]struct {
		req      launch.Request
		in       string
		term     bool
		code     int
		played   string
		out, err string
	}{
		"link":         {req: launch.Request{Kind: launch.Album, URI: "spotify:album:a"}, played: "spotify:album:a", out: "Playing the linked album in"},
		"song":         {req: launch.Request{Kind: launch.Song, Query: "track 01"}, played: "spotify:track:found01", out: "Playing Track 01 · Artist 01"},
		"own playlist": {req: launch.Request{Kind: launch.Playlist, Query: "gym"}, played: "spotify:playlist:gym", out: "Playing Gym · 3 songs in"},
		"picked":       {req: own, in: "2\n", term: true, played: "spotify:playlist:n2", out: "  1  Night Drive · 12 songs\n  2  Night Shift · 1 song\n"},
		"cancelled":    {req: own, in: "\n", term: true, code: 1, out: "Which playlist?", err: "nothing played"},
		"out of range": {req: own, in: "3\n", term: true, code: 1, out: "Which playlist?", err: "nothing played"},
		"no terminal":  {req: own, in: "1\n", code: 1, err: "  2  Night Shift · 1 song\nplay: nothing played. Use a longer name or a link"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newPlayRig(t, tc.in, tc.term)
			running, code := playRun(r.env, tc.req)
			if !running || code != tc.code || strings.Join(r.played(), " ") != tc.played {
				t.Fatalf("running %v, code %d, played %v\n%s%s", running, code, r.played(), r.out.String(), r.errw.String())
			}
			if !strings.Contains(r.out.String(), tc.out) || !strings.Contains(r.errw.String(), tc.err) ||
				(tc.out == "" && r.out.Len() > 0) || (tc.err == "" && r.errw.Len() > 0) {
				t.Fatalf("out %q\nerr %q", r.out.String(), r.errw.String())
			}
			if strings.Contains(r.out.String(), "\x1b") {
				t.Fatalf("escape sequence printed: %q", r.out.String())
			}
		})
	}
}

func TestPlayInRunningFailures(t *testing.T) {
	r := newPlayRig(t, "", false)
	r.env.search = func() (launch.Searcher, error) { return nil, auth.ErrTokenNotFound }
	if _, code := playRun(r.env, launch.Request{Kind: launch.Song, Query: "x"}); code != 1 || !strings.Contains(r.errw.String(), "not signed in") {
		t.Errorf("no login: code %d, %q", code, r.errw.String())
	}

	r = newPlayRig(t, "", false)
	r.daemon.SetStatus("/player/play", http.StatusNotFound)
	if _, code := playRun(r.env, launch.Request{Kind: launch.Playlist, Query: "gym"}); code != 1 || !strings.Contains(r.errw.String(), "couldn't play Gym") {
		t.Errorf("refused: code %d, %q", code, r.errw.String())
	}

	r = newPlayRig(t, "", false)
	r.daemon.SetStatus("/", http.StatusServiceUnavailable)
	r.env.readyWait = 50 * time.Millisecond
	if _, code := playRun(r.env, launch.Request{URI: "spotify:album:a"}); code != 1 || !strings.Contains(r.errw.String(), "not connected to Spotify") {
		t.Errorf("not ready: code %d, %q", code, r.errw.String())
	}
}

// Nothing running, or another program on the port: the app starts as usual.
func TestPlayNotRunning(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }))
	gone := httptest.NewServer(nil)
	gone.Close()
	defer other.Close()
	for _, addr := range []string{other.URL, gone.URL} {
		if remote(t, addr).Answers(context.Background()) {
			t.Errorf("%s taken for a crazyspotify", addr)
		}
		if running, code := playRun(playEnv{daemon: remote(t, addr)}, launch.Request{URI: "x"}); running || code != 0 {
			t.Errorf("running %v, code %d", running, code)
		}
	}
}
