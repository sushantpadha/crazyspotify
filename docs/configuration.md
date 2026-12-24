# Configuration

crazyspotify reads `~/.config/crazyspotify/config.yml`. The first run creates it with a placeholder client ID:

```yaml
auth:
  client_id: your_spotify_app_client_id
```

Most day-to-day options are also in the settings menu (press `,` in the app). The menu applies
changes right away and writes them back to `config.yml`, keeping your comments.

Any key can be set from the environment by upper-casing it and replacing `.` and `-` with `_`,
for example `AUTH_CLIENT_ID`, `LOG_LEVEL` or `LIBRESPOT_DAEMON_LOG_LEVEL`.

If you build crazyspotify yourself without a packaged daemon path, point `librespot.daemon.cmd` at the
daemon binary:

```yaml
librespot:
  daemon:
    cmd:
      - /absolute/path/to/crazyspotify-librespot
```

The generated daemon config lives in `~/.config/crazyspotify/librespot/`. You don't need to edit it.

## App behaviour

| Key | Default | Notes |
| --- | --- | --- |
| `theme.name` | `default` | `default`, `gruvbox`, `mono`, `catppuccin`, `catppuccin-latte`, `nord`, `dracula`, `tokyo-night`, `rose-pine`, `rose-pine-dawn`, `solarized-dark`, `solarized-light`, `overworld`, `nether`, `the-end`, `deep-dark` or `cherry-grove`. `default`, `gruvbox` and `mono` keep the terminal's background; the others set the background and text colour while the app runs. The last five are inspired by Minecraft, but are not official Minecraft products and are not approved by or associated with Mojang or Microsoft. `catppuccin-latte`, `rose-pine-dawn`, `solarized-light` and `cherry-grove` are light. `mono` shows errors in reverse video. |
| `theme.colors.<key>` | none | Override one theme colour with a quoted hex value such as `"#8ec07c"`. Keys: `muted`, `text`, `bright`, `accent`, `accent_dim`, `title`, `tape`, `ok`, `error`, `link`, `reel`, `label_bg`, `visualizer`. |
| `ui.cassette` | `classic` | `classic`, `minimal` (one reel strip, title and progress) or `art` (the album cover, in blocks, or ASCII on terminals with 16 colours or fewer). With `art` the app fetches covers from Spotify's image servers; the other styles fetch none. |
| `ui.art_mode` | `auto` | With `ui.cassette: art`, `auto` shows the real picture in kitty 0.28 or newer and in Ghostty, with 256 colours or more and outside tmux and screen. `blocks` draws the picture as text everywhere. A picture file named by `ui.art_file` is shown the same way as a cover. |
| `ui.art_file` | none | Shown by the `art` style in place of the cover: `vinyl`, `cd` (both drawn in theme colours) or the path of a `.png`, `.jpg`, `.txt` or `.ans` file. See [Your own art](#your-own-art). |
| `ui.panel_width` | `medium` | Side panel width: `narrow`, `medium` or `wide`. |
| `lyrics.provider` | `lrclib` | The only provider today. |
| `lyrics.enabled` | `false` | Shows lyrics under the player. Sends track, artist, album and duration to lrclib.net. |
| `lyrics.layout` | `truncate` | How long lines are shown. `truncate` cuts them with an ellipsis. `wrap` folds them onto more rows and puts a blank row between lines. `wide` uses the full terminal width instead of the player width and still truncates. |
| `lyrics.max_lines` | `0` | Most lyric lines shown at once, centred on the current line. `0` shows as many as fit. Range 0-50. With `wrap` it counts lines, not rows. |
| `visualizer.enabled` | `true` | Needs `cava` on `PATH`. |
| `visualizer.fps` | `20` | Visualizer frame rate, clamped to 1-30. |
| `visualizer.color` | `solid` | Bar colours: `solid` (the `visualizer` theme colour), `accent`, `height` (low, mid and high from `ok`, `title` and `error`), `gradient` (`accent` to `title` across the bars) or `rainbow`. The `mono` theme always uses `solid`. Colours are downsampled on 256- and 16-colour terminals. |
| `session.resume` | `true` | Reopens the last track, paused at the same position, on the next start. |
| `history.enabled` | `true` | Keeps the lists shown by `R` (recent tracks, playlists/albums and Played). |
| `history.max_entries` | `500` | History size. |
| `cache.enabled` | `true` | Caches library pages on disk so lists appear instantly. |
| `cache.ttl` | `6h` | How long a cached page counts as fresh. Older pages still show at once and refresh in the background. |
| `log_level` | `ERROR` | App log level. Logs go to `~/.config/crazyspotify/crazyspotify.log`. |

`crazyspotify cache clear` (or "Clear cache" in the settings menu) deletes the cache.

### Your own art

```yaml
ui:
  cassette: art
  art_file: ~/pictures/cat.ans
```

The value is `vinyl`, `cd` or a path. A leading `~` is your home directory; give other paths in
full. The file is read at startup and when the `art` style is switched on, so switch the style off
and on to pick up an edit. While `ui.art_file` is set, no covers are fetched.

| Type | Limits | How it is shown |
| --- | --- | --- |
| `.png`, `.jpg` | 2 MB, 2000 pixels a side | Drawn like a cover, keeping its shape. |
| `.txt`, `.ans` | 256 KB, UTF-8 | Cut to 24 columns by 12 rows from the top left; smaller drawings are centred. |

From a text file only printable characters, line breaks, tabs and colour codes (SGR) are used.
Everything else is dropped. A drawing that positions text with cursor moves loses its layout, so save
it with spaces instead. CP437 `.ans` files must be converted to UTF-8
first. Combining marks and joined emoji are not kept. A file's own colours are used as they are and
do not follow the theme.

A file that is missing, too large, not a regular file or of another type shows a notice once and the
record instead. The reason is written to the log.

## Login and token store

| Key | Required | Default | Notes |
| --- | --- | --- | --- |
| `auth.client_id` | Yes | none | Your Spotify app client ID. |
| `auth.host` | No | `127.0.0.1` | Host used for the local OAuth callback server. |
| `auth.port` | No | `8287` | Port used for the local OAuth callback server. |
| `auth.redirect-endpoint` | No | `/callback` | Callback path for Spotify OAuth. |
| `auth.timeout` | No | `30` | Auth server shutdown timeout in seconds. |
| `auth.keyring.service` | No | `spotify` | Keyring service name for stored tokens. |
| `auth.token-store.key` | No | `token-v2` | Key under which the token is stored, for every backend. |
| `auth.keyring.key` | No | none | Deprecated fallback, used when `auth.token-store.key` is empty. |
| `auth.token-store.backend` | No | `keyring` | Where the login token is stored: `keyring`, `file`, or `command`. See [Headless and non-keyring setups](#headless-and-non-keyring-setups). |
| `auth.token-store.file.path` | No | `token.json` in the config directory | Token file used by the `file` backend. `~` is expanded, relative paths resolve against the config directory, and the path must name a file. |
| `auth.token-store.command.get` | For `command` | none | Argv that prints the stored token on stdout. It must exit non-zero **only** when no token exists yet. |
| `auth.token-store.command.set` | For `command` | none | Argv that reads a token from stdin and stores it. |
| `auth.token-store.command.not-found-exit-codes` | No | any non-zero exit | Exit codes from `get` that mean "no token stored yet". Set this to protect real failures from being treated as a missing token. |
| `auth.token-store.command.timeout` | No | `10` | Timeout in seconds for each token store command. |

## Player daemon

| Key | Required | Default | Notes |
| --- | --- | --- | --- |
| `librespot.host` | No | `127.0.0.1` | Host for the local playback API server. |
| `librespot.port` | No | `4040` | Port for the local playback API server. |
| `librespot.timeout` | No | `180` | Timeout in seconds for daemon requests such as library and queue calls. Transport calls (play/pause, seek, next, previous, volume, shuffle) always give up after 5 seconds and are not retried. |
| `librespot.retry-delay` | No | `100` | Retry delay in milliseconds. |
| `librespot.max-retries` | No | `3` | Retry count for daemon calls. |
| `librespot.seek-step-ms` | No | `5000` | Seek step size in milliseconds. |
| `librespot.volume-step` | No | `20` | Volume step percentage (0-100) used for volume controls. |
| `librespot.daemon.cmd` | Sometimes | none | Required for source/manual installs unless a packaged daemon path was compiled into the binary. |
| `librespot.daemon.log_level` | No | `ERROR` | Log level written into the generated librespot daemon config. |
| `librespot.daemon.zeroconf_enabled` | No | `false` | Enables zeroconf in the daemon config. |
| `librespot.daemon.audio_backend` | No | auto | `alsa` or `pulseaudio`. Empty picks `pulseaudio` when `pactl info` works, else `alsa`. |

Scalar argv values (`auth.token-store.command.get`, `auth.token-store.command.set`, `librespot.daemon.cmd`) are shell-split whether they come from an environment override or a YAML string, so spaces separate arguments and quotes keep them together:

```bash
export AUTH_TOKEN_STORE_COMMAND_GET='pass show crazyspotify/token'
export AUTH_TOKEN_STORE_COMMAND_SET='pass insert -m -f "crazyspotify/token"'
```

Quoting follows POSIX shell rules.

## Headless and non-keyring setups

The default `keyring` backend needs a system keyring, which on Linux means Secret Service and D-Bus. Headless setups such as WSL instances, containers, and servers often cannot provide one. Set `auth.token-store.backend` to keep the login token somewhere else:

- `keyring` (default): the system keyring.
- `file`: a plaintext JSON file with `0600` permissions. Anyone who can read the file can read your Spotify token. A file that cannot be parsed is moved aside to `<path>.corrupt-<timestamp>` so the next login can rebuild it.
- `command`: an external secret manager such as `pass` or `oo7`. `command.get` prints the token on stdout; `command.set` reads the token from stdin and stores it.

Whatever the backend, a stored value that is not a usable token (`null`, `{}`, no access and no refresh token, or invalid JSON) is treated as missing, so the next login replaces it.

`command.get` must exit non-zero **only** when no token exists yet. By default any non-zero exit means "log in again"; a locked `gpg-agent` or a broken `pass` install would then trigger a login that overwrites a still-valid entry. Set `not-found-exit-codes` to the codes that really mean "missing" so other failures stop the app with the command's stderr instead. Signal-killed commands, output larger than the internal limit, and unlisted exit codes always surface as errors.

Plaintext file:

```yaml
auth:
  client_id: your_spotify_app_client_id
  token-store:
    backend: file
    file:
      path: ~/.config/crazyspotify/token.json
```

Password Store (`pass`):

```yaml
auth:
  client_id: your_spotify_app_client_id
  token-store:
    backend: command
    command:
      get: [pass, show, crazyspotify/token]
      set: [pass, insert, -m, -f, crazyspotify/token]
      # `pass show` exits 1 when the entry is absent and 2 for GPG failures.
      not-found-exit-codes: [1]
```

The `get` command is expected to fail when no token exists yet, so the first run still shows the login screen. The configured token key (`auth.token-store.key`) is exported to both commands as `CRAZYSPOTIFY_TOKEN_KEY`. Changing backends does not migrate existing tokens, so you log in once more after switching.

## Track-change hook

`hooks.on_track_change` runs a command each time the playing track changes. It is an argv list, run without a shell. `{title}`, `{artist}`, `{album}` and `{uri}` are replaced in each argument, and the same values are set as `LS_TITLE`, `LS_ARTIST`, `LS_ALBUM` and `LS_URI`. The command is killed after 2 seconds and when crazyspotify exits.

Values are inserted as is, so a track called `--help` would be read as an option. Put `--` before the placeholders if the command supports it:

```yaml
hooks:
  on_track_change: ["notify-send", "--", "{title}", "{artist}"]
```

crazyspotify also writes `$XDG_RUNTIME_DIR/crazyspotify/now-playing.json` (title, artist, album, uri, duration_ms, playing) when the track or play state changes.

