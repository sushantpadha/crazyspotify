# Played list, save a run, auto-add: plan

Planning only. No product code changed.

## Decisions from grilling (2026-12-22). These replace the `H` overlay and conflicting text below

Terms are in `GLOSSARY.md`. Tested today: `+` on a Recent row adds to the pin in full screen and
opens the picker in the side panel; `x`, `J`, `K` do nothing in Recent.

- No new screen. `R` in Recent cycles Tracks, Contexts, **Played**: every play, newest first, repeats
  kept, autoplayed songs marked `~`. Tracks is unchanged.
- In Played, `m` starts a run at the cursor and moving extends it. `x` drops a song from the run.
  `+` adds the run, `esc` clears it. Recent only.
- A run may include songs that were not autoplayed. It is added in the order heard, oldest first.
- `+` goes to the pin in full screen, otherwise to the picker, as now. The picker gets a
  "New playlist" row.
- `A` turns auto-add on or off. It fills the pinned playlist, and opens the picker (which pins the
  choice) when nothing is pinned. Changing or removing the pin turns it off with a notice.
- Auto-add counts a song once half of it was heard, skips songs already in the playlist, and is off
  after a restart. Songs queued during autoplay count.
- "Remove last added" is dropped: `x` in the pinned column already removes a song.
- P01 (#18) is unchanged. P03 to P06 are rewritten as tickets after the last round.

## Recommendation

1. Fix context tracking first. The real daemon sends no `context_uri` in `metadata` events, so the
   app never knows what context is playing. Without the fix it cannot tell an autoplay song from a
   playlist song. The fix is app-only.
2. Add a Played overlay on `H`: the songs you listened to, oldest at the top. Move to the first song
   of a good chain, drop any you do not want with `x`, press `enter`, pick a playlist or make a new
   one. This covers the "good chain" case with no daemon change.
3. Build auto-add (`A`) last. The user asked for it, so it is in scope; it comes after saving a run
   because it reuses the same picker and add code (see "Collect then save, or add as you go").

Nothing here needs a new daemon tag.

## What "smart shuffle" is here

- `s` is plain shuffle. The daemon reorders the context's own tracks (`tracks/tracks.go`
  `ToggleShuffle`). No recommendations are mixed in.
- When a playlist or album runs out with repeat off, the daemon starts autoplay: it asks Spotify for
  a station seeded with up to 50 recent context tracks and plays it (`daemon/controls.go`
  `advanceTo`, `startAutoplay`). Skipping past the last track does the same.
- Autoplay is on in our app. `librespot/librespot_config.go` `makeLibrespotConfig` never writes
  `disable_autoplay`, and the daemon default is false.
- A track played on its own (Liked Songs, search results) has no replayable context, so autoplay
  follows it too.
- Spotify's Smart Shuffle (recommendations mixed into a playlist) is not available. The daemon does
  not advertise `supports_smart_shuffle_mode` (`daemon/player_state.go` capabilities). A
  `context_enhancement` mode sent by another client is stored and echoed (`setModes`) and changes no
  track list.

So the likely meaning of "leave smart shuffle running" is: shuffle on, playlist ends, autoplay keeps
going. See question 1.

## Exists and missing

| Need | Today | Where | Missing |
| --- | --- | --- | --- |
| Log of listened songs | yes, 30 s or half, 500 entries, on disk | `core/history/history.go:107` (`Tick`) | chronological accessor; `Tracks()` (`:173`) dedups |
| Skipped songs left out | yes, if skipped before the threshold | `history.go:123` | nothing |
| Know the playing context | **broken** in real use | `history.go:144`, `core/session/session.go:100`, `ui/v1/app/queue.go:331` | read it from `will_play` |
| Know a song came from autoplay | no | `history.go:144` drops non-replayable contexts | `Auto` flag on the entry |
| See past songs in order | no (Recent is deduped) | `ui/v1/app/recent.go:36` | Played overlay |
| Daemon history | `PrevTracks`, 32 context tracks, current context only, no API | `tracks/tracks.go` `PrevTracks` | not usable; app history is the source |
| Add one song to a playlist | yes, `+`, duplicate check | `ui/v1/app/playlist.go` | many songs, "new playlist" row |
| Create a playlist | yes, `c` | `ui/v1/app/edit.go:117` | create then fill |
| Add up to 50 URIs | yes | `POST /library/playlists/add_tracks`, `librespot/api_client_lane_c.go` | batching above 50 |
| Auto-add while playing | no | | all of it |
| Remove the last added song | daemon yes, client always sends a position | `librespot/models/requests.go:75` | optional `position` |

## Findings

### Proven (test or code trace)

1. The daemon's `metadata` event has no `context_uri`. `ApiEventDataMetadata` is `ApiTrack`
   (`daemon/api_server.go:360`), which has no such field. A throwaway test marshalling it in a copy
   of the daemon printed `album_cover_url` ... `uri` and no `context_uri`.
   The app reads context only from `metadata` (`librespot/models/responses.go:56`). So in real use:
   history entries have no context, Recent's Contexts view stays empty, `session.json` has no
   context (resume plays the track alone, then autoplay takes over), and the queue overlay says
   "Up next from context". Tests pass because the fake daemon and demo put `context_uri` in
   `metadata` (`cmd/crazyspotify-demo/sim.go:163`, `trackMeta` in `ui/v1/app/recent_test.go`).
2. The daemon sends `context_uri` on `will_play` (before every load, ahead of `metadata`, on one
   ordered writer per client: `daemon/controls.go` `loadCurrentTrack`, `api_server.go`
   `writeEvents`), and on `playing` and `paused`. The app ignores `will_play`.
3. A queued track keeps the current `context_uri` (the queue lives inside the context's list). Its
   provider is `queue`, which is visible in `/player/queue` only while it is still upcoming.
4. The `autoplay.is_autoplay` track flag is set only on pages present when the context is resolved
   (`spclient/context_resolver.go:113-120`). It is not a reliable per-track marker for later pages.
   The context URI prefix is.
5. When a station ends the daemon does not start another (`advanceTo` excludes `spotify:station:`).
   Repeat context or repeat track prevents autoplay from ever starting.
6. `N` moves back within the current context only. Once autoplay has started it cannot go back into
   the playlist.
7. History counts wall-clock playing time, not the displayed position, so the drift in #16 does not
   change what gets recorded (unless #16 turns out to be lost events).
8. POSTs with `retry5xx=false` are still retried on transport errors (`doWithRetry`,
   `librespot/api_client.go:283`). An `add_tracks` could apply twice on a dropped connection. The
   app gives up after 15 s while the daemon allows 30 s, so a "failed" add may still land.

### Assumed (not observed live)

- A resolved autoplay context has a `spotify:station:` URI. The daemon's own chaining guard relies
  on this. Check: let a playlist end, then `curl -s 127.0.0.1:4040/status | jq .context_uri`.
- A station is finite, and how long it is. If it is short, "leave it running" stops by itself.
- Autoplay resolves for a single-track context.
- Phones do not offer Smart Shuffle for our device.
- Tracks appended to the playing playlist do not join the current playback (the list was resolved
  at load).

## How to know a song was auto-played

`Auto` = the context in force when the song loaded starts with `spotify:station:`.

- App side: `librespot/web_socket.go` decodes `will_play`, remembers the last `context_uri` seen
  (from `will_play`, `playing`, `paused`) and fills an empty `ContextURI` on the next `metadata`.
  Use the last value seen, not a URI match, because Spotify can relink a track to another URI.
- Add `models.IsAutoplayContext` next to `IsReplayableContext`.
- `history.Entry` gets `Auto bool` (`json:"auto,omitempty"`). No data version change.
- A song you queue while a station plays counts as auto. You chose it, so it belongs in the run.

## Design

### (a) Played overlay (`H`)

- New overlay, not part of `Q` or Recent.
- Order: oldest at the top, newest at the bottom, cursor starts at the bottom.
- Content: the last 200 history entries (not deduped), plus the playing song as the last row even if
  it has not reached 30 s, marked `●`. Autoplay rows are marked `~`.
- A gap of more than 30 minutes between entries starts a new section header. It is a visual aid
  only; a run may cross it.
- Skipped songs (under 30 s and under half) never appear. A song skipped after 30 s appears and can
  be dropped with `x`.
- `x` drops a row from this view only. History is not edited. Reopening restores it.
- With `history.enabled` off, show "History is off (see settings)".
- Repeat track records each loop, and `N` records a replay. The view shows them; saving removes
  duplicates.
- History survives restarts, so yesterday's chain can still be saved.

### (b) Save a run

- `enter` on a row takes that row and everything below it, minus dropped rows. The note line shows
  the count. No range mode and no multi-select; the shared overlay needs no change.
- Then a picker of editable playlists (reuse `loadPlaylistsCmd`, filter on) with `+ New playlist`
  as the first row. No per-row ✓ marks: that would read every playlist once per 50 songs.
- New playlist: name prompt, `PlaylistCreate`, invalidate `cache.Playlists`, reload the Playlists
  panel, add.
- Existing playlist: `PlaylistContains` in chunks of 50. If some are present, ask
  "3 of 12 already there. Add the other 9? y/n". All present: "Already in <name>". Lookup failed:
  "Couldn't check <name>, add anyway? y/n".
- Dedup within the run, keeping the first occurrence. Append oldest first (`add_tracks` appends at
  the end).
- At most 500 songs (history size), so at most 10 batches of 50, sent one at a time, each with its
  own 30 s timeout. Stop at the first failure: "Added 50 of 120 to <name>". Saving again runs the
  contains check first, so only the missing songs are sent. This also covers a batch that failed in
  the app but landed at Spotify.
- No retry queue on disk. History already holds the songs.

### (c) Auto-add (`A`)

- `A` when off: picker of editable playlists, plus `+ New playlist`. Choosing one arms it.
- Indicator: the help line starts with `● auto-add: <name> (3)`. Zen mode hides the help line, so
  each add also shows the usual 3 s notice.
- What is added: songs with `Auto` true. Nothing from the armed moment's past.
- When: as the song ends or the next one starts, if at least half of it was listened to. A song
  skipped before halfway is never added. This is stricter than history's 30 s rule on purpose: an
  add is harder to take back than a log line. Quitting mid-song adds nothing.
- Needs `history.Tracker` to report listened time when a track is left, including when history
  recording is disabled.
- Duplicates: `PlaylistContains` before each add; skip silently if present.
- `A` when on: small overlay with "Stop" and "Remove last added: <song>". Removal uses
  `remove_track` without a position, which removes the first occurrence. That is the added one,
  because duplicates were never added.
- Failures: keep unsent URIs in memory and send them with the next add. 403 or 404: disarm and say
  "Can't add to <name>, auto-add off". Three failures in a row: notice. No blind resend without the
  contains check.
- Deleting or unfollowing the target in the app (`editDeletedMsg`) disarms.
- Restart: auto-add is off again. Nothing is stored, so it cannot keep filling a playlist days
  later unnoticed.
- Target is the playing playlist: its own songs are not auto (context is the playlist). After it
  ends, the station may return songs already in it; the contains check skips them.

### Collect then save, or add as you go

Collect then save (b) is better for the stated case. You know a chain was good after hearing it, one
request per 50 songs replaces two per song, you can drop songs first, and there is no undo, pending
list or feedback loop to build. History is on disk, so nothing is lost if the app closes.

Adding as you go only wins if the playlist must fill while you are away from the terminal, for
example to see it on a phone. The user asked for it, so it is designed above, but it goes last.

## Screens at 80x24

Played (`H`):

```
         +------------------------------------------------------------+
         | Played                                                     |
         |                                                            |
         | Yesterday                                                  |
         |       Night Drive — Kavu                                   |
         | Today                                                      |
         |       Intro — The Band                                     |
         |     ~ Slow Tide — Mira                                     |
         | >   ~ Paper Boats — Oren                                   |
         |     ~ Halogen — Vale                                       |
         |     ● Low Sun — Ines                                       |
         |                                                            |
         | 3 songs from here                                          |
         | enter save from here  x drop  esc close                    |
         +------------------------------------------------------------+
```

Save target:

```
         +------------------------------------------------------------+
         | Save 3 songs to                                            |
         | Filter: |                                                  |
         |                                                            |
         | >   + New playlist                                         |
         |       Chill                                                |
         |       Road Trip                                            |
         |                                                            |
         | enter choose  esc close                                    |
         +------------------------------------------------------------+
```

Name prompt and duplicate question:

```
         +------------------------------------------------------------+
         | New playlist                                               |
         | Name: Tuesday run|                                         |
         |                                                            |
         | enter create and add 3 songs  esc cancel                   |
         +------------------------------------------------------------+

         +------------------------------------------------------------+
         | Add to Chill                                               |
         |                                                            |
         | 1 of 3 already there. Add the other 2? y/n                 |
         +------------------------------------------------------------+
```

Auto-add armed (bottom line of the player screen) and the `A` overlay:

```
      ● auto-add: Chill (3) • ? toggle help • ctrl+c quit • P cycle panel

         +------------------------------------------------------------+
         | Auto-add to Chill                                          |
         |                                                            |
         | >     Stop                                                 |
         |       Remove last added: Halogen — Vale                    |
         |                                                            |
         | enter select  esc close                                    |
         +------------------------------------------------------------+
```

The indicator plus help line must be truncated at narrow widths, name first.

## Keys, help, README

- `H` and `A` are unbound in `ui/v1/common/keys.go` and `ui/v1/mediacenter/workspace.go`.
- Both work with the panel open or closed. They must not fire while a text input has focus (the
  `feature.key` hook already handles this; add a test).
- Add both to `FullHelp` (both branches), the README key table and "tour" section, and
  `DECISIONS.md`.

## Tickets

Branches `t/P0n-<slug>` off a `lane/played-queue`.

### P01 Learn the context from `will_play`

- Files: `librespot/models/responses.go`, `responses_adapters.go`, `librespot/web_socket.go`,
  `internal/testkit/fakedaemon` (emit `will_play`), `cmd/crazyspotify-demo/sim.go`, tests that put
  `context_uri` in `metadata`.
- Tests: `will_play` then `metadata` without context gives a history entry, a Recent context, a
  `session.json` context and a queue header. Station context then playlist context does not leak.
- Accept: with a metadata event shaped like the real daemon's, all four work. `make build`,
  `go test ./...`. One live check of the `/status` and station assumption (ask first).
- Blockers: none. Worth filing as a bug on its own: it affects v0.2.0.

### P02 Auto flag and chronological history

- Files: `core/history/history.go`, `history_test.go`, `librespot/models/requests.go`.
- Tests: station context sets `Auto` and stores no `ContextURI`; `Entries()` keeps repeats and
  order; old `history.json` loads.
- Blockers: P01.

### P03 Played overlay

- Files: new `ui/v1/app/played.go`, one line in `features.go`, `ui/v1/common/keys.go`, README.
- Tests: fake clock and `h.listen`; golden `played_overlay`; skipped song absent; playing song
  present; `x` drops; `H` ignored in filter and search inputs; history off.
- Accept: matches the mockup at 80x24.
- Blockers: P02.

### P04 Save a run to an existing playlist

- Files: new `core/playedrun` (dedup, chunking, progress; pure), `ui/v1/app/played.go`.
- Tests: request bodies at the fake daemon; order; 120 songs make 3 adds; second batch 500 gives
  "Added 50 of 120" and no third; re-save sends only the missing ones; duplicate question.
- Blockers: P03.

### P05 Save a run to a new playlist

- Files: `ui/v1/app/played.go`.
- Tests: create then add; create fails, nothing added; add fails after create names the playlist;
  playlists panel reloads.
- Blockers: P04.

### P06 Auto-add

- Files: new `core/autoadd` (state machine with injected clock), new `ui/v1/app/autoadd.go`,
  `features.go`, `view.go` (one call for the indicator), `keys.go`, `core/history` (listened time),
  `librespot/models/requests.go` and `api_client_lane_c.go` (optional `position`).
- Tests: added at track change after half; skipped before half not added; non-station not added;
  duplicate skipped; 403 disarms; delete of target disarms; remove last added sends no `position`;
  nothing armed after restart.
- Blockers: P05.

## Open issues

- #13 (refresh races invalidation): P05 creates a playlist and invalidates the Playlists cache, so it
  can hit this and show a list without the new playlist until the next refresh. Cosmetic. Not a
  blocker.
- #14 (paging): the save picker inherits the 500-playlist cap. The pinned column shows 100 tracks,
  so songs appended to a longer pinned playlist do not appear there. Say nothing new; fix in #14.
- #16 (timer drift): history and auto-add use elapsed playing time, not the displayed position, so
  they are unaffected. If #16 is caused by dropped events, a dropped `will_play` or `metadata` would
  mislabel or miss a song. Triage #16 with that in mind.

## Daemon changes

None required.

Optional, only if queued songs must be told apart from station songs during autoplay: add
`provider` (`context`, `queue`, `autoplay`) to the `will_play` event data, from
`p.state.player.Track.GetProvider()` in `loadCurrentTrack`, plus the api-spec entry. `queue` wins
over `autoplay` in `ContextTrackToProvidedTrack`. Because of finding 4, `context` would still need
the station prefix check. Also a candidate for later: put `context_uri` on `metadata` itself, which
would make P01's memory unnecessary.

## Rejected

- Past songs above the current one in `Q`: that list's row indexes drive `skip_to` and `remove`,
  and history rows would need different actions on the same keys.
- A session view in Recent: Recent dedupes, `enter` plays a row, and the panel is 22 to 37 columns.
- Using daemon `prev_tracks`: 32 tracks, one context, lost at restart, not exposed.
- Visual range selection or multi-select in the overlay: "from here to now" plus `x` does the job.
- A separate "start collecting" marker: history already records everything.
- Web API for playlist writes: quota.
- Persisting auto-add across restarts: risk of silent filling.

## Risks

- P01 rests on event order. It holds per client today; a websocket reconnect can lose a `will_play`,
  and the context then stays at the last value until the next event.
- Turning contexts on changes behaviour users have not seen: resume starts the playlist, not one
  track. That is the documented intent.
- If stations are short, the feature the user wants (long unattended run) is limited by autoplay
  itself. Chaining stations would be daemon work and is not planned here.
- A song over half listened but disliked is still auto-added; "Remove last added" or `x` in the
  playlist is the answer.

## Questions for the user

1. When you say smart shuffle, do you mean the songs that keep playing after your playlist ends?
   (Recommended: yes. Spotify's mixed-in Smart Shuffle is not available in this app.)
2. Build order: saving past songs first, auto-add second. Is that right? (Recommended: yes.)
3. In a saved run, should songs from your own playlist be included, or only the autoplay ones?
   (Recommended: include everything from the song you pick; drop with `x`.)
4. With auto-add on, should a song count once you have heard half of it?
   (Recommended: yes; skip before halfway and it is not added.)
5. Should auto-add stay on after you quit? (Recommended: no.)
6. Songs already in the target playlist: skip them? (Recommended: yes.)
