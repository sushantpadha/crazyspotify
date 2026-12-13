# Issue tracker: GitHub Issues

Tickets live as GitHub Issues on `sushantpadha/crazyspotify`. Use the `gh` CLI with
`-R sushantpadha/crazyspotify`; never file on `upstream` (dubeyKartikay/lazyspotify).

Specs, `HANDOFF.md`, `ROADMAP.md` and `DECISIONS.md` stay in `.scratch/`. Tickets from lanes
A-G and R were local files under `.scratch/<feature>/issues/`. They were deleted on 2026-12-13
and are still in git history (`git show 962cf72:.scratch/<feature>/issues/<file>`).

## Conventions

- One issue per ticket. Title: `<lane><NN>: <summary>`, matching the branch `t/<lane><NN>-<slug>`.
- Group a feature's tickets with a `feature:<slug>` label, and link the spec path
  (`.scratch/<feature-slug>/spec.md`) in the issue body.
- Triage state is a label (see `triage-labels.md`). An issue carries one triage label at a time.
- Discussion goes in issue comments. Close the issue when its branch merges into the lane
  branch, with a comment naming the merge commit.

## When a skill says "publish to the issue tracker"

`gh issue create -R sushantpadha/crazyspotify --title ... --body-file ... --label ...`

## When a skill says "fetch the relevant ticket"

`gh issue view <number> -R sushantpadha/crazyspotify --comments`
