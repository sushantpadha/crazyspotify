# Handoff

Read this first in a fresh session, then `CLAUDE.md`. `.scratch/ROADMAP.md` has the lane flow,
`.scratch/DECISIONS.md` has what the app does and why.

## Your role

You are the orchestrator. The user decides features and UX only. You own everything technical.

## State (2026-12-22)

- **v0.2.0 is released.** Checklist #8 is closed. Daemon tag `v0.8.0-crazyspotify.2` (`ddd5f02`).
- v0.1.0 daemon tag: `v0.8.0-crazyspotify.1` (`e11f7d9`).
- Per-lane specs were moved out of `.scratch/` (to the system trash). Git history has them.
- `make qa-live` runs `qa/live/scenarios/` against the real daemon. Ask the user before every run.
- No ticket worktrees are left.

## Next: v0.3.0

Everything is grilled, approved and filed. Tracking issue: #17. The user wants it all built by a
fresh orchestrator with Sonnet 5.6 subagents, without waiting for them between lanes.

- **Base branch**: `claude/gracious-fermi-kp6fqy` on `origin`. It is `main` plus the plans, `GLOSSARY.md`
  and the fixes for #13, #16, #18 and #19. The user has not tried those fixes yet, so the issues are open.
- **Integration branch**: `v0.3.0`, cut from the base branch. Each lane branches from it and merges
  back into it after its review. `main` waits for the user.
- **Lane order**: H, K, T, V. Tickets and blockers are in the roadmap.
- **Specs**: `.scratch/played-queue/spec.md` (wins over `plan.md` beside it), `.scratch/v0.3.0/plan.md`,
  `.scratch/graphics/plan.md`. The questions at the end of the plans were all answered with the
  recommended answer.
- **Waiting for the user**: #36, #37, trying the fixes, a `make qa-live S=02` run for #16 (ask first), and
  Ghostty for #35. #4 is parked: the user said to ignore it.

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
