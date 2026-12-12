# Port the fork back to lazyspotify as a set of mergeable PRs

Status: needs-triage
Blocked by: None

The README says we plan to merge our changes back into lazyspotify. Right now that is one
150-commit divergence: 398 files, +23,274 / -3,380 lines on top of upstream v0.6.1 (`6dd042c`).
Upstream `main` has no new commits since, so nothing needs rebasing yet. Nothing in this ticket is
pushed or opened without the user's yes: opening PRs on someone else's repo is outward-facing.

## Two repos, daemon first

- **Daemon** (`dubeyKartikay/go-librespot`): 8 commits on `lazyspotify-queue` above upstream
  `master`: queue list/remove/skip_to (`b425da1`), four queue fixes, 1024-entry listing
  (`f2d2c0a`), playlist create/rename/move/remove (`71a288f`). The app PRs for queue and playlist
  editing need these merged and a new upstream daemon pin.
- **App** (`dubeyKartikay/lazyspotify`): everything else.

## What does not go upstream

The lane R rename (`crazyspotify` names, module path, config dirs, `CRAZYSPOTIFY_*` env), the
`.deb`-only packaging and manual-only workflows, the removal of Homebrew/AUR/RPM/macOS builds, our
README and logo change, and `.scratch/`. Each PR is cut from the pre-rename code shape, or the
rename is reverted inside the PR branch.

## Proposed PR order (app)

Each PR builds and passes `go test ./...` alone on top of the previous ones.

1. Test harness: fake daemon, fake Web API, app harness, goldens (lane A). No behaviour change;
   makes every later PR reviewable.
2. `core/state` for persisted files (lane A).
3. Recent panel + history (B1-B3), resume (B4), visualizer (B5).
4. Queue, repeat, like, add to playlist, output picker (lane C). Needs daemon PRs.
5. Redraw, wide-char text, filter, lyrics, hooks (lane D, minus themes).
6. Themes (D06) and the settings menu (lane F01/F02).
7. Full-screen two-column view (F03).
8. Library cache, doctor, crash screen (lane E).
9. Playlist editing keys (lane G). Needs daemon PRs.

## Steps

1. Ask the user whether to contact the upstream maintainer first (an issue on lazyspotify
   proposing the series). Their answer may change the split or the order.
2. Build each PR branch from `6dd042c` by cherry-picking the lane merges, with renames reverted.
   Use one subagent per PR in its own worktree.
3. For each branch: `make build`, `go test ./...`, and a short PR body (`/pr`).
4. Stop and list the exact `gh pr create` commands for the user.

## Acceptance criteria

- One branch per PR above, each green alone and stacked.
- No crazyspotify names, packaging or `.scratch/` content in any branch.
- Daemon PR branches ready on `fork`, app PR branches on `origin`, nothing opened upstream
  without the user's yes.

## Comments
