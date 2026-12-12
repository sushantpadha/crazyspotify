# crazyspotify

TUI Spotify client (Mac/Linux) because I hate Electron apps. Forked from
[lazyspotify](https://github.com/dubeyKartikay/lazyspotify).

crazyspotify is a fun little side project. The Spotify desktop app is an Electron app, and on my
mediocre laptop it ate more RAM than everything else I had open. So I took
[lazyspotify](https://github.com/dubeyKartikay/lazyspotify) by Kartikay Dubey, a terminal
Spotify player, and kept adding the features my friends and I asked for: a queue, lyrics, a
visualizer, playlist editing and themes. Claude wrote almost all of the new code. Merging these
changes back into lazyspotify is a future plan.

![crazyspotify playing a playlist](docs/assets/hero.gif)

## Setup and features, but I value your time

Things you need to know:

- You need **Spotify Premium**. Free accounts can't stream through a third-party player.
- Install on Ubuntu 24.04 or 26.04 with one command:
  `curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh`
- You register your own free app on the
  [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) and paste its Client ID
  into the config. It stays in Spotify's development mode, which is fine because you are its only
  user. Each friend registers their own app. The steps are in [First run](#first-run).
- The first launch asks you to log in to Spotify twice in the browser, once for your library and
  once to pair the player. After that it starts straight into the player.
- If something is off, run `crazyspotify doctor`. It checks your setup and prints a fix for each
  problem.

How it plays music: crazyspotify does not use the Spotify app. It starts a small background
program, the daemon, that logs in to Spotify and plays the audio itself. The daemon shows up as a
device in Spotify Connect, so you can also control it from your phone. The terminal app is only
the screen and keyboard on top of it. We ship our own fork of the daemon,
[sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot), because the queue and
playlist editing needed new features in it. The package installs it for you.

A typical session goes like this:

1. Run `crazyspotify`. Your last track is loaded, paused where you left it.
2. Press `P` to open your library. `tab` switches between playlists, songs, albums, artists and
   recent.
3. Move with the up and down arrows, press `enter` to open a playlist or play a song, and
   `backspace` to go back.
4. Press `/` to search all of Spotify, or `f` to filter the list you are in.
5. Press `a` on a song to queue it, and `Q` to see the queue.
6. Press `?` whenever you forget a key.

The keys a newcomer needs:

| Key | Action |
| --- | --- |
| `space` | play / pause |
| `n` / `N` | next / previous track |
| `left` / `right` | seek |
| `P` | open the library panel, then full screen, then close |
| `/` / `f` | search Spotify / filter the current list |
| `a` / `Q` | add to queue / show queue |
| `L` / `+` | like / add to playlist |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `,` | settings, including themes |
| `?` | all keys |
| `ctrl+c` | quit |

## Tour

The player is a cassette tape with the track, artist and progress on it. Press `z` for zen mode,
which hides everything else.

![The cassette player](docs/assets/screens/player.png)

`P` opens your playlists, albums, liked songs and followed artists. Lists load from a disk cache,
so they appear at once and refresh in the background.

![Library in the side panel](docs/assets/screens/library.png)

`a` adds a song to the queue and `Q` shows it. In the queue you can jump to a song or remove one.

![Queue overlay](docs/assets/screens/queue.png)

`/` searches all of Spotify. `f` filters the current list as you type.

![Search results](docs/assets/screens/search.png)

![Filtering a playlist](docs/assets/screens/filter.png)

The Recent tab lists what you played lately. `R` switches it between songs and playlists or
albums.

![Recent tracks](docs/assets/screens/recent.png)

`y` shows synced lyrics under the player. They come from lrclib.net, so turning lyrics on sends
the track title, artist, album and duration there. Lyrics are off until you turn them on.

![Synced lyrics](docs/assets/screens/lyrics.png)

`v` shows an audio visualizer. It needs `cava`, which you install with `sudo apt install cava`.

![Visualizer](docs/assets/screens/visualizer.png)

Press `P` twice for a two-column full-screen view. `t` on a playlist pins it on the right, and
then `+` adds whatever you select on the left straight into it.

![Full-screen view with a pinned playlist](docs/assets/screens/fullscreen.png)

`,` opens settings. Changes apply at once and are saved to your config. You can pick a theme
(default, gruvbox or mono), a minimal cassette and the panel width, and turn lyrics, the
visualizer, resume and history on or off.

![Settings menu](docs/assets/screens/settings.png)

![Gruvbox theme](docs/assets/screens/theme-gruvbox.png)

A few more things it does:

- Wherever a playlist's songs are listed, `c` creates a playlist, `e` renames it, `x` removes a
  song, `J`/`K` move a song down or up, and `D` deletes the playlist.
- `o` picks the audio output device.
- It can run a command on every track change, for example `notify-send`, and it writes the
  current track to `$XDG_RUNTIME_DIR/crazyspotify/now-playing.json` for status bars. See
  [configuration](docs/configuration.md#track-change-hook).

## Install

The install script downloads the latest `.deb` from
[Releases](https://github.com/sushantpadha/crazyspotify/releases) and installs it with
`sudo apt install`. It works on Ubuntu 24.04 or 26.04 on amd64, and on derivatives such as Linux
Mint or Pop!_OS.

```sh
curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh
```

To install by hand, download `crazyspotify_<your Ubuntu version>_amd64.deb` and run
`sudo apt install ./crazyspotify_*.deb`. On other systems, [build from source](#build-from-source).

## First run

The Spotify app you register is free and takes about three minutes to set up.

1. Open the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) and log in.
2. Click "Create app". Use any name and description. Set the Redirect URI to
   `http://127.0.0.1:8287/callback` exactly, and tick "Web API" and "Web Playback SDK".
3. Copy the app's Client ID.
4. Run `crazyspotify` once. It creates `~/.config/crazyspotify/config.yml` and stops with a
   "missing required config value" message. Open that file and replace
   `your_spotify_app_client_id` with your Client ID:

   ```yaml
   auth:
     client_id: your_spotify_app_client_id
   ```

5. Run `crazyspotify` again. It shows a Spotify login link. Open it in your browser and approve
   the login. The same page then continues to Spotify's device pairing screen with the code
   already filled in. Approve that too.

## All keys

Press `?` in the app for the same list.

| Key | Action |
| --- | --- |
| `space` / `p` | play / pause |
| `n` / `N` | next / previous track |
| `left` / `right` | seek |
| `j` / `k` | volume down / up |
| `s` / `r` | shuffle / cycle repeat (off, context, track) |
| `P` | cycle the panel: closed, side, full screen |
| `enter` / `backspace` | open / go back |
| `tab` | next library tab; in full screen with a pinned playlist, switch column (`shift+tab` then cycles tabs) |
| `/` / `f` | search / filter the list |
| `a` / `Q` | add to queue / show queue |
| `L` / `+` | like / add to playlist |
| `c` `e` `x` `J` `K` `D` | create, rename, remove song, move down, move up, delete playlist |
| `t` | pin a playlist in full screen |
| `R` | in the Recent tab: switch songs / playlists |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `o` | output device |
| `,` | settings |
| `ctrl+c` | quit |

## Requirements

- Spotify Premium.
- Ubuntu 24.04 or 26.04 on amd64 for the packages. Other systems can build from source.
- A system keyring such as GNOME Keyring or KWallet, which desktop Ubuntu has. On a server or
  over SSH, use the file or command token store described in
  [configuration](docs/configuration.md#headless-and-non-keyring-setups).
- Optionally, `cava` for the visualizer, and `wl-clipboard`, `xclip` or `xsel` to copy the login
  link.

## Troubleshooting

`crazyspotify doctor` checks that a client ID is set, the saved login is readable, the daemon
runs, port 4040 is free, audio is reachable, `cava` is installed and the keyring is available.
Each failed check prints a fix.

If the daemon crashes, crazyspotify shows a crash screen with the daemon's last output. Press `r`
there to restart the daemon or `q` to quit.

If lists look stale or wrong, `crazyspotify cache clear` empties the library cache.

Logs are in `~/.config/crazyspotify/crazyspotify.log`, with `daemon.log` next to it.

To log in over SSH, open the login link in your local browser. When the browser fails to load
`http://127.0.0.1:8287/callback`, copy the full URL from the address bar, press `p` on
crazyspotify's login screen, paste the URL and press Enter.

Known limits: `J`/`K` can't move a song past the edge of the loaded page, and the queue view
lists at most 1024 queued tracks.

## Build from source

You need Go 1.25 or newer and the audio development libraries. Ubuntu's `golang` package is too
old, so get Go from [go.dev/dl](https://go.dev/dl/). `make daemon` clones our daemon fork into
`../go-librespot`, next to this repo, and builds it.

```sh
sudo apt install libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev
git clone https://github.com/sushantpadha/crazyspotify.git && cd crazyspotify
make daemon build
./target/crazyspotify
```

`make demo` runs the app against a fake Spotify with an invented library, so you can try it
without an account. All options are in [docs/configuration.md](docs/configuration.md).

## Credits

crazyspotify is a fork of [lazyspotify](https://github.com/dubeyKartikay/lazyspotify) by
Kartikay Dubey, which provides the core player, library browser and login flow. Playback runs on
[go-librespot](https://github.com/devgianlu/go-librespot) through our fork
[sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot), which adds the queue
and playlist-editing endpoints.

Claude wrote most of the code added in this fork. Claude Opus 5.5 planned and reviewed the work,
and Claude Sonnet 5.5 subagents wrote most of the code, all in Mogo.

crazyspotify is MIT licensed, like lazyspotify. See [LICENSE](LICENSE).
