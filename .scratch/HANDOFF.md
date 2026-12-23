# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-23)

- **v0.2.0 is released.** Daemon tag `v0.8.0-crazyspotify.2` (`ddd5f02`).
- **v0.3.0 is being built.** Lanes H, K and T are finished and in `v0.3.0` (`16d84f9`, tests pass). Their
  issues are closed and ticked in #17. What they do is in `DECISIONS.md` and `CHANGELOG.md`.
- **Lane V (album art) is in progress on `lane/art`.** #32 (`5022cdb`) and #33 (`677ed42`) are merged
  there with passing tests. #34 and #35 were stopped by the usage limit halfway.
- This file, the roadmap and `.scratch/v0.3.0/tools/` are newest on `lane/art`, not on `v0.3.0`.
- `make qa-live` runs `qa/live/scenarios/` against the real daemon. Ask the user before every run.

## The user's rules for v0.3.0

The user gave these for the whole build, and wants it carried on without waiting between lanes.

- Each ticket goes to its own Sonnet 5.6 subagent (`model: sonnet`) in its own worktree on
  `t/<lane><NN>-<slug>`. It gets the issue text, the spec path and the worktree path. It works test-first and
  commits, and does not push or write to GitHub.
- Read every diff before merging it, and run the full tests after each merge.
- When the lane's tickets are in: try the features in the demo build through tmux, run the `code-review`
  skill at medium on the lane, and do one fix round with Sonnet subagents.
- Merge the lane into `v0.3.0` and push. Close its tickets with a comment naming the merge commit. Update
  #17, ROADMAP, DECISIONS, CHANGELOG and this file, and add to "Try this".
- Pushing `v0.3.0`, `lane/*`, `t/*` and the session's own branch is allowed. So is commenting on, closing and
  updating issues in this repo.
- Never without asking first: merge or push to `main`, open a pull request, push to `upstream`, tag,
  release, run a GitHub Actions workflow, change the daemon repo, run `make qa-live`.
- Decide technical questions yourself. If a choice changes what the user sees and the spec does not cover it,
  take the simplest option and mark it "(orchestrator)" in DECISIONS. If a ticket fails twice, leave it out,
  say why on its issue, and go on with what does not depend on it.
- Skip #4, #36 and #37. Leave #13, #16, #18 and #19 open until the user has tried the fixes.
- At the end: a short summary of what is done, what is not and why, what was decided for the user, and what
  to try. Then stop.

## Next steps

1. **Set up.** `git fetch origin v0.3.0 lane/art t/V03-own-art t/V04-kitty` and check out `lane/art`. Copy
   `.scratch/v0.3.0/tools/` to your scratch directory and run the scripts from there, with the main checkout
   as the working directory, because they switch branches. Save the issue texts next to them:
   `gh api repos/sushantpadha/crazyspotify/issues/34 --jq .body > issues/34.md`, and the same for 33 and 35.
   Add a worktree for each open ticket: `git worktree add .claude/worktrees/V03-own-art t/V03-own-art`.
2. **Finish #34 and #35 in parallel**, one Sonnet subagent each. The briefs are `brief-V03.md` and
   `brief-V04.md`: replace `<SCRATCH>` and `<REPO>`, and add that the branch has a WIP commit to continue
   from, plus its list below.
3. **Merge each** with `merge.sh lane/art t/V03-own-art "Merge t/V03-own-art into lane/art"`. Read its
   `tests exit` line. Whoever finishes second merges `lane/art` into its branch first: both change
   `ui/v1/app/art.go`, `core/utils/ui_config.go` and `core/utils/config_load.go`.
4. **Close the lane**: demo try, code review of `v0.3.0...lane/art`, one fix round, docs, then
   `TRAILER=... land.sh lane/art "docs: lane V in v0.3.0"`, `close.sh` for #32 to #35 and `tick.sh 32 33 34 35`.
   Delete `.scratch/v0.3.0/tools/` in the docs commit.
5. **Finish**: this file describes v0.3.0 as built and waiting for the user. Send the summary. Stop.

### #34, branch `t/V03-own-art`, WIP commit `9026725`

- Written: file reading, the text sanitiser, the CD, `ui.art_file` (a path, `vinyl` or `cd`), the app wiring
  and tests for all of it. It builds and vets clean.
- Tests fail only in `TestArtFileReplacesTheCover`, because its six goldens have not been generated.
- Left: goldens, scenes in `restyle_test.go`, a look at the CD and text art in the demo, README,
  `docs/configuration.md`, and a real commit message.
- I read the code but have not reviewed the tests. The agent stopped before its own final check.

### #35, branch `t/V04-kitty`, WIP commit `043637f`

- Written: encoding, placeholders, terminal detection, send, resend and delete, `ui.art_mode` with a settings
  row, and tests. It builds and vets clean.
- Failing tests, all in `ui/v1/app`: `TestKittyDeletesWhenSwitchedOff/ui.art_mode`,
  `TestKittyDeletesBeforeQuitting/q`, `TestQuitSendsNothingWithoutAnImage`, and seven settings tests
  (`TestSettingsOpenAndClose`, `RowKinds`, `StepsApplyToTransport`, `KeepComments`, `ResetAll`,
  `ActionRowHook`, and `TestSettingsMenuAppliesCassetteAndPanelWidth`). The settings tests move by a fixed
  number of rows and the new row shifts them; that is my reading of the failures and not confirmed.
  The two quit tests press `q`; compare that with the Quit binding in `ui/v1/common/keys.go` before changing code.
- Left: those tests, README, `docs/configuration.md`, and the check in real kitty. No screenshot has been taken yet.
  kitty 0.32.2 installs with `apt-get install kitty imagemagick xdotool` and needs `Xvfb`.
- Look at `quit()`: it sleeps 100 ms so that the delete is written. Check that this is enough in real kitty.

### For the lane V review

- `TestFetchCancel` in `core/art` (#32) failed once in six runs for one subagent. The cause is unknown.
- `album_cover_url` in the daemon's `/status` is assumed. If the daemon does not send it, a track that changed
  while the connection was down shows the vinyl.

### Known leftovers for the final summary

- Creating a playlist is still retried on transport errors, so a dropped answer could create two.
- A normal socket close leaves history's clock running.
- The "Auto-add on" notice scrolls in the closed and side layouts. "Clear the filter to select" is cut off in
  the 30-column panel.
- An album added to the pinned playlist goes in one unbatched call.
- With more than 500 playlists the `+` picker still checks each one, 8 at a time.
- The queue view's context is not refreshed when only the context changes during a connection gap.
- List status text such as "Failed to load library" is not in the error colour, and the list loading spinner
  is not themed.
- `docs/index.html` lists three themes: update it at release. `docs/assets/screens/recent.png` is out of date
  (`vhs` was not available).
- The code review did not cover the lanes' own fix rounds (H07, H08, K05, K06, T04).
- Nothing in v0.3.0 has run against the real daemon.

### Waiting for the user

#36, #37, trying the fixes for #13, #16, #18 and #19, a `make qa-live S=02` run for #16 (ask first), and Ghostty
for #35. #4 is parked.

### Suggested skills

- `code-review` at medium, on the finished lane.
- `unslop:unslop`, on README, docs and changelog text.
- `mattpocock-skills:diagnosing-bugs`, for `TestFetchCancel` if the cause is not plain.
- `mattpocock-skills:resolving-merge-conflicts`, if #34 and #35 collide.

### Try this (user)

Add to this list as lanes land.

1. #18: play from a playlist for 30 s, open Recent, press `R`. The playlist is in Contexts. Quit during
   a song and reopen: the playlist goes on after it.
2. #19: in a playlist with more than 10 songs press `f`, `esc`, remove a song with `x`, filter for it. It is gone.
3. Played view: Recent, `R` twice. Autoplayed songs have a `~`. `m`, move, `m`, then `x` on one row,
   then `+` and "+ New playlist". The songs land oldest first.
4. Auto-add: pin a playlist, press `A`, let a playlist run out so autoplay starts. Each autoplayed song
   appears in the pinned column once half of it has been heard. This rests on the daemon sending a
   `spotify:station:` context for autoplay, which only a real account can confirm.
5. #9: in a playlist with more than 10 songs, put the cursor on row 10 and press `J`, then `K`. The song
   crosses to page 2 and back. Hold `J` for a few rows: the song should not jump back.
6. #28: pin a playlist with more than 100 songs and scroll past row 100 in full screen.
7. Themes: `,`, then `l` on Theme. Look at `catppuccin-latte`, `rose-pine-dawn` and `solarized-light` in
   your own terminal, and check that its colours are back after ctrl+c.
8. #15: with `mono`, make an action fail (for example, turn Wi-Fi off and press `L`). The message is in
   reverse video.
9. #37: let a playlist end. `curl -s 127.0.0.1:4040/status | jq .context_uri` starts with
   `spotify:station:`. Note whether the music stops by itself and after how many songs.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
