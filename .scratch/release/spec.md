# Release as `lazify` (lane R)

Status: ready-for-agent

Decided with the user 2026-12-12. Goal: a standalone repo friends can find, understand in 30 s,
install on Ubuntu 24.04/26.04 with one command, and enjoy.

## Decisions (user)

- **2026-12-12 later: name changed to `crazyspotify`** (user's call, overriding lazify below; free on GitHub/apt/AUR/brew/snap; Spotify guidelines discourage "Spotify" in app names, user accepts). Applied by ticket 06 after 02. README must credit lazyspotify as the source and disclose AI use (Claude Opus 5.5 orchestrator, Sonnet 5.5 subagents).

- Name **lazify** (derived from lazyspotify; no "spot", Spotify forbids Spot/Spoti names). Free on
  GitHub, apt, Debian, snap, AUR, Homebrew. Not `lazyfy`: that's another Spotify TUI.
- New **non-fork** repo `sushantpadha/lazify` (forks are hidden from GitHub search). Old fork untouched.
  Go module `github.com/sushantpadha/lazify`.
- Daemon stays on `sushantpadha/go-librespot`, pinned to tag `v0.8.0-lazify.1` at `e11f7d9`
  (branch `lazyspotify-queue`, already pushed). Installed binary renamed `lazify-librespot`.
- Install: `.deb` on GitHub Releases (daemon included) + a one-line `install.sh`.
- README: casual, product-ish, for strangers.
- Config/state dirs: **clean break**, no migration code (`~/.config/lazify`, `~/.local/state/lazify`).
- J/K across pages: ship as is, documented.
- Client ID: each user creates their own Spotify app (as upstream). README walks them through it.

## Decisions (orchestrator)

- First version `v0.1.0` (new package name, no version clash with upstream `lazyspotify`).
- Env vars: `LAZYSPOTIFY_*` → `LAZIFY_*`. Hook vars `LS_*` stay (documented API, short, still fits).
- Drop upstream-only channels (Homebrew, AUR, RPM, Launchpad, macOS archive, site deploy). The
  fork ships `.deb` only; source build still works elsewhere.
- Drop the upstream logo (Spotify-like icon). Hero GIF instead.
- Upstream attribution stays: LICENSE untouched, credits in README, `debian/copyright` keeps upstream.

## Tickets

01 rename · 02 demo mode + VHS assets · 03 release prep · 06 rename lazify -> crazyspotify · 04 README · 05 fresh-eyes check
