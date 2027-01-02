# crazyspotify

TUI Spotify client for Linux because I hate Electron apps. Forked from
[lazyspotify](https://github.com/dubeyKartikay/lazyspotify).

[See the tour and first-run setup](https://sushantpadha.github.io/crazyspotify/#install).

![crazyspotify playing a playlist](docs/assets/hero.gif)

crazyspotify plays Spotify from the terminal. It's a small side project. The Spotify desktop app
is built on Electron and used too much RAM on my laptop, so I started from
[lazyspotify](https://github.com/dubeyKartikay/lazyspotify) by Kartikay Dubey and added the
features my friends and I wanted: a play queue, synced lyrics, a visualizer, playlist editing
and themes.

Claude wrote almost all of the new code. I plan to merge these changes back into lazyspotify
later.

## Setup and features, but I value your time

- You need **Spotify Premium**
- On Ubuntu 24.04 or 26.04 (amd64), install with:

```sh
curl -fsSL https://raw.githubusercontent.com/sushantpadha/crazyspotify/main/install.sh | sh
```

- Register a free app on the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard). Run `crazyspotify` once to create the config, add your Client ID, then run it again. The app can stay in development mode. [First run](#first-run) has detailed steps.
- On first launch, approve two Spotify logins in the browser.
- Use `crazyspotify doctor` to check your setup if anything fails.

crazyspotify does not need the Spotify app. It runs a background player, the daemon, that streams
the audio and shows up as a device in Spotify Connect. The terminal UI controls the daemon. We
ship our own fork of it, [sushantpadha/go-librespot](https://github.com/sushantpadha/go-librespot). The package installs it.

What it does:

- Browse your playlists, albums, liked songs and followed artists, and search all of Spotify.
- Start from the shell with a song, album, artist or playlist.
- Filter any list as you type.
- Queue songs, like them, and add them to playlists.
- Create, rename, reorder and delete playlists, and remove songs from them.
- Cycle repeat, shuffle, and switch the audio output device.
- Resume your last track where you stopped, and browse recently played songs and playlists.
- Add a run of recently played songs to a playlist, or add autoplayed songs as you hear them.
- Show synced lyrics and an audio visualizer.
- Open a full-screen two-column view with a pinned playlist.
- Pick one of 18 themes, a cassette style and a panel width in a settings menu, with changes saved to
  your config.
- Show the album cover, or a picture of your own, in place of the cassette.
- Run a command on every track change and write the current track to a file for status bars.

The keys to learn first are below. Use `enter` to open or play and `backspace` to go back.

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
song or remove one.

![Queue overlay](docs/assets/screens/queue.png)

**Find things fast.** `/` searches all of Spotify. `f` filters the current list as you type.

![Search results](docs/assets/screens/search.png)

![Filtering a playlist](docs/assets/screens/filter.png)

**Start with something.** `crazyspotify play` opens the app and plays what you name. If crazyspotify is
already running, the music plays there and no second window opens.

```sh
crazyspotify play karma police              # a song; the word "song" is optional
crazyspotify play artist radiohead
crazyspotify play playlist late night       # your own playlists first
crazyspotify play album ok computer
crazyspotify play "https://open.spotify.com/playlist/..."
```

Spotify's best match plays if it contains every word you typed. Otherwise, or when several of your
playlists match, a list opens and `enter` plays the selected row. If nothing matches, the app says so
and your last session resumes as usual. Quote links, because a shell reads `?` and `&`. A song whose
title starts with "artist", "album", "playlist" or "song" needs `play song` in front.

**Pick up where you left off.** The Recent tab lists what you played lately. `R` switches it
between songs, playlists or albums, and Played. Played lists every play, newest first, repeats
included, with `~` on autoplayed songs.

![Recent tracks](docs/assets/screens/recent.png)

**Keep a good run.** In Played, press `m` on the first song, move to the last one and press `m`
again. `x` drops a song from the run or puts it back, and `esc` clears the run. `+` adds it to the
pinned playlist in full screen, and otherwise asks which playlist. The oldest play goes first. A
song played twice is added once, and songs already in the playlist are skipped. The first row of
the `+` picker, "+ New playlist", creates one.

![A run of songs selected in Played](docs/assets/screens/played.png)

**Auto-add.** `A` adds autoplayed songs to the pinned playlist once you've heard half of each. With
no pinned playlist, `A` asks for one and pins it. Songs that finished before you turned it on are
not added. A `● auto-add` mark names the playlist while it's on. Changing or removing the pin
turns it off, and so does a restart.

**Sing along.** `y` shows synced lyrics under the player. They come from lrclib.net, so turning
them on sends the track title, artist, album and duration there. They're off until you turn them
on.

![Synced lyrics](docs/assets/screens/lyrics.png)

**See the music.** `v` turns on a visualizer. It needs `cava`. Install it with
`sudo apt install cava`.

![Visualizer](docs/assets/screens/visualizer.png)

**Go full screen.** Press `P` twice for two columns. `t` pins a playlist on the right, and then
`+` drops whatever you pick on the left straight into it.

![Full-screen view with a pinned playlist](docs/assets/screens/fullscreen.png)

**Make it yours.** `,` opens settings. Changes apply at once and get saved to your config. Pick a
theme (default, gruvbox, mono, catppuccin, catppuccin-latte, nord, dracula, tokyo-night,
rose-pine, rose-pine-dawn, solarized-dark, solarized-light, overworld, nether, the-end, deep-dark,
cherry-grove or green-screen), a cassette style (classic, minimal
or art) or a panel width, set how lyrics are laid out (truncate, wrap or wide), and turn
lyrics, the visualizer and its colours, resume and history on or off.

The `art` style shows the album cover in place of the cassette. kitty (0.28 or newer) and Ghostty show
the real picture. Other terminals, and tmux and screen, draw it in coloured block characters, or in
ASCII with 16 colours or fewer. `ui.art_mode: blocks` turns the real picture off. crazyspotify fetches
covers from Spotify's image servers only while this style is on. A plain record is shown while a cover
loads or when there is none.

`ui.art_file` shows a picture or text drawing of your own instead of the cover, or a built-in record
(`vinyl`) or disc (`cd`). See [docs/configuration.md](docs/configuration.md#your-own-art).

![Album cover in coloured blocks](docs/assets/screens/art.png)

**Skins.** A skin is a whole look in one file: theme, cassette, art, visualizer colours and lyrics
layout. The first row of the settings menu steps through four built-in skins (default, grassland,
pastel and phosphor) and your own. "Save as skin" stores the current look in
`~/.config/crazyspotify/skins/`. `crazyspotify skin list`, `import`, `export` and `remove` manage the
files. See [docs/configuration.md](docs/configuration.md#skins).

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
   too.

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
| `]` / `[` | next / previous page of a list (`right` / `left` and `l` / `h` too) |
| `i` | more about the selected item; `ctrl+u` / `ctrl+d` scroll it |
| `esc` | cancel or close |
| `tab` | next library tab; in full screen with a pinned playlist, switch column (`shift+tab` then cycles tabs) |
| `/` / `f` | search / filter the list |
| `a` / `Q` | add to queue / show queue |
| `L` / `+` | like / add to playlist |
| `c` `e` `x` `J` `K` `D` | create, rename, remove song, move down, move up, delete playlist |
| `t` | pin a playlist in full screen |
| `A` | auto-add autoplayed songs to the pinned playlist, on or off |
| `R` | in the Recent tab, switch songs / playlists / every play |
| `m` | in Played, start or end a run of songs; then `x` drops or restores a row and `esc` clears the run |
| `y` / `v` / `z` | lyrics / visualizer / zen mode |
| `o` | output device |
| `,` | settings |
| `ctrl+l` | redraw the screen |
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
binary is found, port 4040 is free, audio works, `cava` is installed and the keyring is available. Each
failed check prints a fix.

If the daemon stops, crazyspotify restarts it, up to three times. After that it shows a crash screen
with the daemon's last output. Press `r` to restart it or `q` to quit.

If lists look stale or wrong, `crazyspotify cache clear` empties the library cache.

Logs live in `~/.config/crazyspotify/crazyspotify.log`, with `daemon.log` next to it.

To log in over SSH, open the login link in your local browser. When the browser fails to load
`http://127.0.0.1:8287/callback`, copy the full URL from the address bar, press `p` on
crazyspotify's login screen, paste it and press Enter.

Known limits: in the pinned column `J`/`K` can't move a song past the last loaded row, and the queue
view shows at most 1024 tracks.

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

`make demo` runs the app against a fake Spotify with a made-up library, so you can try it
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
