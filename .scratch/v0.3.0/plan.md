# v0.3.0 issues: plan

Planning only, no product code changed. Checked against `0d0c162`; build and tests pass there.
"Proven" means a throwaway test or run showed it. The two feature plans are in
`.scratch/played-queue/plan.md` and `.scratch/graphics/plan.md`.

## Order

1. **N1** playing context is lost with the real daemon (new, shipped in v0.2.0). The playlist feature needs it.
2. **#16** timer falls behind.
3. **#13** cache race.
4. **N2** filter uses an old copy of the playlist after an edit (new). Do it before #9, same code.
5. **#9** move a song across pages.
6. **#14** paging past 500 and 100.
7. **#15** errors in mono. Do it with the theme work in the graphics plan.
8. **#4** upstream PRs. Not agent-ready: whether to contact the maintainer first is the user's call.

N1, #16, #13 and N2 touch different files and can run in parallel. #9 waits for N2. #14 and #9
both touch `ui/v1/app/edit.go`, so run them one after the other.

## N1 (#18) Playing context is lost with the real daemon (new bug)

- Cause (proven from the daemon source): `metadata` carries `ApiTrack`, which has no `context_uri`.
  The app reads the context only from `metadata`. The fake daemon and the demo add the field, so
  tests pass.
- Effect (code trace, not seen live): Recent's Contexts view stays empty, resume loads the track
  without its playlist, and the queue header does not name the playlist.
- Fix: ticket P01 in the played-queue plan. Read the context from `will_play`. Make the fake daemon
  and demo send the real shape.
- Check on a real setup: play from a playlist for 30 s, then open `R` and switch to Contexts.

## #16 Timer behind the daemon

- Cause of the symptom (proven): `TickFastMsg` adds a fixed 180 ms (`ui/v1/app/update.go:122`)
  and nothing resynchronises. Freezing the demo for 8 s left the timer 8 s behind for good. In 30 s
  of normal running it did not drift. The daemon's `/status` position uses the wall clock.
- This matches the report: a steady gap, not a growing one. What stalled the app for 23 s in that
  run is unknown. A wrong `m.playing` for 23 s would look the same.
- Effect: lyrics use the same position, so they lag too. History and resume use elapsed time and
  are not affected.
- Fix: in `advancePlayback`, add the time since the last fast tick from `m.clock()`, not 180. Reset
  that anchor when playback starts, on metadata and on seek.
- Second step: on websocket reconnect, read `/status` once to correct position and playing state,
  since events sent during the gap are lost.
- Tests: `useFakeClock`; a 23 s gap between ticks advances 23 s; no advance while paused; no jump
  after resume; clamp at the duration; a seek re-anchors.
- Then one `make qa-live S=02` run (ask first). Keep the issue open until it passes.

## #13 Cache refresh rewrites a dropped page

- Proven for both `Invalidate` and `Clear`: a page dropped while a refetch is running is on disk
  again when the refetch lands.
- The first fetch of a missing page has the same race (`get` in `core/cache/cache.go`). Cover both.
- Fix: a package-level generation per kind, plus one for `Clear`. Read it before the fetch. Compare
  and write under the same lock that `Invalidate` and `Clear` take. If it changed, drop the page and
  do not send `Refreshed`.
- `revalidate` itself calls `Invalidate(Playlists)` on a snapshot change and then writes. That write
  must still happen, so it needs the new generation.
- `crazyspotify cache clear` runs in another process and is not covered. Accept and document.
- Tests: hold the fake Web API handler open, drop, release, assert nothing on disk; same for a
  first fetch; `TestChangedSnapshotDropsPlaylistPages` still passes.

## N2 (#19) Filter uses an old copy after an edit (new bug)

- `medialist` keeps every page in `fullSrc` once a filter has loaded them, and nothing clears it.
- Proven: open and close the filter, remove a song with `x`, filter again. The removed song is still
  listed, and other rows have the old position (5 instead of 4). After `J`, the moved song also has
  its old position.
- Effect: `x` on such a row sends a wrong position. The daemon should refuse it with a 409; with
  the same song twice in a playlist it could match the wrong copy. Not tested that far.
- Fix: clear `fullSrc` on a `Refresh` load and in `MoveSelected`. `MoveSelected` must also update
  `m.items`, which `ClearFilter` restores.
- Tests: the two cases above. The fake daemon's `/resolver/tracks` ignores `limit` and `offset`, so
  give it real paging first. #9 needs that too.

## #9 Move a song across page edges

Decisions are in the issue. The current behaviour is confirmed: `J` on row 10 of 15 sends nothing.

- `MoveSelected` stays page-local. When it fails at an edge and a neighbour page exists, `edit.go`
  requests that page and holds the move.
- When the page arrives: show it, replace its first row (last row for `K`) with the moved song, set
  the positions, select it, then queue the move. The displaced song belongs to the page left behind,
  which is refetched when next opened.
- Wait for `moves` to be idle before the page load, or the page can predate a queued move.
- One held move at a time. Ignore `J`/`K` while it loads. Drop it if the user leaves the list.
- `refetchSongs` finds the row by track ID, so a playlist holding the song twice can select the
  wrong copy. Match ID and position.
- Tests: both edges, failed load, filter on, first and last page, `J` then `K` across the edge,
  duplicate song.

## #14 Paging limits

- The 500 cap is in three places, not one: `playlist.go` (picker), `workspace.go` `lookup` (pin) and
  `edit.go` `loadLib`. Proven: with 600 playlists, renaming or pinning your own playlist number 551
  says "Can't edit".
- The daemon rejects a limit above 500, so page by offset.
- Fix: one helper that loops until all playlists are listed, used by all three. The picker then
  still checks every playlist for the track, eight at a time; check only visible rows if that is slow.
- Pinned column: load the next 100 when the cursor nears the end. A reload after an edit must fetch
  as many rows as were loaded, or the cursor jumps.
- Split into two tickets: playlists (a wrong refusal, do first) and pinned tracks.

## #15 Errors in mono

- `theme.Error` is used in three places: the crash title, the fatal error title and the auth paste
  error. The first two are already bold, and so are titles, so bold does not set errors apart.
  Use reverse video.
- Failed actions ("Move song: ...") go through `showNotice` and have no error style in any theme.
  Suggested scope: style those too.
- Fix: `theme.ErrorStyle()`, reverse in mono, unchanged elsewhere. Update the ANSI goldens.

## #4 Upstream PRs

- Post the proposal to the maintainer before building nine branches.
- N1 and #16 may also affect upstream. Small standalone fixes are a good first PR.

## Questions for the user

1. #15: should failed-action messages also look like errors, in every theme? (Recommended: yes.)
2. #4: contact the lazyspotify maintainer before any PR work? (Recommended: yes, one issue.)
3. File N1 and N2 as GitHub issues? (Recommended: yes.)
