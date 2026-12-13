# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-13, after the second maintenance session)

- Every lane (A-G, R) is merged on `main`. No lane, ticket or worktree branches are left.
- **v0.1.0 is released**: GitHub Release from `0f35fac`, `.deb` for Ubuntu 24.04 and 26.04,
  daemon tag `v0.8.0-crazyspotify.1` (`e11f7d9`) on `sushantpadha/go-librespot`.
- The landing page is live at https://sushantpadha.github.io/crazyspotify/, served by GitHub
  Pages from `docs/` on `main`. Pushing `main` updates it.
- `scripts/ship.sh` is the maintainer's push and release helper (see `docs/distribution.md`).
  Agents don't run its `--docs` or `--release` modes.
- Open tickets are GitHub Issues #1-#4. The lane A-G and R ticket files were deleted from
  `.scratch/`; their specs stay.
- The daemon checkout `../go-librespot` is on branch `lazyspotify-queue`. Its `origin` is upstream;
  push only to `fork`.
- Not yet checked by a person: `curl ... install.sh | sh` on a real Ubuntu machine, and login plus
  playback with the packaged daemon. The release workflow's container smoke test passed.

## Next

Nothing is in flight. Options to offer the user:

- Triage issue #2 (J/K across page edges needs a grill).
- Start issue #4 (ask the user about contacting upstream first).
- Grill a new lane from the ideas in `ROADMAP.md`.
- For the next release, follow `docs/distribution.md`.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
- Delete the merged remote branch `origin/chore/maintenance-2026-12-12`.
