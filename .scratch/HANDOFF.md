# Handoff

Read this first in a fresh session, then `CLAUDE.md`, `.scratch/ROADMAP.md` and `.scratch/release/spec.md`.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.
Per-lane flow: `.scratch/ROADMAP.md`. Ticket worktree recipe and lessons: `CLAUDE.md`.

## State (2026-12-12, session 6)

- All feature lanes (A-G, E1/E2) are on `main`.
- Lane R (`lane/release`, not merged, not pushed): project renamed **crazyspotify** (user's choice,
  after `lazify` was tried first), module `github.com/sushantpadha/crazyspotify`. Tickets
  `.scratch/release/issues/01-06` all resolved. Contains: `cmd/crazyspotify-demo` (fake Spotify,
  `make demo`, `make demo-assets` with vhs+ttyd in `~/.local/bin`), new README + `docs/configuration.md`,
  `.deb`-only release workflow (one `.deb` per Ubuntu 24.04/26.04), `install.sh`, CHANGELOG.
- Verified: `make build`, `go vet`, `go test ./...`; `.deb` built locally and run extracted (help,
  version, first-run config creation). NOT verified: install in a real container (docker was down;
  the release workflow's smoke job does it), real login/playback with the packaged daemon.
- Local dev: `make daemon` again (binary is now `target/crazyspotify-librespot`), and
  `mv ~/.config/lazyspotify ~/.config/crazyspotify` (clean break, no migration code).
  State dir moves the same way (`~/.local/state/lazyspotify` -> `crazyspotify`).

## Next (needs the user's go; outward-facing)

Publish sequence: `docs/distribution.md` "Publishing a release". In short:
1. Daemon tag `v0.8.0-crazyspotify.1` at `e11f7d9` pushed to remote `fork` in `../go-librespot`.
2. Create non-fork repo `sushantpadha/crazyspotify`, add remote `crazyspotify`, merge `lane/release`
   into `main`, push `main`. Then run the Release workflow by hand (dry run, then publish=true),
   only after the user says so: workflows are manual only, releases are a hard gate (CLAUDE.md).
3. After it's green: a real-container check (`curl ... install.sh | sh` on 24.04).

## Known gaps carried forward

- Resume: if the paused load fails, the pending seek stays until the next metadata event.
- `v` and `y` hotkeys: see DECISIONS; J/K stop at the loaded page edge (shipped as is, in README).
- Mono theme shows errors in the same white as titles.
- Remotes: `origin` = sushantpadha/crazyspotify (official; work on non-main branches), `upstream` = dubeyKartikay/lazyspotify (fetch only). The old `sushantpadha/lazyspotify` fork is retired; the user will delete it. Its branches were copied to `origin`. Old lane branches stay until the user says to clean up.
