# Track ends into the queued track

## Goal
A queued track plays when the current track ends on its own.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track` from baseline. This scenario needs shuffle and repeat off: if shuffle is on, `keys s`; if repeat is not off, press `r` (off, context, track) until both repeat fields are false; `wait 1`. If anything changed, play row 1 again with `keys BSpace`, `wait 2`, `keys Enter`, `wait 4`, `keys Enter`, `wait 5`. The last step restores shuffle and repeat to the noted values.

## Steps
1. `keys P`, `keys Down Down Down`, `keys a`, `wait 2`, `snap queued-toast`, `daemon queue queue-before`
2. `daemon status status-before`
3. `burst C-f 2` repeatedly (each call moves the track about 10 s), taking `daemon status status-seek-N` between calls, until the position is within 20000 ms of `track.duration`. Stop as soon as it is. At most 40 calls.
4. `snap near-end`, `daemon status status-near-end`
5. `wait 25`, `snap after-end`, `daemon status status-after-end`
6. Restore shuffle and repeat to the values noted from baseline (`keys s` or `keys r` as needed), then `daemon status end-status`.

## Checks
- C1: queue-before has a track with `provider` `queue`; call its `uri` Q.
- C2: status-near-end has `track.uri` equal to status-before, and its position is within 20000 ms of its duration.
- C3: status-after-end has `track.uri` equal to Q.
- C4: after-end shows the `track.name` of status-after-end when that name is non-empty.
- C5: status-after-end has `paused` false.
- C6: end-status was saved and is not `NO ANSWER`.

## Rubric
1. The transition to the next track shows no stale title or timer (near-end, after-end).
2. The timer restarts near zero on the new track (after-end).
3. The near-end screen shows the track nearly finished (near-end).
