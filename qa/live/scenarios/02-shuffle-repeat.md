# Shuffle and repeat

## Goal
`s` and `r` change the daemon's shuffle and repeat state, and toggling back restores it.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track`.

## Steps
1. `snap before`
2. `keys s`, `wait 2`, `snap shuffle-toggled`, `daemon status status-shuffle`
3. `keys s`, `wait 2`, `daemon status status-shuffle-back`
4. `keys r`, `wait 2`, `snap repeat-1`, `daemon status status-repeat-1`
5. `keys r`, `wait 2`, `snap repeat-2`, `daemon status status-repeat-2`
6. `keys r`, `wait 2`, `snap repeat-3`, `daemon status status-repeat-3`
7. `daemon status end-status`

## Checks
- C1: `shuffle_context` in status-shuffle is the opposite of baseline.
- C2: `shuffle_context` in status-shuffle-back equals baseline.
- C3: status-repeat-1 and status-repeat-2 differ in `repeat_context` or `repeat_track`.
- C4: across baseline and status-repeat-1 to 3, `repeat_context` true with `repeat_track` false and `repeat_context` false with `repeat_track` true each appear at least once (the cycle is off, context, track).
- C5: `repeat_context` and `repeat_track` in status-repeat-3 equal baseline (three presses are one full cycle).
- C6: the track `uri` in end-status equals the one in baseline (toggles do not change the track).
- C7: end-status was saved and is not `NO ANSWER`.

## Rubric
1. The shuffle state is visible on screen after the toggle (before, shuffle-toggled).
2. Each repeat state is distinguishable from the others (repeat-1, repeat-2, repeat-3).
3. The toggles do not disturb the title or timer display (before, repeat-3).
