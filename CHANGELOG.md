# Changelog

All notable changes to crazyspotify. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `crazyspotify play` starts the app with a song, album, artist or playlist, by name or by Spotify link. If crazyspotify is already running, it plays there.

## [0.3.1] - 2026-12-24

This release bundles the daemon tag `v0.10.8-crazyspotify.1`.

### Added

- Five themes inspired by Minecraft: `overworld`, `nether`, `the-end`, `deep-dark` and `cherry-grove`.
- A song that fails to play shows a short reason in the player display. (#49)
- Skins: a whole look (theme, cassette, own art, visualizer colours, lyrics layout) in one file. The first row of the settings menu steps through them and shows `(changed)` after an edit. "Save as skin" stores the current look. `your look` keeps the last unsaved one. (#43)
- `crazyspotify skin list`, `import`, `export` and `remove`. (#43)
- Four built-in skins: `default`, `grassland`, `pastel` and `phosphor`, and a built-in art piece, `block`. (#43)
- `skins.dir` (or `SKINS_DIR`) sets the skins directory. The default is `~/.config/crazyspotify/skins/`. (#43)
- The `green-screen` theme, green on black.

### Changed

- The website has a night sky background with stars that move away from the cursor, a new heading font, new colours and slightly larger text.
- The website has a new icon, a pixel-art cassette.

### Fixed

- Messages such as "Cache cleared" show inside the settings menu, which covers the player display.
- A daemon that stops for any reason is restarted, up to three times. Before, only a crash was. (#44)
- After the daemon restarts, the last song comes back paused where it stopped, with the chosen output and repeat mode. (#45)
- The play key no longer starts the timer when nothing is loaded. (#45)
- The queue names the right playlist or album after a lost connection. (#46)
- A new autoplay station skips songs already played since autoplay began. (#47)
- The daemon notices dead connections and retries stalled audio, from upstream go-librespot v0.10.8.1.
- `+` on an album in full screen adds every track to the pinned playlist, not only the first 50.
- "Failed to load library" and the other list errors show in the theme's error colour, and the loading spinner follows the theme.
- "Clear filter to select" is shorter, so the narrow side panel no longer cuts it off.

## [0.3.0] - 2026-12-24

This release bundles the daemon tag `v0.8.0-crazyspotify.3`.

### Added

- `R` in the Recent tab has a third view, Played. It lists every play, newest first, with `~` on autoplayed songs. (#20, #21)
- `m` in Played selects a run of plays and `x` drops or restores one. `+` adds the run to a playlist, oldest first, and skips songs already there. (#22, #23)
- The `+` picker has a "+ New playlist" row that creates a playlist and adds to it. (#24)
- `A` turns auto-add on or off. While it is on, each autoplayed song goes to the pinned playlist once half of it has been heard. (#25)
- Nine themes: `catppuccin`, `catppuccin-latte`, `nord`, `dracula`, `tokyo-night`, `rose-pine`, `rose-pine-dawn`, `solarized-dark` and `solarized-light`. They set the terminal's background while the app runs. (#30, #31)
- `ui.cassette: art` shows the album cover in place of the cassette, in coloured blocks, or in ASCII on terminals with 16 colours or fewer. (#32, #33)
- kitty (0.28 or newer) and Ghostty show the real cover picture. `ui.art_mode: blocks` turns it off. (#35)
- `ui.art_file` shows a `.png`, `.jpg`, `.txt` or `.ans` file, or the built-in `vinyl` or `cd`, in place of the cover. (#34)

### Changed

- Failed actions show in the theme's error colour. The `mono` theme shows errors in reverse video. (#15)
- `J` and `K` move a song across page edges in the side panel. (#9)
- The pinned column loads more songs as you scroll, past the first 100. (#28)

### Fixed

- Autoplay goes on after its first 100 songs. Before, the music stopped there. (#37)
- `J` moves a song down in a playlist. Before, the list showed the move but Spotify kept the old order. (#42)
- A playlist created with `c` has its name on Spotify. Before, it had none. (#42)
- An empty playlist opens as an empty list instead of an error. (#42)
- Playlist songs load in batches. 100 songs take about 1 second instead of 17, and long pinned playlists no longer time out. (#42)
- Playlists past the first 500 can be picked, pinned, renamed and edited. (#27)
- Moving songs quickly with `J`/`K` no longer makes the list jump back while it reloads. (#9)
- A song removed just before switching tabs is gone from the list when you return. (#29)
- Changing the theme also recolours the song line and the info strip at once. (#31)
- Opening the filter again shows every page of the list at once. (#29)
- Adding songs to a playlist is no longer retried after a dropped connection, which could add them twice. (#23)
- Creating a playlist is no longer retried after a dropped connection, which could create it twice. (#38)
- Adding a song to the pinned playlist through the `+` picker refreshes the pinned column. (#24)
- After a lost connection to the daemon, history and resume pick up the song that is playing now, and the gap does not count as listening. (#29)
- History, Recent contexts, resume and the queue header know which album or playlist is playing. (#18)
- The player timer and synced lyrics catch up after the app stalls or loses its connection to the daemon. (#16)
- Filtering a playlist after removing or moving a song shows the current songs. (#19)
- A library page dropped from the cache is no longer written back by a refresh already running. (#13)
- When the daemon closes the event connection cleanly, for example on shutdown, the app reconnects. Before, it got no more events and history kept counting. (#39)
- After a reconnect the app keeps asking the daemon until it knows which song is playing. With no session it stops the timer. (#40)
- Pressing enter or `y` twice quickly no longer creates a playlist or deletes one twice. A late add question no longer covers another prompt. (#41)
- Auto-add and `+` on the same song no longer add it twice. After a failed create, the playlist shows if it was made. (#41)
- A bad `ui.art_file` error no longer hides the title of the next song you play. (#41)

## [0.2.0] - 2026-12-17

This release bundles the daemon tag `v0.8.0-crazyspotify.2`.

### Added

- `lyrics.layout` sets how long lyric lines are shown: `truncate`, `wrap` or `wide`.
- `lyrics.max_lines` caps the number of lyric lines on screen.
- `visualizer.color` colours the visualizer bars: `solid`, `accent`, `height`, `gradient` or `rainbow`.
- Paused playback shows the elapsed time with a pause mark in place of the `READY` label.

### Changed

- Play/pause, seek, next, previous, volume and shuffle give up after 5 seconds and are not retried.
- Holding a seek key sends one request at a time, plus one follow-up with the summed steps.
- The like and unlike toasts use the same wording.
- The config is read with yaml.v3 in place of viper, which makes the binary 0.69 MB smaller.

### Fixed

- A queued track stays in the queue when you jump to a playlist row, and plays next.
- The daemon no longer stops answering after rapid seeks near the end of a track. A seek to or past the end now skips to the next track.
- The app no longer freezes when the daemon stops answering.
- When resuming the last track fails, playing that track later starts from the beginning. Before, it jumped to the old position.
- Saving settings writes through a symlinked `config.yml` and keeps the link.
- A data race in the daemon restart code.

## [0.1.0] - 2026-12-12

First release of crazyspotify (renamed from lazyspotify), a fork of [lazyspotify](https://github.com/dubeyKartikay/lazyspotify) v0.6.1.
It ships with a patched go-librespot daemon and targets Ubuntu 24.04 and 26.04.

### Added

- Play queue: `a` adds the selected item, `Q` opens a queue overlay.
- `r` cycles repeat (off, context, track).
- `L` likes or unlikes the current or selected track.
- `+` adds a track to a playlist.
- `o` opens an output device picker.
- Playlist editing: `c` create, `e` rename, `x` remove a song, `J`/`K` move a song down/up, `D` delete or unfollow.
- `R` opens a Recent panel with played tracks and contexts.
- The last track and position are restored on the next start.
- `v` toggles a cava-based audio visualizer.
- `y` toggles synced lyrics from lrclib.net.
- `f` filters the current list.
- `ctrl+l` redraws the screen.
- Settings menu on `,` with live apply and write-back to `config.yml`.
- Colour themes: default, gruvbox, mono, with per-colour overrides.
- Minimal cassette art and a configurable panel width.
- Full-screen workspace: `P` cycles the media panel (closed, side, full), `t` pins a playlist, `tab` switches column.
- Disk cache for library pages, refreshed in the background. `crazyspotify cache clear` empties it.
- `crazyspotify doctor` checks client ID, token store, daemon, port, audio, cava and keyring. `--no-network` skips network checks.
- Track-change hooks and a `now-playing.json` file.
- A screen with the daemon's last output when it crashes, and a "connecting" status while it starts.
- Ubuntu `.deb` packages and `install.sh`.

### Changed

- Renamed from lazyspotify to crazyspotify: the binary, config directory (`~/.config/crazyspotify`) and daemon path.
- Long scrolling text starts with its first word centred.
- Removed the unfinished `auth` and `play` commands.
- Packaging is now `.deb` only. Homebrew, AUR, RPM and macOS archives are no longer built.
