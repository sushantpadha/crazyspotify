# Changelog

All notable changes to crazyspotify. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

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
