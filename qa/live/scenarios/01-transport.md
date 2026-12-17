# Play, pause, seek, next and previous

## Goal
Transport keys change real playback, and the daemon reports each change.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track` from baseline. This scenario needs shuffle and repeat off: if shuffle is on, `keys s`; if repeat is not off, press `r` (off, context, track) until both repeat fields are false; `wait 1`. If anything changed, play row 1 again with `keys BSpace`, `wait 2`, `keys Enter`, `wait 4`, `keys Enter`, `wait 5`. The last step restores shuffle and repeat to the noted values.

## Steps
1. `snap playing`, `daemon status status-playing`
2. `wait 3`, `daemon status status-playing-later`
3. `keys space`, `wait 2`, `snap paused`, `daemon status status-paused`
4. `keys space`, `wait 3`, `snap resumed`, `daemon status status-resumed`
5. `keys C-f C-f`, `wait 1`, `snap after-seek`, `daemon status status-seeked`
6. `keys n`, `wait 5`, `snap next`, `daemon status status-next`
7. `keys N`, `wait 5`, `snap previous`, `daemon status status-previous`
8. Restore shuffle and repeat to the values noted from baseline (`keys s` or `keys r` as needed), then `daemon status end-status`.

## Checks
- C1: status-playing has `paused` false and a non-empty `track.name`; playing shows that name.
- C2: `track.position` in status-playing-later is larger than in status-playing.
- C3: status-paused has `paused` true, and `track.name` is unchanged from status-playing. The `paused` snapshot shows `‖`.
- C4: status-resumed has `paused` false and its `track.position` is larger than in status-paused.
- C5: `track.position` in status-seeked is at least 8000 ms larger than in status-resumed (two 5 s seeks, minus slack and the wait).
- C6: status-next has a `track.uri` different from status-playing, and next shows its `track.name`.
- C7: status-previous has the `track.uri` of status-playing, or the `track.uri` of status-next with a `track.position` under 8000 ms (`N` more than 3 s into a track restarts it).
- C8: end-status was saved and is not `NO ANSWER`.

## Rubric
1. Paused and playing are distinguishable at a glance (playing, paused).
2. The title and timer follow next and previous without a stale frame (next, previous).
3. The timer after the seek is plausible next to the one before it (resumed, after-seek).
