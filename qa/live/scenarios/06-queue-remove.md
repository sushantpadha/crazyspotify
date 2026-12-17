# Remove a queued track

## Goal
`x` in the queue overlay removes one of two queued tracks, and the daemon's queue agrees.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track` from baseline. This scenario needs shuffle and repeat off: if shuffle is on, `keys s`; if repeat is not off, press `r` (off, context, track) until both repeat fields are false; `wait 1`. If anything changed, play row 1 again with `keys BSpace`, `wait 2`, `keys Enter`, `wait 4`, `keys Enter`, `wait 5`. The last step restores shuffle and repeat to the noted values.

## Steps
1. `keys P`, `keys Down Down Down`, `keys a`, `wait 2`, `keys Down`, `keys a`, `wait 2`, `daemon queue queue-two`
2. `keys Q`, `wait 1`, `snap overlay-two`
3. `keys Down`, `snap overlay-cursor`
4. `keys x`, `wait 2`, `snap overlay-after-remove`, `daemon queue queue-after-remove`
5. `keys Escape`, `snap overlay-closed`
6. Restore shuffle and repeat to the values noted from baseline (`keys s` or `keys r` as needed), then `daemon status end-status`.

## Checks
- C1: queue-two has two tracks with `provider` `queue`; call their `uri`s Q1 (first) and Q2 (second).
- C2: overlay-two lists at least two queue rows, and overlay-cursor marks the second one with `>`.
- C3: queue-after-remove has exactly one track with `provider` `queue`, and it is Q1.
- C4: the "Queued" section of overlay-after-remove no longer shows the name of Q2 when that name is non-empty (Q2 may still appear under the context rows).
- C5: overlay-closed lacks `enter jump  x remove  esc close`.
- C6: end-status was saved and is not `NO ANSWER`.

## Rubric
1. The cursor row in the overlay is obvious (overlay-cursor).
2. The overlay updates right after the removal, with no stale row (overlay-after-remove).
3. The hint line in the overlay is legible (overlay-two).
