# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-17, after the issues and daemon-hang session)

- **v0.1.0 is released**: GitHub Release from `0f35fac`, `.deb` for Ubuntu 24.04 and 26.04,
  daemon tag `v0.8.0-crazyspotify.1` (`e11f7d9`) on `sushantpadha/go-librespot`.
- **Next release is v0.2.0** with daemon tag `v0.8.0-crazyspotify.2`. The checklist is issue #8.
  Nothing is tagged or released.
- `main` is pushed. Since v0.1.0 it adds:
  - lyrics layout and max lines, and visualizer colours (#6, closed)
  - the viper removal (#1, closed, app 0.69 MB smaller)
  - test seams, coverage and `make qa` (#3, closed)
  - tests isolated from the developer's config
  - time shown while paused, matching like toasts
  - 5 s transport timeouts with no retry, and coalesced seeks
  - `dev-daemon.sh` accepting a worktree as `DAEMON_SRC`
- Daemon `lazyspotify-queue` is pushed to `fork` at `9e2999e`:
  - `b05e8e2` keeps the queue on a jump to a context row.
  - `ad54ce8` and `9e2999e` fix a hang: position and seek calls no longer wait on a stalled chunk
    download, and source changes return 503 after 3 s. The hang predates `b05e8e2`.
  - The user playtested both on 2026-12-17 and they work.
  - Open risk: on PulseAudio, a seek's `Drop` may still wait on a stalled read. Not seen in the
    playtest.
- Open issues:
  - #2 (known limits: triage, J/K needs a grill)
  - #4 (upstream PRs: ask about contacting upstream first)
  - #7 (`make qa-live` spec, `ready-for-agent`)
  - #8 (v0.2.0 checklist)
- `make qa` runs the demo UI scenarios (`qa/README.md`). Past results and the session decision log
  are in `.audit/` (untracked).
- The landing page is served by GitHub Pages from `docs/` on `main`. Pushing `main` updates it.
- `scripts/ship.sh` is the maintainer's push and release helper (see `docs/distribution.md`).
  Agents don't run its `--docs`, `--release-dry` or `--release` modes.
- The daemon checkout `../go-librespot` is on branch `lazyspotify-queue`. Its `origin` is upstream;
  push only to `fork`.
- No ticket worktrees or branches are left in either repo.

## Next

Work through issue #8's blockers, then its checks, in a new session:

1. #7: build `make qa-live`. All test config stays in a gitignored folder in the project. Ask
   the user before every live run.
2. Run the live scenarios against `9e2999e`, including queue jump and rapid seek.
3. #2: grill J/K with the user. Then turn each item into its own issue or mark it `wontfix`.
4. The checks in #8:
   - `CHANGELOG.md` and `debian/changelog` entries
   - manifest bump to 0.2.0 and `v0.8.0-crazyspotify.2`
   - check `git ls-remote --tags origin` for `v0.2.0`, since the local tag list has upstream's
5. Stop before tagging, the dry run and the release. Each needs the user's yes.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
- After release: `curl ... install.sh | sh` on a real Ubuntu machine, then log in and play.
