# Graphics plan: album art, static art, themes

Planning only. No product code changed. Experiments are in
`/tmp/claude-0/s/810885640055/scratchpad/graphics/` (called `$G` below). That directory is
temporary; `samples.png` and `kitty-montage.png` are kept beside this file.

## Recommendation

1. Add album art as a third cassette style (`ui.cassette: art`), drawn with half-block
   characters. This works in every terminal the target users are likely to have, including the
   default one on both Ubuntu releases, and it behaves like any other text in the renderer.
2. Add real images for kitty and Ghostty only, using the kitty graphics protocol with Unicode
   placeholders. It passed every renderer case tried in kitty 0.32.2.
3. Do not add sixel or iTerm2.
4. Add nine theme names from six published palettes, and let the light ones paint the terminal
   background. Do #15 (mono errors) first.
5. No daemon change. One app line changes the cover size from 64 px to 300 px.

## What exists today

| Item | Where |
|---|---|
| 13 colour slots, themes `default`, `gruvbox`, `mono` | `ui/v1/theme/theme.go:17-33`, `:65-137` |
| Theme names and override validation | `core/utils/theme_config.go:12-29`, `:48` |
| `theme.colors.<slot>` overrides (a user can already retheme without a file format) | `theme.go:150-159` |
| Cassette, reels, label | `ui/v1/player/cassette.go`, `spoke.go` |
| Minimal cassette | `ui/v1/player/minimal.go` |
| Player composition (the point where art would replace the cassette) | `ui/v1/player/view.go:22-28` |
| App composition, overlays, help | `ui/v1/app/view.go:30-67`, `overlay.go:35-43` |
| 180 ms fast tick | `ui/v1/app/update.go:121-124` |
| Feature hooks (`msg`, `event`) | `ui/v1/app/features.go:19-45` |
| Cover URL on metadata events, not used anywhere | `librespot/models/responses.go:61` |
| Daemon asked for `small` covers | `librespot/librespot_config.go:69` |
| Cover URLs on list rows, not used for display | `ui/v1/app/requests.go:228-331` |
| Settings rows | `core/settings/settings.go:34-47` |

## Findings

Labels: **proven** (run here), **read** (source or documentation, not run), **assumed**.

### The renderer

- Proven (`$G/render/main.go`, output in `$G/out/render.txt`): Bubble Tea v2.0.2 parses the view
  string into cells. Kitty APC, sixel DCS and iTerm2 OSC 1337 placed in the view before text are
  silently dropped, with or without the compositor. A sequence at the very end of the view
  survives by accident. Images cannot be sent through `View()`.
- Proven: kitty placeholder cells (U+10EEEE plus row and column diacritics, image id in the
  foreground colour) survive the lipgloss compositor. Width is 1 per cell. A redraw of the same
  view writes nothing. Overlays, moves and removal rewrite only the affected cells.
- Proven: `tea.Raw` sends bytes unchanged. They are buffered and written at the next frame tick,
  before that tick's frame.
- Read (`tea.go`, `raw.go`): a command runs asynchronously, so `tea.Raw` can land before or after
  the frame from the same `Update`. Code must not depend on the order. Placeholders do not (proven:
  image transmitted one second after the cells were drawn).
- Proven: colour downsampling rewrites foreground colours, which carry the image id. A 24-bit id
  becomes another number under the 256-colour profile. Ids 1-255 sent as `38;5;N` pass unchanged
  under truecolor and 256 colours, and break under the 16-colour profile.
- Proven: `tea.Sequence(tea.Raw(delete), tea.Quit)` delivered the delete in 5 of 5 runs, sometimes
  before leaving the alternate screen and sometimes after.
- Read (`ultraviolet/terminal_renderer.go`): the renderer uses erase, repeat and scroll
  sequences and knows nothing about pixels drawn behind its back.

### Terminals

Screenshots are from real terminals under Xvfb on Ubuntu 24.04.

| Terminal | Real images | Evidence |
|---|---|---|
| GNOME Terminal (default on 24.04), VTE 0.76 | none | Proven: no `+SIXEL` feature, `enable_sixel` stays false, sixel draws nothing, kitty placeholders show as rows of boxes (`out/x-montage.png`) |
| Ptyxis (default on 26.04), VTE 0.84.0-2 | none | Read: the 26.04 `libvte` binary has no `+SIXEL` in its feature string. Not run. Kitty protocol absence assumed |
| kitty 0.32.2 | kitty protocol with placeholders | Proven: draw, overlay, move, remove, replace under the same id (`kitty-montage.png`, `out/swap.png`) |
| kitty 0.45 (26.04 archive) | same | Assumed |
| Ghostty 1.3 (26.04 archive) | placeholders | Read (project docs via search). Not run |
| foot 1.25 (26.04) | sixel, no kitty | Read |
| Konsole 25.12 | sixel; kitty protocol without placeholders | Read, not confirmed |
| WezTerm (not in the Ubuntu archive) | kitty protocol; placeholder support unclear | Read, not confirmed |
| Alacritty | none | Read |
| xterm 390 `-ti vt340` | sixel | Proven |
| tmux 3.4, `allow-passthrough on`, inside kitty | works with wrapped transmit | Proven (`out/t-montage.png`) |
| tmux 3.4, passthrough off (the default) | blank space | Proven |

Sixel (proven in xterm): the image draws, but an overlay is only partly on top, and moving or
removing the art leaves fragments of the old image on screen until something overwrites every
cell (`out/x-montage.png`, `sixel-xterm-p3`). Fixing this needs full-screen clears timed against
a renderer that does not expose the timing.

### Capability detection

Proven with `$G/probe` (replies arrive as Bubble Tea messages):

| | kitty | VTE 0.76 | xterm | tmux in kitty |
|---|---|---|---|---|
| `tea.RequestTerminalVersion` | `kitty(0.32.2)` | `VTE(7600)` | `XTerm(390)` | `tmux 3.4` |
| kitty graphics query | `uv.KittyGraphicsEvent` OK | silent | silent | OK, arrives after DA1 |
| DA1 lists sixel (4) | no | no | yes | yes, from tmux itself |
| Colour profile | TrueColor | TrueColor | ANSI (16) | TrueColor |

- XTVERSION is enough to choose kitty mode, and no graphics query is needed.
- Environment variables are unreliable over SSH and inside tmux. Use them only as an off switch.
- Under tmux, XTVERSION names tmux, and replies from the outer terminal arrive late, so DA1
  cannot be used to end the wait.
- Read: a terminal can answer the graphics query and still lack placeholders, so allow by name.

### Text fallbacks

Sample: `samples.png` (also `halfblock.ans`, `quadrant.ans`, `ramp.ans`,
`chafa-symbols.ans`, `chafa-braille.ans`) from a synthetic cover.

- Half-block: two square-ish pixels per cell, exact colours, about 20 lines of Go. Chosen.
- Quadrant: barely sharper in the sample, two colours per four pixels.
- chafa symbols: slightly sharper edges. The Go route needs cgo or a runtime `chafa` binary.
- Braille: colour is coarse and the dots read as noise at this size.
- ASCII ramp: the only option with no colour. Use it under the Ascii and 16-colour profiles.

At 24x12 cells the picture is 24x24 pixels. Covers are recognisable by colour and shape; small
lettering is not readable.

### Cost

- Proven: passing half-block art through two nested compositors takes 0.5 ms at 24x12 and 4 ms
  at 76x38 per frame. Generating it takes 2 ms at 40x20, so cache the string per track and size.
- Proven: `image/jpeg` plus `image/png` add about 135 KB to a stripped binary.
- Proven: `kitty.EncodeGraphics` in `x/ansi` 0.11.6 encodes nothing unless
  `Transmission: kitty.Direct` is set. A test must check the payload is not empty. A 300 px
  synthetic PNG was 6 KB on the wire; photographic covers will be larger.

### Cover size

- Read: the daemon enum is `DEFAULT`, `SMALL`, `LARGE`, `XLARGE`, and `server.image_size`
  selects the URL in metadata events (`daemon/api_server.go:218-258`, `:300-317`).
- Assumed: these are 300, 64, 640 px. Could not fetch from `i.scdn.co` here (blocked).
- 64 px is enough for half-block in the cassette slot but not for kitty. Change to `default`.
- Read: MPRIS art already uses the default size (`daemon/player_state.go:427`), so the change
  does not affect the desktop media widget.

## Design

### Pipeline

- New package `core/art`: `Fetch(ctx, url) (image.Image, error)`, `Blocks(img, cols, rows)`,
  `Ramp(...)`, and a box-filter resize. Standard library only.
- HTTPS only, hosts `*.scdn.co`, 5 s timeout, 2 MB body cap, `image.DecodeConfig` rejects
  anything over 2000 px before decoding.
- Memory cache of the last 32 covers. No disk cache: covers refetch in one request, and
  `core/state` is JSON only.
- New feature `ui/v1/app/art.go`. The `event` hook reads `ev.Metadata.AlbumCoverURL`, cancels
  the previous fetch and returns a command. The `msg` hook applies a result only if its URL is
  still the wanted one. `update.go` does not change.
- The player package gets `SetArt(img)` and draws it in `player.View`, like `SetTitle`.
- No art (loading, fetch failed, no URL): show the built-in vinyl piece. Failures are logged at
  debug level, with no notice and no retry until the next track.
- Privacy: the request goes to Spotify's CDN, which already knows what is playing. It sends no
  account data. Art is fetched only when the art style is on.
- Tests: `newArtFetcher` is replaceable, like `newLyricsProvider`, and `newHarness` installs a
  fake that returns a generated image. The fake daemon's metadata gains `album_cover_url`. Text
  goldens strip colour and half-block is all colour, so use `*.ansi.golden`.

### Kitty mode

- On start, outside tmux, send `tea.RequestTerminalVersion`. Kitty mode if the name is `kitty`
  0.28 or later, or `ghostty`, and the profile has 256 colours or more. Until the reply, and
  forever without one, use blocks.
- Transmit once per track with `a=T,U=1,q=2`, a fixed id (1-255) and `tea.Raw`. Cells hold
  placeholders. Re-transmit when the art size changes.
- On quit, sequence the delete before `tea.Quit`.
- Under tmux, use blocks.
- `ui.art_mode: auto | blocks` in the config file, as the escape hatch.

### Layouts

The cassette slot is 44 columns by 14 rows. All layouts fit the current 80x24.

A. Art replaces the cassette (chosen). Same width, buttons and side panel, so no layout code
changes. Square art is 24x12 at 80x24.

```
╭──────────────────────────────────────────╮
│   Test Song • Test Artist • Test Album   │
╰──────────────────────────────────────────╯
          ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓
          ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓
          ▓▓▓▓▓▓▓▓ cover  ▓▓▓▓▓▓▓▓      (12 rows)
          ▓▓▓▓▓▓▓▓ 24x12  ▓▓▓▓▓▓▓▓
          ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓
              >< ⟳ 01:12/03:40
  ╭────╮ ╭────╮ ╭────╮  ╭────╮ ╭────╮ ╭────╮
  │ |< │ │ << │ │ |> │  │ || │ │ >> │ │ >| │
  ╰────╯ ╰────╯ ╰────╯  ╰────╯ ╰────╯ ╰────╯
```

B. Art beside text (option for later).

```
╭──────────────────────────────────────────╮
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓   Test Song      │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓   Test Artist    │
│ ▓▓▓▓▓▓▓▓▓▓ 22x11 ▓▓▓▓▓▓   Test Album     │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓                  │
│ ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓   01:12 / 03:40  │
╰──────────────────────────────────────────╯
```

C. Art as the cassette label (rejected): the space between the reels holds about 12x5 cells,
which is 12x10 pixels, and the picture is unrecognisable (`halfblock-12x6.ans`).

D. Now-playing view for large terminals (later), shown here at 120x32.

```
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓    Test Song
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓    Test Artist · Test Album
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓                ▓▓▓▓▓▓▓▓▓▓▓▓▓▓
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓   52x26 art    ▓▓▓▓▓▓▓▓▓▓▓▓▓▓      previous lyric line
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓                ▓▓▓▓▓▓▓▓▓▓▓▓▓▓      current lyric line
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓      next lyric line
   ▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓▓
   ▁▂▃▅▇▅▃▂▁▂▄▆█▆▄▂▁ (visualizer)                             01:12 ━━━━━━──────── 03:40
```

### Static art

- Built in: vinyl and CD first (square, so they fit the art slot), then boombox and radio.
  Drawn with theme colours. Vinyl doubles as the placeholder.
- `ui.art_file`: a path to `.png`, `.jpg`, `.txt` or `.ans`, shown in the slot instead of the
  cover. Images go through the same renderer as covers.
- `.txt` and `.ans` must be sanitised: keep printable text, newlines and SGR colour, drop every
  other escape (a trailing sequence in the view does reach the terminal, proven), cap the size
  at 256 KB, and crop to the slot.

### Themes

Add `catppuccin`, `catppuccin-latte`, `nord`, `dracula`, `tokyo-night`, `rose-pine`,
`rose-pine-dawn`, `solarized-dark`, `solarized-light`. That is nine names from six palettes.
Base colours were read from each project's repository (dracula's light values are not used).
The mapping to slots is ours. Several light and solarized values are darkened by hand for
contrast, so they differ from the published swatches.

| slot | catppuccin | catppuccin-latte | nord | dracula | tokyo-night |
|---|---|---|---|---|---|
| (background) | #1e1e2e | #eff1f5 | #2e3440 | #282a36 | #1a1b26 |
| muted | #7f849c | #6c6f85 | #7b88a1 | #7e8bbd | #737aa2 |
| text | #cdd6f4 | #4c4f69 | #d8dee9 | #f8f8f2 | #c0caf5 |
| bright | #ffffff | #232634 | #eceff4 | #ffffff | #ffffff |
| accent | #94e2d5 | #117a80 | #88c0d0 | #8be9fd | #7dcfff |
| accent_dim | #89b4fa | #1e66f5 | #81a1c1 | #bd93f9 | #7aa2f7 |
| title | #f9e2af | #8839ef | #ebcb8b | #f1fa8c | #e0af68 |
| tape | #fab387 | #9a5a00 | #d08770 | #ffb86c | #ff9e64 |
| ok | #a6e3a1 | #2f7a1f | #a3be8c | #50fa7b | #9ece6a |
| error | #f38ba8 | #d20f39 | #d57780 | #ff5555 | #f7768e |
| link | #89b4fa | #1e66f5 | #81a1c1 | #8be9fd | #7aa2f7 |
| reel | #cba6f7 | #8839ef | #b48ead | #ff79c6 | #bb9af7 |
| label_bg | #313244 | #e6e9ef | #3b4252 | #21222c | #16161e |
| visualizer | #a6e3a1 | #117a80 | #8fbcbb | #50fa7b | #9ece6a |

| slot | rose-pine | rose-pine-dawn | solarized-dark | solarized-light |
|---|---|---|---|---|
| (background) | #191724 | #faf4ed | #002b36 | #fdf6e3 |
| muted | #908caa | #797593 | #839496 | #657b83 |
| text | #e0def4 | #464261 | #93a1a1 | #586e75 |
| bright | #ffffff | #26233a | #fdf6e3 | #002b36 |
| accent | #9ccfd8 | #286983 | #2aa198 | #1f7a73 |
| accent_dim | #3e8fb0 | #286983 | #268bd2 | #1a6ea8 |
| title | #f6c177 | #8a5a10 | #b58900 | #8a6800 |
| tape | #ebbcba | #a05a55 | #cb4b16 | #b84312 |
| ok | #9ccfd8 | #286983 | #859900 | #637200 |
| error | #eb6f92 | #a4516a | #e8514e | #c62a27 |
| link | #c4a7e7 | #6e5a8c | #268bd2 | #1a6ea8 |
| reel | #c4a7e7 | #6e5a8c | #d33682 | #b12c6c |
| label_bg | #26233a | #f2e9e1 | #002b36 | #eee8d5 |
| visualizer | #3e8fb0 | #56949f | #859900 | #637200 |

Contrast (computed, `$G/themes.py`, `out/themes.txt`): body text is at least 5:1 against its
background in every theme, and every other foreground slot is at least 3:1. Not judged by eye in
a running app.

Light backgrounds: the app never sets a background, so a light theme on a dark terminal is
unreadable. New themes set `View.BackgroundColor` and `ForegroundColor` (Bubble Tea resets both
on exit; read, `cursed_renderer.go`). `default`, `gruvbox` and `mono` stay as they are, and
`default` stays byte-identical. Today `default` on a white terminal gives about 1.1-1.3:1 for
text and titles (approximate xterm colours).

Adding a theme cheaply: put palettes in one table in `ui/v1/theme` (name, background, 13 hex),
keep the name list in `core/utils/theme_config.go`, and add a test that the two match and that
every theme passes the contrast floor. The settings menu picks names up from `ThemeNames()`
already.

User theme files: not worth it. `theme.colors` already overrides any slot.

Colours from the cover (later): take two or three dominant colours, override `accent`,
`accent_dim`, `title`, `tape` and `reel`, and lift each to 3:1 against the theme background.
`theme.Current()` is cached by config generation (`theme.go:177-186`), so it needs a second
generation counter, and components that cache styles need `Restyle`.

## Tickets

In order. Each passes `make build` and `go test ./...`. Lane letter to be assigned.

| # | Ticket | Files | Tests | Done when | Blocked by |
|---|---|---|---|---|---|
| 1 | #15 mono errors bold and reverse | `theme.go`, `startup/startup.go:71`, `auth/view.go:37`, `app/view.go:14` | ansi golden | errors differ from titles in mono; `default` goldens unchanged | none |
| 2 | Theme table and the dark themes | new `theme/palettes.go`, `theme.go`, `theme_config.go`, README | name list parity, contrast floor, one ansi golden | themes selectable in `,`; `default` unchanged | 1 |
| 3 | Light themes and background | `palettes.go`, `theme.go`, `app/view.go` (set two view fields through one helper) | view fields per theme | latte readable on a dark terminal; background restored on quit | 2 |
| 4 | Cover fetch and render | new `core/art/`, `librespot_config.go:69` | decode caps, bad host, timeout with `httptest`, block and ramp goldens, config test | package renders a local image; no UI change | none |
| 5 | Art cassette style | new `app/art.go`, `features.go` (one line), new `player/art.go`, `player/view.go`, `ui_config.go`, fake daemon, README | 80x24 and 160x48 ansi goldens, stale result dropped, fetch failure, overlay over art, `newHarness` fake fetcher | `ui.cassette: art` shows the cover; side, full and zen behave | 4 |
| 6 | Built-in pieces and `ui.art_file` | `core/art/sanitize.go`, `static.go`, config | hostile `.ans` input, oversize, missing file | file or vinyl shows in the slot | 5 |
| 7 | Kitty images | new `core/art/kitty.go`, `app/art.go`, a quit hook (`features.go`, one line in `update.go`) | detection table by version message and profile, non-empty payload, request and delete sequences | real image in kitty; blocks elsewhere and in tmux | 5 |
| 8 | Now-playing view (layout D) | new package, `workspace` | goldens at 80x24 and 160x48 | reachable from the `P` cycle, falls back when small | 5 |
| 9 | Colours from the cover | `core/art/palette.go`, `theme.go` | contrast clamp, reset on stop | optional setting, off by default | 3, 5 |

Tickets 1-3 and 4-7 are two independent chains. They touch `app/view.go` only in ticket 3.

Before ticket 7 is done: check by hand in kitty (resize, quit, track change, `?`, `,`, `Q`) and
in Ghostty. `make qa` cannot see images.

## Daemon changes

None. `server.image_size` is already a daemon option.

## Rejected

- Sixel: not in either default terminal, and it leaves fragments under this renderer (proven).
- iTerm2 protocol: macOS terminal and WezTerm; macOS is not a target and it has the same
  lifecycle problem.
- Kitty classic placements (no placeholders): positions are invisible to the cell renderer.
- Kitty through tmux passthrough in the first version: works (proven) but needs a non-default
  tmux setting and separate detection. Add later if asked.
- chafa (binary or cgo), braille, quadrant: little gain over half-block for the cost.
- `golang.org/x/image` for resizing: a box filter is enough for downscaling.
- Disk cache for covers; art on list rows; art in the cassette label; user theme files.

## Risks

- Terminals that are not allowed by name but support placeholders get blocks. Safe direction.
- A terminal with no truecolor and no 256 colours gets the ASCII ramp, which looks poor.
- SSH: covers are fetched by the app host, and kitty data travels over the link once per track.
- Cells are not exactly 1:2 in every font, so art can look slightly stretched.
  `uv.CellSizeEvent` (reply to `CSI 16 t`, proven in kitty) can correct this later.
- A crash leaves the image in the terminal's memory until the window closes (assumed, harmless).
- OSC 11 background can persist if the process is killed with `SIGKILL` (assumed).
- Not verified: Ghostty, Ptyxis at runtime, Konsole, foot, WezTerm, real covers, SSH, appearance
  of the new themes in the running app.

## Questions for the user

1. Should album art replace the cassette when chosen, as a third cassette style?
   Recommended: yes, default stays `classic`.
2. Is blocky art in the standard Ubuntu terminal acceptable? A sharp image needs kitty or
   Ghostty. Recommended: yes, ship blocks first. See `samples.png`.
3. Should the new themes paint the whole terminal background? Recommended: yes; `default`,
   `gruvbox` and `mono` keep your terminal's background.
4. Which themes? Recommended: all nine names; drop solarized if a shorter list is preferred.
5. Which built-in art pieces and do you want your own file? Recommended: vinyl and CD plus
   `ui.art_file`; boombox and radio later.
6. Do you want the large now-playing view (layout D) or colours taken from the cover next?
   Recommended: decide after using the art style; the view first.
