# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-24)

- **v0.3.0 is released** from `3eef626`, with the daemon tag `v0.8.0-crazyspotify.3` (`1addeee`).
- `next` is ahead of `main` by post-release fixes (CHANGELOG "Unreleased") and docs. The website's new
  favicon shows once `main` has it.
- Merged branches were deleted, here and on `origin`. Local tags now match `origin`, and `upstream` is set
  to fetch no tags.
- Open issues: #47 autoplay repeats (needs a daemon tag and
  the manifest pin), #4 port back (parked), #51 maintenance and retro, #52 road to v0.3.1,
  #43 (skins), #53 and #54 are done and on `next`. #44, #45, #46 and #49 (error messages only) are on `next` and closed.
- The maintainer reports album art works (#50, closed).

- **Daemon**: `lazyspotify-queue` is at `1f434c8` on the fork. It holds upstream v0.10.8.1 and #47, and is
  not tagged. The app still pins `v0.8.0-crazyspotify.3`. `make qa-live` passed on it (all 7 scenarios).

- **v0.3.1 is prepared** on `lane/release-031`, not on `next`: version, daemon pin, changelogs. It predates skins
  (#43), which are on `next` now: merge `next` into it and add the skins entries from `CHANGELOG.md`
  "Unreleased" to its changelogs. The maintainer merges, tags and releases.

## Next steps

v0.3.1, tracked in #52. Headline features: Skins (#43) and the Minecraft-inspired themes with the new website
look (#53). The themes, their screenshots and the new icon (#54) are on `next`. Skins are
on `next` too. What is left: the release, by the maintainer.

Two orchestrator sessions will split the work, as marked in #52. The plan is in
`.agents/memory/local/handoffs/2026-12-24-v0.3.1-two-orchestrators.md`.

## Orchestrator rules

The user gave these for v0.3.0. They still apply.

- Each ticket goes to its own Sonnet 5.6 subagent (`model: sonnet`) in its own worktree on
  `t/<lane><NN>-<slug>`. It gets the issue text, the spec path and the worktree path. It works test-first and
  commits, and does not push or write to GitHub.
- Read every diff before merging it, and run the full tests after each merge.
- When the lane's tickets are in: try the features in the demo build through tmux, run the `code-review`
  skill at medium on the lane, and do one fix round with Sonnet subagents.
- Merge the lane into `next` and push. Close its tickets with a comment naming the merge commit. Update
  #52, ROADMAP, DECISIONS, CHANGELOG and this file, and add to "Try this".
- Pushing `next`, `lane/*`, `t/*` and the session's own branch is allowed. So is commenting on, closing and
  updating issues in this repo.
- Never without asking first: merge or push to `main`, open a pull request, push to `upstream`, tag,
  release, run a GitHub Actions workflow, change the daemon repo, run `make qa-live`.
- Decide technical questions yourself. If a choice changes what the user sees and the spec does not cover it,
  take the simplest option and mark it "(orchestrator)" in DECISIONS. If a ticket fails twice, leave it out,
  say why on its issue, and go on with what does not depend on it.
- Skip #4.
- At the end: a short summary of what is done, what is not and why, what was decided for the user, and what
  to try. Then stop.

## Known leftovers

Not worth a ticket yet.

- The "Auto-add on" notice scrolls in the closed and side layouts.
- With more than 500 playlists the `+` picker still checks each one, 8 at a time.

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

14. Skins: `,`, then `l` on the first row. Look at `grassland`, `pastel` and `phosphor` in your own
    terminal, in kitty too. Your own look comes back as `your look`. Change a setting, use "Save as skin",
    restart, and check that the row still names it.
15. `crazyspotify skin export <name>`, then import the file on another computer. Link a skin file from a
    dotfiles folder and check that `skin list` says `(linked)`.

## Loose ends the user owns

- Delete the retired GitHub fork `sushantpadha/lazyspotify` (needs
  `gh auth refresh -h github.com -s delete_repo`).
