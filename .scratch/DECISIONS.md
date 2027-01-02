# Product decisions

What crazyspotify does today and why, grouped by feature. The user made or accepted each of these.
Lines marked *(orchestrator)* were decided without the user and are open to veto. Edit this file
when a decision changes; old per-lane specs were removed after each release (see git history; the oldest use old names).

## Playback and queue

- `a` adds the selected track, album or playlist to the queue. `Q` opens the queue overlay: `enter`
  jumps to a track (one daemon call, no flicker), `x` removes a track you added.
- The queue overlay lists up to 1024 queued tracks. The Connect state sent to Spotify keeps its
  32-entry window. Context tracks are listed only while fewer than 32 tracks are queued.
- A queued track that is also in the playing playlist shows a `+` marker and a divider. Playing it
  from the queue first is correct, not a skip.
- The queue is not saved across restarts.
- When an autoplay station ends, after about 100 songs, a new one starts. It skips songs
  already played since autoplay began, unless nothing else is left.
- `r` cycles repeat off, context, track. `o` picks the output device, applies at once and is saved.
  Both work only with the media panel closed, like shuffle `s`.
- Audio backend: `pulseaudio` when `pactl info` works, else `alsa`. Config overrides it.
- `L` and `+` act on the selected row while the panel is open, otherwise on the playing track.
- The `+` picker lists only editable playlists, marks ones that already hold the track with ✓, and
  asks y/n before adding a duplicate of a single song. A run is handled differently, see below.
- Transport keys (space, `p`, `n`, `N`, `s`) also work with the side panel open. *(orchestrator)*

## History and resume

- A play counts after 30 s or half the track, whichever comes first. History keeps 500 plays.
- `R` opens the Recent panel and cycles the Tracks, Contexts and Played views. No in-app clear.
- Resume loads the last track paused at the saved position and never auto-plays. It restores
  shuffle, not volume, and fails quietly if the track is gone.
- After a daemon restart the last song is reloaded the same way: paused, where it stopped. With resume
  off nothing is reloaded, and `p` says "Play something first". The output and repeat mode come back too.
- Nothing is reloaded while playback is on another Spotify device, so it is never taken away.
  *(orchestrator)*

## Starting from the shell

- `crazyspotify play [song|album|artist|playlist] <name or link>` starts the app and plays it. The user
  asked for songs, playlists and artists. Albums were added because album links look the same.
  *(orchestrator)*
- Without a kind the words name a song. A link plays what it points to, whatever the kind says.
  *(orchestrator)*
- Spotify's first result plays when each word typed starts a word of its title, artist or album,
  ignoring case, punctuation and common Latin accents. Otherwise a picker opens. *(orchestrator)*
- A playlist is looked for in the user's library first, by full name, then by the words in it. Several
  matches open the picker. A playlist from outside the library is offered, never started. *(orchestrator)*
- It replaces the resume. If nothing is found, the song is refused or the picker is closed, the last
  session resumes. Music started another way meanwhile wins.
  *(orchestrator)*
- With no login, the login comes first and the music after it.
- With crazyspotify already running, the command plays there through the daemon's port and exits. The
  picker is then a numbered list in the shell. *(orchestrator)*

## Played view, runs and auto-add

The goal: add a good run of songs to a playlist in a few keys, or have autoplayed songs added as
they are heard.

- Played lists every play, newest first, repeats kept. A play is autoplayed when its context is a
  station, and gets a `~`. A song you queued during autoplay counts too. Old entries have no mark.
  `enter` plays the row.
- `m` starts a run at the cursor, the cursor extends or shrinks it, `m` again fixes the end and a
  third `m` starts a new run. *(orchestrator)*
- `x` drops or restores a row, `+` adds the run, `esc` clears it. Leaving the view or closing the
  panel clears it. Runs exist only in Played.
- With a filter on, `m` says "Clear filter to select". Opening a filter clears the run.
  *(orchestrator)*
- A run goes to the pin in full screen and to the picker otherwise. Songs are added oldest first,
  each once. Songs already there are skipped without asking.
- Adds go in batches of 50, one after another, and stop at the first failure. `add_tracks` is never
  retried, so it cannot apply twice. If the check fails, the app asks whether to add anyway.
- The picker shows no ✓ marks for a run. *(orchestrator)*
- The picker's first row is "+ New playlist". The cursor starts on the first real playlist, not on
  that row. *(orchestrator)*
- A playlist made from the `+` picker is not pinned. *(orchestrator)* One made from the picker that
  `A` opens is pinned, like any other choice there.
- `A` turns auto-add on or off. It adds to the pin. With no pin it opens the picker and pins the
  choice.
- A song is added when it is autoplayed and half of it has been heard (playing time, not position;
  30 s when the length is unknown). The current song counts when auto-add is turned on. If half of
  it was already heard, it is added at once. *(orchestrator)* Earlier songs are not added.
- A song already in the playlist is skipped silently.
- Changing, removing, deleting or unfollowing the pin turns auto-add off with a notice. A rename
  does not. It is off after a restart and works with history recording off.
- Time during a lost daemon connection or a crash does not count as listening. *(orchestrator)*
- One add at a time. A failed song is tried again with the next one. 403 or 404 turns auto-add off.
  Three failures in a row give one notice. *(orchestrator)*
- While on, `● auto-add: X` shows in the pinned column title in full screen and before the help
  line otherwise. It is left out while the full help is open and in zen mode. *(orchestrator)*
- Not done: stopping autoplay (needs a daemon change), runs in other lists, auto-add after a
  restart, a separate auto-add playlist.

## Lyrics and visualizer

- Lyrics come from lrclib.net and are off by default, because they send track, artist, album and
  duration to a third party. The settings row says so.
- The visualizer needs `cava`, is on by default when cava exists, and freezes while paused.
- `v` and `y` work with the panel open and save their state like the settings menu.

## Settings and look

- The website and other publicity take their inspiration from Minecraft. The tool itself ships in a
  neutral style, and Minecraft does not set its defaults. The five Minecraft-inspired themes ship in
  v0.3.1 as optional themes.
- A theme is colours only. A skin is a whole look: a theme plus cassette, art, visualizer and lyrics
  style. Minecraft, Catppuccin and other styled looks come as skins that the user picks (#43).
- The website icon is our own cassette drawing. It has no Spotify mark: their guidelines say a logo
  must not include or resemble theirs.
- `,` opens a settings overlay. Changes apply at once and are written to `config.yml`, keeping
  comments. "Reset all" removes the keys instead of writing defaults. Auth, ports, daemon command,
  hooks and log level stay file-only.
- Themes: `default`, `gruvbox`, `mono`, plus `catppuccin`, `catppuccin-latte`, `nord`, `dracula`,
  `tokyo-night`, `rose-pine`, `rose-pine-dawn`, `solarized-dark` and `solarized-light`, then
  `overworld`, `nether`, `the-end`, `deep-dark` and `cherry-grove`. The first three keep the
  terminal's background; the others paint their own while the app runs. `default`
  renders byte-identical to upstream except for failed-action messages. Bad theme config warns and
  falls back; it never fails startup.
- Text is at least 5:1 against a painted background and every other colour at least 3:1. The
  `solarized-light` text is one step darker than the published colour for this, and visualizer
  gradients are adjusted to 3:1. *(orchestrator)*
- The last five themes are inspired by Minecraft and change colours only. Their names and the website
  don't use the word as a title, and nothing is copied from the game: Mojang's guidelines count its
  textures and font as brand assets. The website uses Monocraft, an open-licensed font. The look
  should make sense to someone who has never played.
- Failed actions show in the error colour in every theme. `mono` shows errors in reverse video.
  Refusals such as "Can't move there" stay plain. *(orchestrator)*
- Cassette style `classic`, `minimal` or `art`. Panel width narrow 22 columns, medium 30, wide
  max(37, 50 %), capped so the cassette still fits at 80x24.

## Skins

Full behaviour: `.scratch/skins/spec.md`.

- A skin is one file in `~/.config/crazyspotify/skins/`, or in `skins.dir`. Picking one sets the look
  once; later changes are the user's and do not alter the skin.
- Panel width, cover mode and frame rate stay personal. A skin never turns lyrics on, because they send
  data to lrclib.net.
- Built in: `default` (neutral, stays active), `grassland`, `pastel` and `phosphor`.
- `your look` keeps the newest unsaved look only. *(orchestrator)*
- A picture that the current cassette style does not show is not packed into a saved skin, so that nobody
  shares it unknowingly. *(orchestrator)*
- Hand-built skins may use symlinks. Exporting one warns, and packs the art as it is. *(orchestrator)*
- Notices also show inside the settings menu, which covers the player display. *(orchestrator)*

## Album art

- `ui.cassette: art` puts the album cover where the cassette is, at the same size, so no layout moves.
  Covers come from Spotify's image servers and only while this style is on.
- The cover is drawn in half blocks, or in ASCII with 16 colours or fewer. A record in theme colours
  shows while a cover loads and when there is none. A failed cover is not announced; it is tried
  again on the next track. *(orchestrator)*
- kitty 0.28 or newer and Ghostty show the real picture. Everything else gets blocks, tmux and screen
  included. No sixel or iTerm2. `ui.art_mode: blocks` turns the picture off, also in the settings menu.
- Terminals are allowed by name, because some accept the picture but can't place it. One that is not
  on the list gets blocks, which is safe.
- The picture is deleted from the terminal on every exit except a forced kill.
- `ui.art_file` shows your own `.png`, `.jpg`, `.txt` or `.ans` file, or the built-in `vinyl` or `cd`.
  It takes the cover's place on every track, and then no covers are fetched. It is set only in the
  config file. *(orchestrator)*
- A text drawing is cut from its top left to 24 by 12 cells and centred when smaller. It keeps its
  own colours in every theme. *(orchestrator)*
- A bad file shows one notice for 3 s, which a new song does not cover, and the record in place of the
  cover. *(orchestrator)*
- An edited art file is read again when the style is switched off and on. *(orchestrator)*
- The user turned down a large now-playing view and theme colours taken from the cover (#36).

## Full screen

- `P` cycles the panel closed, side, full. Full screen hides the cassette and shows two columns:
  the browser on the left and a pinned playlist on the right.
- `t` pins a playlist. With a pin, `tab` switches column and `shift+tab` cycles library tabs; without
  a pin, `tab` is unchanged. `+` adds straight to the pinned playlist. *(orchestrator)*
- Panel state and pin are restored on restart. Zen inside full screen falls back to the side
  layout. *(orchestrator)*
- The pinned list loads 100 tracks at a time, the next 100 when the cursor is within 20 rows of the
  end. Until all are loaded, down on the last row does not wrap. A song added to a partly loaded
  playlist shows once you scroll there. *(orchestrator)*

## Playlist editing

- `c` create (private), `e` rename, `x` remove a song (instant, no undo), `J`/`K` move a song,
  `D` delete or unfollow (asks y/n). The keys work wherever a playlist's songs are listed.
- In the browser, `J` on the last row of a page moves the song to the next page and the cursor
  follows. `K` on the first row does the reverse. If that page doesn't load, nothing moves and the
  app says "Can't move there". A filter blocks moves. The pinned column stops at its last loaded row.
- While moves are being saved, reloads of that playlist wait, so the list never jumps back.
  *(orchestrator)*
- Non-editable playlists say "Can't edit <name>". Collaborative playlists count as editable, and
  `D` on them says "Unfollow". *(orchestrator)*
- Edits go through the daemon, not the Web API, to save the shared dev-mode quota.

## Robustness

- Library pages are cached on disk, on by default, 6 h TTL, refetched when a playlist's
  `snapshot_id` changes. `crazyspotify cache clear` and a settings row empty it.
- `crazyspotify doctor` runs 7 checks. The daemon check only verifies the binary resolves, because
  the daemon has no `--version`.
- Startup shows "Connecting… Ns" and a doctor hint after 20 s. The crash screen shows the daemon's
  last 20 lines; `r` restarts it. It appears after three automatic restarts; any exit the app did not ask
  for counts, also a clean one.
- A song that fails to play shows a short reason for 3 s. Of upstream v0.7.0 only this was taken. Its
  "patch bay" (`d`, play on another Connect device) was left out.
- Track-change hooks run argv only, never a shell string, with a 2 s timeout. `now-playing.json` is
  written even with no hooks.

## Release and naming

- Name `crazyspotify`, picked by the user over `lazify`. Config and state moved to
  `~/.config/crazyspotify` and `~/.local/state/crazyspotify` with no migration code.
- Ubuntu 24.04 and 26.04 only, one `.deb` each, plus `install.sh`. Homebrew, AUR, RPM and macOS
  builds were dropped.
- The daemon ships from the user's fork `sushantpadha/go-librespot`, pinned by tag.
- The README credits lazyspotify, says Claude wrote most of the new code, and is written plain and
  dry. The upstream logo was dropped for trademark risk.
- The plan is to merge the changes back into lazyspotify later, by PR.

## Known limits, accepted

- Theme colours can't be set from env vars.
- A terminal that ignores background colour requests shows light-theme text on its own background.
- `crazyspotify cache clear` run beside the app can't stop a refresh the app has in flight.
- With more than 500 playlists the `+` picker still checks each editable one for the song, eight at a
  time, so its ✓ marks take a while.
- Quitting within about 9 s of a reconnect whose status reads fail saves the position at the drop.
- Saving settings replaces `config.yml` atomically, which turns a symlinked config into a file.
- Each launch makes one uncached `/me` call. `doctor --no-network` is accepted but changes nothing.
- The lyrics cache is keyed by track only, so a provider switch keeps old results.
