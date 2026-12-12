# crazyspotify

Spotify in your terminal, with a spinning cassette deck, a play queue, lyrics and a visualizer.

![crazyspotify playing a playlist](docs/assets/hero.gif)

crazyspotify starts its own Spotify player in the background (a small daemon that shows up as a
device in Spotify Connect), so you don't need the Spotify desktop app. You browse your playlists, albums and liked songs, search, queue
tracks and edit playlists, all from the keyboard. It needs Spotify Premium.

## Install

On Ubuntu 24.04 or 26.04 (amd64), or a derivative such as Linux Mint or Pop!_OS:

```sh
curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh
```

The script downloads the latest `.deb` from
[Releases](https://github.com/sushantpadha/crazyspotify/releases) and installs it with
`sudo apt install`. You can also download `crazyspotify_<your Ubuntu version>_amd64.deb` yourself
and run `sudo apt install ./crazyspotify_*.deb`. The package includes the player daemon.

## First run

crazyspotify talks to Spotify through a Spotify app that you register yourself. It's free and
takes about three minutes.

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

After that, crazyspotify starts straight into the player. Run `crazyspotify doctor` at any point
to check your setup.

## What you can do

**Browse your library.** Press `P` to open the side panel with your playlists, albums, liked songs
and followed artists. Lists come from a disk cache, so they appear instantly and refresh in the
background.

![Library in the side panel](docs/assets/screens/library.png)

**Watch the cassette.** The player is drawn as a cassette tape with the track, artist and
progress on it. Press `z` for zen mode, which shows only the player.

![The cassette player](docs/assets/screens/player.png)

**Queue up what's next.** Press `a` on any track to add it to the queue, and `Q` to see what's
coming. In the queue you can jump to a track or remove one.

![Queue overlay](docs/assets/screens/queue.png)

**Find things fast.** Press `/` to search all of Spotify, or `f` to filter the list you're looking
at as you type.

![Search results](docs/assets/screens/search.png)

![Filtering a playlist](docs/assets/screens/filter.png)

**Pick up where you left off.** The next time you start crazyspotify, your last track is loaded,
paused at the same spot. The Recent tab in the side panel lists what you played lately; `R`
switches it between tracks and playlists/albums.

![Recent tracks](docs/assets/screens/recent.png)

**Sing along.** Press `y` for synced lyrics under the player. Lyrics come from lrclib.net, so this
sends the track title, artist, album and duration there. It's off until you turn it on.

![Synced lyrics](docs/assets/screens/lyrics.png)

**See the music.** Press `v` for an audio visualizer. It needs `cava`
(`sudo apt install cava`).

![Visualizer](docs/assets/screens/visualizer.png)

**Edit your playlists.** Wherever a playlist's songs are listed, `c` creates a playlist, `e`
renames it, `x` removes a song, `J`/`K` move a song down or up, and `D` deletes the playlist.
`L` likes a song and `+` adds it to a playlist.

**Work in full screen.** Press `P` twice for a two-column view. Press `t` on a playlist to pin it
on the right, then `+` adds whatever you select on the left straight into it.

![Full-screen view with a pinned playlist](docs/assets/screens/fullscreen.png)

**Make it yours.** Press `,` for the settings menu. Changes apply at once and are saved to your
config file. You can switch the theme (default, gruvbox, mono), pick a minimal cassette, change the
side panel width, and turn lyrics, the visualizer, resume and history on or off.

![Settings menu](docs/assets/screens/settings.png)

![Gruvbox theme](docs/assets/screens/theme-gruvbox.png)

**Switch speakers.** Press `o` to pick the audio output device.

**Hook into track changes.** crazyspotify can run a command each time the track changes (for
example `notify-send`), and it keeps the current track in
`$XDG_RUNTIME_DIR/crazyspotify/now-playing.json` for status bars. See
[configuration](docs/configuration.md#track-change-hook).

## Keys

Press `?` in the app for the full list.

| Key | Action |
| --- | --- |
| `space` / `p` | play / pause |
| `n` / `N` | next / previous track |
| `left` / `right` | seek |
| `j` / `k` | volume down / up |
| `s` / `r` | shuffle / cycle repeat (off, context, track) |
| `P` | cycle the panel: closed, side, full screen |
| `enter` / `backspace` | open / go back |
| `tab` | next library tab (playlists, songs, albums, artists, recent); in full screen with a pinned playlist, switch column (`shift+tab` then cycles tabs) |
| `/` / `f` | search / filter the list |
| `a` / `Q` | add to queue / show queue |
| `L` / `+` | like / add to playlist |
| `c` `e` `x` `J` `K` `D` | create, rename, remove song, move down, move up, delete playlist |
| `t` | pin a playlist in full screen |
| `R` | in the Recent tab: switch tracks / playlists |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `o` | output device |
| `,` | settings |
| `ctrl+c` | quit |

## Requirements

- Ubuntu 24.04 or 26.04 on amd64 for the packages. Other Linux systems can build from source.
- Spotify Premium.
- A system keyring (GNOME Keyring or KWallet), which desktop Ubuntu has. On a server or over
  SSH, use the file or command token store described in
  [configuration](docs/configuration.md#headless-and-non-keyring-setups).
- Optional: `cava` for the visualizer, and `wl-clipboard`, `xclip` or `xsel` to copy the login
  link.

## Troubleshooting

Run `crazyspotify doctor`. It checks that a client ID is set, the saved login is readable, the
daemon binary runs, port 4040 is free, audio is reachable, `cava` is installed and the keyring is
available. Each failed check prints a fix.

If the player daemon crashes, crazyspotify shows a crash screen with the daemon's last output.
On that screen, `r` restarts the daemon and `q` quits.

If lists look stale or wrong, `crazyspotify cache clear` empties the library cache.

Logs are in `~/.config/crazyspotify/crazyspotify.log` and `daemon.log` next to it.

To log in over SSH, open the login link in your local browser. When the browser fails to load
`http://127.0.0.1:8287/callback`, copy the full URL from the address bar, press `p` on
crazyspotify's login screen, paste it and press Enter.

Some known limits: `J`/`K` can't move a song past the edge of the loaded page, and the queue view
lists at most 1024 queued tracks.

## Build from source

You need Go 1.25 or newer (Ubuntu's `golang` package is older; get it from
[go.dev/dl](https://go.dev/dl/)) and the audio development libraries. `make daemon` clones the
patched daemon into `../go-librespot`, next to this repo, and builds it.

```sh
sudo apt install libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev
git clone https://github.com/sushantpadha/crazyspotify.git && cd crazyspotify
make daemon build
./target/crazyspotify
```

`make demo` runs the app against a fake Spotify with an invented library, with no account needed.
All options are listed in [docs/configuration.md](docs/configuration.md).

## Credits

crazyspotify started as a fork of [lazyspotify](https://github.com/dubeyKartikay/lazyspotify) by
Kartikay Dubey, which provides the core player, library browser and login flow. Playback runs on
[go-librespot](https://github.com/devgianlu/go-librespot) through a patched fork
([sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot)) that adds the queue
and playlist-editing endpoints.

Most of the code added in this fork was written with AI. Claude Opus 5.5 planned the work and
reviewed it, and Claude Sonnet 5.5 subagents wrote most of the code, all in Mogo.

crazyspotify is MIT licensed, like lazyspotify. See [LICENSE](LICENSE).
