# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-17, after the v0.2.0 release)

- **v0.2.0 is released.** Checklist #8 is closed. Daemon tag `v0.8.0-crazyspotify.2` (`ddd5f02`).
- v0.1.0 daemon tag: `v0.8.0-crazyspotify.1` (`e11f7d9`).
- Per-lane specs were moved out of `.scratch/` (to the system trash). Git history has them.
- `make qa-live` runs `qa/live/scenarios/` against the real daemon. Ask the user before every run.
- No ticket worktrees or branches are left in either repo.

## Next: v0.3.0

Tracking issue: #17 "Road to v0.3.0" (#9, #13, #14, #15, #16, #4). #9 is grilled; #16 needs triage.

Planned on 2026-12-22. Fixes for #13, #16, #18 and #19 are built and merged into `lane/v030-fixes`,
waiting for the user to try them; #16 also needs a `make qa-live S=02` run. The rest is not built. Each plan ends with questions for the user; get answers
before writing tickets.

- `.scratch/v0.3.0/plan.md`: the open issues, a cause for #16, and two new bugs (#18, #19).
- `.scratch/played-queue/plan.md`: played list, save to playlist, auto-add. Needs N1 first.
- `.scratch/graphics/plan.md`: album art, themes, static art.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
