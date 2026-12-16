# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-16, after the issues session)

- Every lane (A-G, R) and `lane/tests` is merged on `main`. Four clean leftover worktrees from an
  earlier session (`H01-shrink`, `I01-fakes`, `I02-keys-smoke`, `I03-coverage`, all at `63cd8e0`)
  are still there, untouched. Local branch `t/i01-viper-swap` parks the viper removal (0.69 MB).
- **v0.1.0 is released**: GitHub Release from `0f35fac`, `.deb` for Ubuntu 24.04 and 26.04,
  daemon tag `v0.8.0-crazyspotify.1` (`e11f7d9`) on `sushantpadha/go-librespot`.
- The landing page is live at https://sushantpadha.github.io/crazyspotify/, served by GitHub
  Pages from `docs/` on `main`. Pushing `main` updates it.
- `scripts/ship.sh` is the maintainer's push and release helper (see `docs/distribution.md`).
  Agents don't run its `--docs` or `--release` modes.
- Open issues: #2, #3, #4, #6. #1 is closed (no dependency saves 1 MB). #3 is done on `main`
  (`b3ac292`: async fake daemon, input-key test, per-id fixtures, TUI smoke, coverage over 70%).
  #6 features 1-2 are on `main`; feature 3 (visualizer colours) needs a spec from the user.
- `make qa` runs the prompt-driven UI scenarios (`qa/README.md`), one isolated `claude -p` per
  scenario. Past run results are in `.audit/qa-results/` (untracked).
- The daemon checkout `../go-librespot` is on branch `lazyspotify-queue`. Its `origin` is upstream;
  push only to `fork`.
- Not yet checked by a person: `curl ... install.sh | sh` on a real Ubuntu machine, and login plus
  playback with the packaged daemon. The release workflow's container smoke test passed.

## Next

Nothing is in flight. Options to offer the user:

- Ask the user about the UX questions from the scenario runs: paused shows `READY` (cassette.go:149),
  the queue overlay stays open after `enter`, like/unlike toasts are worded differently, and a
  queued track vanishes after jumping to a context row.
- Triage issue #2 (J/K across page edges needs a grill).
- Start issue #4 (ask the user about contacting upstream first).
- Grill a new lane from the ideas in `ROADMAP.md`.
- For the next release, follow `docs/distribution.md`.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
