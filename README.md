# crazyspotify

TUI Spotify client for Linux because I hate Electron apps. Forked from
[lazyspotify](https://github.com/dubeyKartikay/lazyspotify).

![crazyspotify playing a playlist](docs/assets/hero.gif)

My laptop is mediocre, and the Spotify desktop app is an Electron app. Together they used more RAM
than everything else I had open. So I took [lazyspotify](https://github.com/dubeyKartikay/lazyspotify),
Kartikay Dubey's terminal Spotify player, and started adding things. Then my friends started
asking for things too. A queue, lyrics, a visualizer, playlist editing, themes, a cassette that
spins.

It was lazy. Now it's crazy.

**Claude built almost all of it.** I picked the features, played with each build and complained.
Claude planned and wrote the code. It's a fun little tool, not a product. Merging the good parts
back into lazyspotify is a future plan.

## Setup and features, but I value your time

**You need Spotify Premium.** Spotify doesn't let free accounts stream through other players.

**Install it** on Ubuntu 24.04 or 26.04, or Mint, Pop!_OS and friends:

```sh
curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh
```

**Register your own Spotify app.** It's free and takes three minutes. You make an app on the
[Spotify Developer Dashboard](https://developer.spotify.com/dashboard) and paste its Client ID
into the config. The app stays in Spotify's development mode, which is fine because you're its
only user. Every friend registers their own. Exact steps are in [First run](#first-run).

**Log in twice, once.** The first launch opens two Spotify approvals in your browser. One lets
crazyspotify read your library and the other pairs the player. You won't see them again.

**Something broken?** Run `crazyspotify doctor`. It checks your setup and tells you how to fix
each thing it finds.

### How the music plays

crazyspotify never touches the Spotify app. It starts a small player in the background, called
the daemon, which logs in to Spotify and plays the audio itself. The daemon shows up as a device
in Spotify Connect, so your phone can control it too. The terminal app you look at is a remote
control for it.

The daemon is [go-librespot](https://github.com/devgianlu/go-librespot). We run our own fork,
[sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot), because the queue and
playlist editing needed things the original didn't have. The package installs it for you.

### Your first five minutes

1. Run `crazyspotify`. Your last track is waiting, paused where you left it.
2. Press `P` to open your library. `tab` flips between playlists, songs, albums, artists and
   recent.
3. Use the up and down arrows, `enter` to open or play, `backspace` to go back.
4. Press `/` to search all of Spotify, or `f` to filter the list in front of you.
5. Press `a` on a song to queue it and `Q` to see the queue.
6. Forgot a key? Press `?`.

These are the keys worth learning first:

| Key | Does |
| --- | --- |
| `space` | play / pause |
| `n` / `N` | next / previous track |
| `left` / `right` | seek |
| `P` | library panel, then full screen, then closed |
| `/` / `f` | search Spotify / filter this list |
| `a` / `Q` | add to queue / show queue |
| `L` / `+` | like / add to playlist |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `,` | settings and themes |
| `?` | every other key |
| `ctrl+c` | quit |

## The tour

**Watch the cassette.** The player is a tape with the track, artist and progress on it. `z` is
zen mode, which hides everything else.

![The cassette player](docs/assets/screens/player.png)

**Browse your library.** `P` opens your playlists, albums, liked songs and followed artists. They
load from a disk cache, so they show up at once and refresh in the background.

![Library in the side panel](docs/assets/screens/library.png)

**Queue up what's next.** `a` adds a song and `Q` shows the queue. From there you can jump to a
song or kick one out.

![Queue overlay](docs/assets/screens/queue.png)

**Find things fast.** `/` searches all of Spotify. `f` filters the current list as you type.

![Search results](docs/assets/screens/search.png)

![Filtering a playlist](docs/assets/screens/filter.png)

**Pick up where you left off.** The Recent tab lists what you played lately. `R` switches it
between songs and playlists or albums.

![Recent tracks](docs/assets/screens/recent.png)

**Sing along.** `y` shows synced lyrics under the player. They come from lrclib.net, so turning
them on sends the track title, artist, album and duration there. They're off until you turn them
on.

![Synced lyrics](docs/assets/screens/lyrics.png)

**See the music.** `v` turns on a visualizer. It needs `cava`, which is one
`sudo apt install cava` away.

![Visualizer](docs/assets/screens/visualizer.png)

**Go full screen.** Press `P` twice for two columns. `t` pins a playlist on the right, and then
`+` drops whatever you pick on the left straight into it.

![Full-screen view with a pinned playlist](docs/assets/screens/fullscreen.png)

**Make it yours.** `,` opens settings. Changes apply at once and get saved to your config. Pick a
theme (default, gruvbox or mono), a minimal cassette or a panel width, and turn lyrics, the
visualizer, resume and history on or off.

![Settings menu](docs/assets/screens/settings.png)

![Gruvbox theme](docs/assets/screens/theme-gruvbox.png)

**And a few more.** Wherever a playlist's songs are listed, `c` creates a playlist, `e` renames
it, `x` removes a song, `J`/`K` move a song down or up and `D` deletes the playlist. `o` picks the
speaker. crazyspotify can also run a command on every track change, `notify-send` for example,
and it writes the current track to `$XDG_RUNTIME_DIR/crazyspotify/now-playing.json` for status
bars. See [configuration](docs/configuration.md#track-change-hook).

## Install

The install script grabs the latest `.deb` from
[Releases](https://github.com/sushantpadha/crazyspotify/releases) and installs it with
`sudo apt install`. It works on Ubuntu 24.04 and 26.04 on amd64, and on derivatives.

```sh
curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh
```

To do it by hand, download `crazyspotify_<your Ubuntu version>_amd64.deb` and run
`sudo apt install ./crazyspotify_*.deb`. Anywhere else, [build from source](#build-from-source).

## First run

1. Open the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) and log in.
2. Click "Create app". Any name and description will do. Set the Redirect URI to
   `http://127.0.0.1:8287/callback` exactly, and tick "Web API" and "Web Playback SDK".
3. Copy the app's Client ID.
4. Run `crazyspotify` once. It creates `~/.config/crazyspotify/config.yml` and stops with a
   "missing required config value" message. Open that file and put your Client ID in place of
   `your_spotify_app_client_id`:

   ```yaml
   auth:
     client_id: your_spotify_app_client_id
   ```

5. Run `crazyspotify` again. It shows a Spotify login link. Open it and approve. The same page
   then moves on to Spotify's device pairing screen with the code already filled in. Approve that
   too, and you're in.

<details>
<summary>All the keys</summary>

Press `?` in the app for the same list.

| Key | Does |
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
| `R` | in the Recent tab, switch songs / playlists |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `o` | output device |
| `,` | settings |
| `ctrl+c` | quit |

</details>

<details>
<summary>Requirements</summary>

- Spotify Premium.
- Ubuntu 24.04 or 26.04 on amd64 for the packages. Other Linux systems can build from source.
- A system keyring such as GNOME Keyring or KWallet, which desktop Ubuntu has. On a server or
  over SSH, use the file or command token store described in
  [configuration](docs/configuration.md#headless-and-non-keyring-setups).
- Optionally, `cava` for the visualizer, and `wl-clipboard`, `xclip` or `xsel` to copy the login
  link.

</details>

<details>
<summary>Troubleshooting</summary>

`crazyspotify doctor` checks that a client ID is set, the saved login is readable, the daemon
runs, port 4040 is free, audio works, `cava` is installed and the keyring is available. Each
failed check prints a fix.

If the daemon crashes, crazyspotify shows a crash screen with the daemon's last words. Press `r`
to restart it or `q` to quit.

If lists look stale or wrong, `crazyspotify cache clear` empties the library cache.

Logs live in `~/.config/crazyspotify/crazyspotify.log`, with `daemon.log` next to it.

To log in over SSH, open the login link in your local browser. When the browser fails to load
`http://127.0.0.1:8287/callback`, copy the full URL from the address bar, press `p` on
crazyspotify's login screen, paste it and press Enter.

Known limits: `J`/`K` can't move a song past the edge of the loaded page, and the queue view shows
at most 1024 tracks.

</details>

<details>
<summary>Build from source</summary>

You need Go 1.25 or newer and the audio development libraries. Ubuntu's `golang` package is too
old, so get Go from [go.dev/dl](https://go.dev/dl/). `make daemon` clones our daemon fork into
`../go-librespot`, next to this repo, and builds it.

```sh
sudo apt install libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev
git clone https://github.com/sushantpadha/crazyspotify.git && cd crazyspotify
make daemon build
./target/crazyspotify
```

`make demo` runs the app against a fake Spotify with a made-up library, so you can poke at it
without an account. Every option is in [docs/configuration.md](docs/configuration.md).

</details>

## Credits

crazyspotify is a fork of [lazyspotify](https://github.com/dubeyKartikay/lazyspotify) by
Kartikay Dubey, which gave it the core player, library browser and login flow. Playback runs on
[go-librespot](https://github.com/devgianlu/go-librespot) through our fork
[sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot), which adds the queue
and playlist-editing endpoints.

Claude Opus 5.5 planned and reviewed the work, and Claude Sonnet 5.5 subagents wrote most of the
code, all in Mogo.

MIT licensed, like lazyspotify. See [LICENSE](LICENSE).
