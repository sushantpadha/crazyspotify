# Roadmap: lane flow and status

How new work gets built, and what has shipped. Ground rules live in `CLAUDE.md`, product decisions
in `.scratch/DECISIONS.md`, the current state in `.scratch/HANDOFF.md`.

## Per-lane flow

Roles: the **user** decides features and UX only. The **orchestrator** (the main Opus session)
owns everything technical: reading the code, specs, tickets, delegation, merging and review.
Codebase questions never go to the user.

1. **Grill** (user + orchestrator): `/grilling` on the lane's idea. Ask only about behaviour the
   user would notice: what it does, keys, edge cases, what's in or out. Give a recommended answer
   per question so "all good" settles a round. `/prototype` only when the user needs to see a UI.
2. **Spec + tickets** (orchestrator): `.scratch/<lane-slug>/spec.md`, and one GitHub Issue per
   ticket per `docs/agents/issue-tracker.md`, with `Blocked by: #N` lines. Record lasting product choices in
   `DECISIONS.md`. The user skims the spec and says go.
3. **Build** (orchestrator + sonnet subagents, no user): branch `lane/<lane-slug>` from `next`.
   One subagent per ticket in its own worktree (recipe in `CLAUDE.md`), branch
   `t/<lane><NN>-<slug>`, test-first (`/tdd`). Unblocked tickets run in parallel. A ticket is done
   when `make build` and `go test ./...` pass in its worktree. The orchestrator merges each ticket
   into the lane branch and re-runs the tests.
4. **Review** (orchestrator): `/code-review medium` on `next...lane/<lane-slug>`, one fix round via
   subagents, then a short "try this" list for the user to check by hand.
5. **Land + retro**: merge the lane into `next` and push. On the user's OK, merge `next` into `main`. Write lessons into `CLAUDE.md`,
   and add the lane to the table below. Its ticket issues are already closed (step 3).

## Lane status

All lanes are done and on `main`. v0.1.0 was released on 2026-12-12, v0.2.0 on 2026-12-17, and v0.3.0 and v0.3.1 on 2026-12-24.

| Lane | Slug | What shipped |
|---|---|---|
| A Foundation | `foundation` | Fake daemon and Web API, app test harness, `core/state`. |
| B Headline | `headline` | Recent panel, resume, cava visualizer. |
| C Playback and library | `playback-library` | Queue (daemon endpoints), repeat, like, add to playlist, output picker. |
| D UX | `ux` | Redraw, wide-char safe text, filter, lyrics, track-change hooks, themes. |
| F Settings | `settings` | Settings menu, visual options, full-screen two-column view. |
| G Playlist editing | `playlists` | Daemon playlist endpoints, create/rename/remove/move/delete keys. |
| E Robustness | `shipping` | Library cache, `doctor`, crash screen. E3 packaging moved to lane R. |
| R Release | `release` | Rename to crazyspotify, demo mode and VHS assets, `.deb` release, README. |

## Next

No lane is planned. These lanes made up v0.3.0 (issue #17).

| Lane | Slug | Tickets, in order | Can run in parallel | Status |
|---|---|---|---|---|
| H Played and auto-add | `played` | #20, #21, #22, #23, #24, #25, #26 | none: each needs the one before | released |
| K Known limits | `limits` | #27, #28, #9, #29 | #29 beside #27; #9 after #28 (both touch song moves) | released |
| T Themes | `themes` | #15, #30, #31 | none; do not ship #30 without #31 | released |
| V Album art | `art` | #32, #33, #34, #35 | #34 and #35 after #33 | released |
| K Leftovers | `leftovers` | #38, #39, #40, #41 | #38 beside #39; #40 beside #41 | released |

For v0.3.1 (issue #52):

| Lane | Slug | Tickets, in order | Can run in parallel | Status |
|---|---|---|---|---|
| S Skins | `skins` | #55, #56, #57, #58, #59 | #56, #57 and #58 after #55; #59 last | released |

#14 closed with #27 and #28.

## Out of scope

Local files and other providers (upstream #14), proxy support (#40), macOS (#50), NixOS packaging
(#61). Each is large or not relevant to Ubuntu users.
