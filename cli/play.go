package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sushantpadha/crazyspotify/core/auth"
	"github.com/sushantpadha/crazyspotify/core/launch"
	"github.com/sushantpadha/crazyspotify/core/player"
	"github.com/sushantpadha/crazyspotify/core/utils"
	"github.com/sushantpadha/crazyspotify/spotify"
)

const playUsage = `Usage: crazyspotify play [song|album|artist|playlist] <name or Spotify link>
Starts crazyspotify and plays it. If crazyspotify is already running, it plays there.
A name without a kind is a song. Playlists are looked for in your library first.
Examples:
  crazyspotify play karma police
  crazyspotify play artist radiohead
  crazyspotify play playlist late night
  crazyspotify play "https://open.spotify.com/playlist/..."`

// ParsePlay reads the arguments of `crazyspotify play`. It exits on a bad
// command line and on --help.
func ParsePlay(args []string) launch.Request {
	req, code, done := parsePlay(args[1:], os.Stdout, os.Stderr)
	if done {
		os.Exit(code)
	}
	return req
}

func parsePlay(args []string, out, errw io.Writer) (req launch.Request, code int, done bool) {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(out, playUsage)
		return req, 0, true
	}
	req, err := launch.Parse(args)
	switch {
	case errors.Is(err, launch.ErrUsage):
		fmt.Fprintln(errw, playUsage)
		return req, 1, true
	case err != nil:
		fmt.Fprintln(errw, "play:", clean(err.Error()))
		return req, 1, true
	}
	return req, 0, false
}

// playEnv holds what playing in a running crazyspotify touches, so tests can
// replace it.
type playEnv struct {
	in         io.Reader
	out, err   io.Writer
	isTerminal func() bool
	daemon     *player.Player
	search     func() (launch.Searcher, error)
	readyWait  time.Duration
}

// PlayInRunning plays req in the crazyspotify that is already running, and
// reports false when there is none. It exits when that fails: a second app
// could not start its daemon anyway.
func PlayInRunning(req launch.Request) bool {
	cfg := utils.GetConfig().Librespot
	env := playEnv{in: os.Stdin, out: os.Stdout, err: os.Stderr, isTerminal: stdinIsTerminal,
		daemon: player.Remote(cfg.Host, cfg.Port), readyWait: 10 * time.Second,
		search: func() (launch.Searcher, error) { return spotify.NewSpotifyClient(context.Background(), auth.New()) }}
	running, code := playRun(env, req)
	if code != 0 {
		os.Exit(code)
	}
	return running
}

func playRun(env playEnv, req launch.Request) (running bool, code int) {
	ctx := context.Background()
	if !env.daemon.Answers(ctx) {
		return false, 0
	}
	if err := playThere(ctx, env, req); err != nil {
		fmt.Fprintln(env.err, "play:", clean(err.Error()))
		return true, 1
	}
	return true, 0
}

func playThere(ctx context.Context, env playEnv, req launch.Request) error {
	wait, cancel := context.WithTimeout(ctx, env.readyWait)
	defer cancel()
	if env.daemon.WaitPlaybackReady(wait) != nil {
		return errors.New("crazyspotify is already running but not connected to Spotify. Finish signing in there, then try again")
	}
	it := req.Linked()
	if req.URI == "" {
		var err error
		if it, err = find(env, req); err != nil {
			return err
		}
	}
	if err := env.daemon.PlayTrack(ctx, it.URI, ""); err != nil {
		return fmt.Errorf("couldn't play %s: %w", it.Name, err)
	}
	fmt.Fprintf(env.out, "Playing %s in the crazyspotify that is already running.\n", clean(it.String()))
	return nil
}

func find(env playEnv, req launch.Request) (launch.Item, error) {
	res, err := launch.Find(launch.Catalog{Playlists: env.daemon.Playlists, Search: env.search}, req)
	switch {
	case spotify.IsAuthError(err):
		return launch.Item{}, errors.New("not signed in. Run crazyspotify, log in, then try again")
	case err != nil:
		return launch.Item{}, err
	case res.Play != nil:
		return *res.Play, nil
	case len(res.Choices) == 0:
		return launch.Item{}, fmt.Errorf("no %s found for %q", req.Kind, req.Query)
	}
	return pick(env, res)
}

// pick asks which of several matches to play, on stderr so that the question is
// seen when stdout is redirected. Without a terminal it only lists them, and a
// longer name or a link settles it.
func pick(env playEnv, res launch.Result) (launch.Item, error) {
	w := env.err
	fmt.Fprintln(w, res.Question)
	for i, it := range res.Choices {
		fmt.Fprintf(w, "%3d  %s\n", i+1, clean(it.String()))
	}
	if !env.isTerminal() {
		return launch.Item{}, errors.New("nothing played. Use a longer name or a link")
	}
	fmt.Fprintf(w, "Number (enter to cancel): ")
	line, _ := bufio.NewReader(env.in).ReadString('\n')
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > len(res.Choices) {
		return launch.Item{}, errors.New("nothing played")
	}
	return res.Choices[n-1], nil
}
