# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-24)

- **v0.2.0 is released.** Daemon tag `v0.8.0-crazyspotify.2` (`ddd5f02`).
- **v0.3.0 is built, not released.** Lanes H, K, T and V are on the branch `next` and its tests pass. It is
  not on `main`. What it does is in `DECISIONS.md` and `CHANGELOG.md`.
- The next session runs on the user's own computer, for the real daemon and account.
- Work on `next`. Never use the name `v0.3.0` for a branch: it clashes with the tag. Local tags `v0.2.0` to
  `v0.6.1` can come from lazyspotify (`docs/distribution.md`), so check `git ls-remote --tags origin`.

## What the user decided (2026-12-24)

- Finish everything below, then release v0.3.0. No v0.4.0 split and no new features.
- #36 (large now-playing view, colours from the cover) is dropped. #4 stays parked.
- #13 is closed on its tests.
- #37 (autoplay stops when a station ends) is fixed only if it is seen to happen. The daemon repo may then be
  changed, on a branch pushed to `fork`. A daemon tag still needs a yes.
- `make qa-live` may run for #16. Ask right before each run, since it plays music.

## Next steps

1. Done: #38 and #39 (creating a playlist is sent once; the app reconnects after a normal socket close).
2. Done: the review of the lanes' fix rounds. What it found is fixed in #40 and #41.
3. Testing on the real account. Passed: #18, #19, #9, #28, auto-add, reconnect after a crash, covers as blocks.
   #37 was seen (a station ends after 100 songs) and #42 was found (create, `J`, empty and long playlists).
   Both are fixed on the daemon branch `t/autoplay-playlists` on `fork` (`1addeee`) and tried live. They ship
   with a new daemon tag, which needs a yes. Left: #16 (`make qa-live S=02`, ask first) and Ghostty (11).
4. Prepare the release: themes in `docs/index.html`, new screenshots and an album art one
   (`make demo-assets`, needs `vhs`), manifest version 0.3.0, `debian/changelog`, the date in
   `CHANGELOG.md`. Run `/unslop` on the text. The daemon pin moves to the new tag; then close #37 and #42.
5. Stop. Show the user the exact commands from `docs/distribution.md` and wait for a yes to merge into
   `main` and release v0.3.0.

## The user's rules for v0.3.0

The user gave these for the build. Where "What the user decided" above differs, it wins.

- Each ticket goes to its own Sonnet 5.6 subagent (`model: sonnet`) in its own worktree on
  `t/<lane><NN>-<slug>`. It gets the issue text, the spec path and the worktree path. It works test-first and
  commits, and does not push or write to GitHub.
- Read every diff before merging it, and run the full tests after each merge.
- When the lane's tickets are in: try the features in the demo build through tmux, run the `code-review`
  skill at medium on the lane, and do one fix round with Sonnet subagents.
- Merge the lane into `next` and push. Close its tickets with a comment naming the merge commit. Update
  #17, ROADMAP, DECISIONS, CHANGELOG and this file, and add to "Try this".
- Pushing `next`, `lane/*`, `t/*` and the session's own branch is allowed. So is commenting on, closing and
  updating issues in this repo.
- Never without asking first: merge or push to `main`, open a pull request, push to `upstream`, tag,
  release, run a GitHub Actions workflow, change the daemon repo, run `make qa-live`.
- Decide technical questions yourself. If a choice changes what the user sees and the spec does not cover it,
  take the simplest option and mark it "(orchestrator)" in DECISIONS. If a ticket fails twice, leave it out,
  say why on its issue, and go on with what does not depend on it.
- Skip #4. Leave #16, #18 and #19 open until the user has tried the fixes.
- At the end: a short summary of what is done, what is not and why, what was decided for the user, and what
  to try. Then stop.

## Known leftovers

- The "Auto-add on" notice scrolls in the closed and side layouts. "Clear the filter to select" is cut off in
  the 30-column panel.
- An album added to the pinned playlist goes in one unbatched call.
- With more than 500 playlists the `+` picker still checks each one, 8 at a time.
- The queue view's context is not refreshed when only the context changes during a connection gap.
- List status text such as "Failed to load library" is not in the error colour, and the list loading spinner
  is not themed.
- `docs/index.html` lists three themes: update it at release. `docs/assets/screens/recent.png` is out of date
  (`vhs` was not available).
- A daemon stopped from outside with SIGTERM is not restarted, and the app's timer runs on. A crash is handled.
- After a daemon crash nothing is loaded, but `p` still starts the timer.
- A new autoplay station can repeat songs of the last one.
- Real images were checked in kitty 0.32.2 only. Ghostty, kitty 0.45 (Ubuntu 26.04) and the crash screen
  over an image were not.
- `ui.art_file` has no settings row.

## Try this (user)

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
10. Album art: `,`, then `l` on Cassette style until it says `art`. Play songs from different albums. In
    your usual terminal the cover is made of blocks. Quit and look for anything left on the screen.
11. The same in kitty and in Ghostty: the cover is a sharp picture. In each, resize the window, press
    `P`, `?`, `,` and `Q`, skip tracks and quit. Ghostty has never been tried. "Cover images" set to
    `blocks` turns the picture off. Inside tmux you get blocks.
12. Your own art: put `art_file: cd` under `ui:` in `config.yml` and restart, then the same with the
    path of a `.png` and of a text file. With a wrong path you get one notice and the record.
13. Reconnect: with the `art` style on, suspend the laptop during a song and wake it. The cover should
    match the song.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
