# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-12, after the maintenance session)

- Every lane (A-G, R) is merged on `main` and pushed to `origin` (`sushantpadha/crazyspotify`).
  No lane, ticket or worktree branches are left.
- **v0.1.0 is released**: GitHub Release from `0f35fac`, `.deb` for Ubuntu 24.04 and 26.04,
  daemon tag `v0.8.0-crazyspotify.1` (`e11f7d9`) on `sushantpadha/go-librespot`.
- The daemon checkout `../go-librespot` is on branch `lazyspotify-queue`. Its `origin` is upstream;
  push only to `fork`.
- Not yet checked by a person: `curl ... install.sh | sh` on a real Ubuntu machine, and login plus
  playback with the packaged daemon. The release workflow's container smoke test passed.
- Docs were trimmed and checked against the code on 2026-12-12 (branch
  `chore/maintenance-2026-12-12`).

## Next

Nothing is in flight. Options to offer the user:

- Triage `.scratch/known-limits/issues/01-accepted-limits.md` (J/K across page edges needs a grill).
- Start `.scratch/upstream-prs/issues/01-split-into-prs.md` (ask the user about contacting upstream first).
- Grill a new lane from the ideas in `ROADMAP.md`.
- Before the next release, update `.scratch/release/publish.sh` (it still targets v0.1.0 and the
  deleted `lane/release` branch) and follow `docs/distribution.md`.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
- `target/` still holds pre-rename binaries (`lazify`, `lazyspotify`, `lazyspotify-librespot`).
  They are gitignored and safe to delete.
