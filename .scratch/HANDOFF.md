# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-17, after the v0.2.0 blockers session)

- **v0.1.0 is released**: GitHub Release from `0f35fac`, `.deb` for Ubuntu 24.04 and 26.04,
  daemon tag `v0.8.0-crazyspotify.1` (`e11f7d9`) on `sushantpadha/go-librespot`.
- **v0.2.0 is ready to tag.** Every blocker in issue #8 is ticked. Nothing is tagged or released.
  - Manifest: `crazyspotify_version: "0.2.0"`, `daemon_tag: "v0.8.0-crazyspotify.2"`,
    `daemon_commit: ddd5f02...`. `validate-manifest.sh` passes. The tag doesn't exist yet.
  - `CHANGELOG.md` and `debian/changelog` have 0.2.0 entries dated 2026-12-17. Change the date if
    the release slips.
  - `git ls-remote --tags origin` has only `v0.1.0`.
- Daemon `lazyspotify-queue` is at `ddd5f02`, pushed to `fork`. It fixes a hang on PulseAudio:
  a seek past a track's end started an empty stream whose `Start` waited forever and blocked
  manageLoop. A seek at or past the end now skips to the next track, and output Resume/Drop give
  up after 2 s. Full daemon suite passes; player tests pass under `-race`.
- `make qa-live` (#7, closed) runs `qa/live/scenarios/` against the real daemon on the maintainer's
  account. Everything lives in `.qa-live/` (gitignored); the login is done. All 7 scenarios pass
  against `ddd5f02` (runs 20261217-180112 and 20261217-230314, summaries on #7 and #8).
  Ask the user before every run.
- #2 is triaged and closed. #11 (resume seek) and #12 (symlinked config) are fixed on `main`, and
  #10 was already handled. After v0.2.0: #9 (J/K across pages, grilled), #13, #14, #15. #16 (timer
  ~23 s behind the daemon, seen once) needs triage.
- No ticket worktrees or branches are left in either repo.

## Next

Open items in #8, each needing the user:

1. Maintainer playtest of a local build (`make daemon && make run`), and `/status` and
   `/player/queue` on port 4040 against the screen.
2. Optional before release: `make qa` on the 15 demo scenarios, and the README key tables and
   `docs/configuration.md` check.
3. Release steps. Ask for a yes on each, then run:
   - Daemon tag: `git -C ../go-librespot tag -a v0.8.0-crazyspotify.2 ddd5f028218c7abd09f26391101e47ccb64a19bf -m "crazyspotify v0.2.0 daemon"`
     then `git -C ../go-librespot push fork v0.8.0-crazyspotify.2`
   - Dry run: `scripts/ship.sh --release-dry` (green on 24.04 and 26.04, first CI run of the TUI
     smoke step)
   - Release: `scripts/ship.sh --release`

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
- After release: `curl ... install.sh | sh` on a real Ubuntu machine, then log in and play.
