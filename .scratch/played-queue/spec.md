# Lane H: Played view, runs and auto-add

Grilled with the user on 2026-12-22 and approved. Terms are in `GLOSSARY.md`. `plan.md` holds the
research; where it differs, this file wins. Lines marked *(orchestrator)* were not put to the user.

## What the user gets

You leave music playing, hear a good run of songs, and add them to a playlist in a few keys. Or you
turn on auto-add and autoplayed songs land in the pinned playlist as you hear them.

## Already there: reuse it

- Recent tab (`ui/v1/app/recent.go`, `ui/v1/mediapanel`), `R` toggles its views, `f` filters it.
- `+` on a Recent row adds to the pin in full screen (`workspace.go`), else opens the picker
  (`playlist.go`). `x`, `J`, `K` do nothing in Recent.
- Pin, create, remove (`workspace.go`, `edit.go`). `core/history` logs plays.
- Playing context, stations included, reaches the app since #18.

No new screen and no daemon change.

## Played view

- `R` in Recent cycles Tracks, Contexts, Played. Tracks and Contexts do not change.
- Played lists every play, newest first, repeats kept. Autoplayed songs carry a `~` mark.
- A play is autoplayed when its context starts with `spotify:station:`. A song the user queued during
  autoplay counts too. Old history entries have no mark.
- `enter` plays the row, as in Tracks.
- Rows need a key of their own: the same track can appear several times, so cursor and run must not
  be matched by track URI. A new play arriving moves neither the cursor nor the run off its songs.

## Runs

- `m` starts a run at the cursor. Moving the cursor extends or shrinks it. `m` again fixes the end, so
  the cursor can move freely. A third `m` starts a new run. *(orchestrator)*
- `x` drops the row under the cursor from the run, or puts it back. Outside a run it does nothing.
- `+` adds the run. `esc` clears it. Leaving the view or closing the panel clears it.
- Rows in the run are visible without colour too (a marker), and the title shows "Played, 9 selected".
- With a filter on, `m` says "Clear the filter to select". Opening a filter clears the run.
  *(orchestrator)*
- Works in Recent's Played view only.

## Adding a run

- Target: the pin in full screen, otherwise the picker. Same rule as a single song.
- Order: oldest first. A song played twice in the run is added once, at its first play.
- Songs already in the playlist are skipped without asking: "Added 9 to X, 3 already there". All
  there: "All 12 already in X". `+` on a single song still asks, as today.
- `PlaylistContains` and `PlaylistAddTracks` take 1 to 50 URIs. Send batches one after another. Stop
  at the first failure: "Added 50 of 120 to X". Repeating `+` sends only what is missing, because it
  checks first.
- If the check fails, ask "Couldn't check X, add anyway?".
- The run stays selected until the add succeeds.
- `add_tracks` is still retried on transport errors, so it can apply twice. Stop that for this call.
- The picker does not look up ✓ marks for a run (one lookup per playlist per 50 songs).

## New playlist row

- The picker's first row is "+ New playlist", for a single song and for a run. It asks for a name,
  creates the playlist, then adds.
- If the add fails after the create: "Created X, but couldn't add the songs". Reload the Playlists tab.

## Auto-add

- `A` turns it on or off, with the panel open or closed. Notice when turned on: "Auto-add on: X.
  Earlier songs: R in Recent".
- Target: the pinned playlist. With no pin, `A` opens the picker, and the choice is pinned.
- A song is added when it is autoplayed and half of it has been heard (elapsed playing time, not
  position). Unknown length: 30 s. The song playing when it is turned on counts, with the time already
  heard. Earlier songs are not added.
- Already in the playlist: skip silently. Otherwise notice "Added <song> to X" and reload the pinned
  column.
- Changing, removing, deleting or unfollowing the pin turns it off with a notice. A rename does not.
- Off after a restart. Works when history recording is off.
- One add at a time. On failure keep the song and try again with the next one, checking first. 403 or
  404 turns it off: "Can't add to X, auto-add off". Three failures in a row: one notice.
  *(orchestrator)*
- Indicator while on: `● auto-add: X`, in the pinned column title in full screen and before the help
  line otherwise. It must fit 80x24; shorten the name first.

## Out of scope

Autoplay stopping by itself (needs a daemon change, waiting for the user to report it), runs in other
lists, auto-add after a restart, a separate auto-add playlist.
