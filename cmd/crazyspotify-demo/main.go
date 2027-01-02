// Command crazyspotify-demo runs the real crazyspotify UI against in-process fakes and an
// invented library: no Spotify account, network, daemon or secrets. It exists
// to record screenshots and GIFs (docs/vhs) and is not part of the release.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/rs/zerolog"

	"github.com/sushantpadha/crazyspotify/cli"
	"github.com/sushantpadha/crazyspotify/core/history"
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/logger"
	corelyrics "github.com/sushantpadha/crazyspotify/core/lyrics"
	coreplayer "github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/core/state"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakedaemon"
	"github.com/sushantpadha/crazyspotify/internal/testkit/fakewebapi"
	"github.com/sushantpadha/crazyspotify/librespot"
	"github.com/sushantpadha/crazyspotify/librespot/models"
	"github.com/sushantpadha/crazyspotify/ui/v1/app"
)

const childEnv = "CRAZYSPOTIFY_DEMO_CHILD"

// tb lets the test fakes run outside a test.
type tb struct{ testingTB }

func main() {
	theme := flag.String("theme", "default", "theme: "+strings.Join(utils.ThemeNames(), ", "))
	smoke := flag.Bool("smoke", false, "render one frame without a terminal, print it and exit (release check)")
	flag.Parse()
	if os.Getenv(childEnv) == "" {
		os.Exit(reexec())
	}
	logger.Log = zerolog.Nop()
	var start launch.Request
	if flag.Arg(0) == "play" {
		start = cli.ParsePlay(flag.Args())
	}
	if err := run(*theme, *smoke, start); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// reexec runs this binary again with every config, state and log dir under a
// temp dir (they are read at package init, so setting env in-process is too late)
// and a fake cava first on PATH.
func reexec() int {
	dir, err := os.MkdirTemp("", "crazyspotify-demo-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "bin")
	_ = os.MkdirAll(bin, 0o755)
	if err := os.WriteFile(filepath.Join(bin, "cava"), []byte(fakeCava), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cmd := exec.Command(os.Args[0], os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(withoutEnv(os.Environ(), "SKINS_DIR"),
		childEnv+"=1",
		"HOME="+filepath.Join(dir, "home"),
		"XDG_CONFIG_HOME="+filepath.Join(dir, "config"),
		"XDG_STATE_HOME="+filepath.Join(dir, "state"),
		"XDG_CACHE_HOME="+filepath.Join(dir, "cache"),
		"XDG_RUNTIME_DIR="+filepath.Join(dir, "run"),
		"CRAZYSPOTIFY_STATE_DIR="+filepath.Join(dir, "state", "crazyspotify"),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

// withoutEnv drops name from an environment list.
func withoutEnv(env []string, name string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, name+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// fakeCava prints moving bars in cava's raw ascii format (0..16 per bar).
const fakeCava = `#!/bin/sh
bars=$(sed -n 's/^bars *= *//p' "$2")
exec awk -v n="${bars:-24}" 'BEGIN { srand(); for (t = 0; ; t++) { for (i = 0; i < n; i++) { v = int(8 + 6 * sin(t / 4 + i / 3) * sin(t / 9 + i / 5) + rand() * 3); if (v > 16) v = 16; if (v < 0) v = 0; printf "%d;", v } printf "\n"; fflush(); system("sleep 0.05") } }'
`

func run(theme string, smoke bool, start launch.Request) error {
	cfg := utils.DefaultConfig()
	cfg.Cache.Enabled = false
	cfg.Session.Resume = false
	cfg.Lyrics.Enabled = true
	cfg.Hooks.OnTrackChange = nil
	cfg.Theme.Name = theme
	defer utils.SetConfig(cfg)()

	c := newCatalog()
	seedHistory(c)

	t := &tb{}
	d := fakedaemon.New(t)
	web := fakewebapi.New(t)
	seedDaemon(d, c)
	serveWeb(web, c, d)
	go (&sim{d: d, c: c}).run()

	front := httptest.NewServer(daemonFront(d, c))
	defer front.Close()
	p := coreplayer.NewWithLibrespot(librespot.Connect(context.Background(), front.URL))
	if smoke {
		frame, err := app.SmokeDemo(p, web.Client(), lyricsProvider{}, coverProvider{}, 120, 40)
		fmt.Print(ansi.Strip(frame))
		return err
	}
	return app.RunDemo(p, web.Client(), lyricsProvider{}, coverProvider{}, start)
}

// seedDaemon gives the fake daemon the liked songs and playlists.
func seedDaemon(d *fakedaemon.Server, c *catalog) {
	d.SetLiked(mapSlice(c.Liked, func(t *track) string { return t.URI })...)
	d.SetPlaylists(mapSlice(c.Playlists, func(p *playlist) models.LibraryPlaylist {
		return models.LibraryPlaylist{URI: "spotify:playlist:" + p.ID, Name: p.Name, Description: p.Desc, OwnerUsername: "demo", Length: len(p.Tracks), CanEdit: true}
	}))
	for _, p := range c.Playlists {
		d.SetPlaylistTracks("spotify:playlist:"+p.ID, mapSlice(p.Tracks, func(t *track) string { return t.URI })...)
	}
}

// daemonFront answers /resolver/tracks with real paging and forwards the rest
// (including the /events websocket) to the fake daemon.
func daemonFront(d *fakedaemon.Server, c *catalog) http.Handler {
	target, _ := url.Parse(d.URL())
	proxy := httputil.NewSingleHostReverseProxy(target)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/resolver/tracks" {
			proxy.ServeHTTP(w, r)
			return
		}
		q := r.URL.Query()
		uri := q.Get("uri")
		// The fake daemon holds edits (create, add, remove, move) made through the app.
		all := c.tracks(d.PlaylistTracks(uri))
		off, _ := strconv.Atoi(q.Get("offset"))
		lim, _ := strconv.Atoi(q.Get("limit"))
		off = min(max(off, 0), len(all))
		end := min(off+max(lim, 1), len(all))
		resp := models.ResolveTracksResponse{URI: uri, Offset: off, Limit: lim, Total: len(all), HasNext: end < len(all)}
		for i, t := range all[off:end] {
			resp.Tracks = append(resp.Tracks, models.ResolvedTrack{
				URI: t.URI, Name: t.Name, Artists: []string{t.Artist}, AlbumName: t.Album, DurationMs: t.DurMs,
				Metadata: map[string]string{"added_at": time.Date(2026, 1, 1+off+i, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})
}

// seedHistory gives the "recent" screen something to show.
func seedHistory(c *catalog) {
	type file struct {
		Version int             `json:"version"`
		Entries []history.Entry `json:"entries"`
	}
	f := file{Version: 1}
	now := time.Now()
	for i, ix := range []int{3, 11, 17, 22, 26, 31, 35, 40, 44, 47} {
		t := c.Tracks[ix%len(c.Tracks)]
		e := history.Entry{URI: t.URI, Name: t.Name, Artists: []string{t.Artist}, Album: t.Album, PlayedAt: now.Add(-time.Duration(i+1) * 47 * time.Minute)}
		if i%2 == 0 {
			p := c.Playlists[i%len(c.Playlists)]
			e.ContextURI, e.ContextName = "spotify:playlist:"+p.ID, p.Name
		}
		f.Entries = append(f.Entries, e)
		if i == 0 {
			f.Entries = append(f.Entries, autoplayed(c, now)...)
		}
	}
	_ = state.Save("history.json", f)
}

// autoplayed is a run of autoplayed songs, one of them heard twice, just below
// the newest play.
func autoplayed(c *catalog, now time.Time) []history.Entry {
	var out []history.Entry
	for i, ix := range []int{41, 13, 29, 41, 50} {
		t := c.Tracks[ix]
		out = append(out, history.Entry{URI: t.URI, Name: t.Name, Artists: []string{t.Artist}, Album: t.Album,
			PlayedAt: now.Add(-time.Duration(50+3*i) * time.Minute), Auto: true})
	}
	return out
}

// lyricsProvider invents synced lyrics for any track, so no lyrics site is contacted.
type lyricsProvider struct{}

func (lyricsProvider) Get(_ context.Context, q corelyrics.Query) (corelyrics.Result, error) {
	verses := []string{
		"The lamp is low and the kettle sings",
		"Every map I drew had a missing street",
		"We kept the windows open for the weather",
		"Count the small lights as they come on",
		"Nothing here is made of anything real",
		"Hold the line while the morning loads",
		"Carry me over the quiet part",
		"Somewhere a radio is playing us back",
	}
	res := corelyrics.Result{Found: true, Synced: true}
	for i := 0; i*7000 < q.DurationSec*1000; i++ {
		res.Lines = append(res.Lines, corelyrics.Line{AtMs: 5000 + i*7000, Text: strings.ToLower(verses[(i+len(q.Title))%len(verses)])})
	}
	return res, nil
}
