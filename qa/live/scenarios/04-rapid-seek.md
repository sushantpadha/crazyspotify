# Rapid seek near the end after a queue jump

## Goal
Many seeks in a row near a track's end, right after a queue jump, do not hang the daemon.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track` from baseline. This scenario needs shuffle and repeat off: if shuffle is on, `keys s`; if repeat is not off, press `r` (off, context, track) until both repeat fields are false; `wait 1`. If anything changed, play row 1 again with `keys BSpace Enter Enter`, `wait 5`. The last step restores shuffle and repeat to the noted values.

## Steps
1. `keys P`, `keys Down Down Down`, `keys a`, `wait 2`, `daemon queue queue-after-add`
2. `keys Down Down Down`, `keys Enter`, `wait 5`, `snap after-jump`, `daemon status status-jump`
3. `keys Right`, `wait 1`, `snap seek-one`, `daemon status status-seek-one`
4. `text llllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll` (a burst of 74 seek presses, no wait)
5. `daemon status status-burst`
6. `wait 10`, `snap after-wait`, `daemon status status-after-wait`, `daemon queue queue-after-wait`
7. Restore shuffle and repeat to the values noted from baseline (`keys s` or `keys r` as needed), then `daemon status end-status`.

## Checks
- C1: `track.position` in status-seek-one is at least 3000 ms larger than in status-jump (one seek works; if not, the burst key is not a seek: mark C2 to C4 BLOCKED).
- C2: status-burst was saved within the 3 s limit (not `NO ANSWER`).
- C3: status-after-wait was saved and is not `NO ANSWER`, and either its `track.uri` differs from status-jump (the track ended and playback moved on) or `paused` is false with `track.position` still advancing.
- C4: queue-after-wait was saved and is not `NO ANSWER`.
- C5: after-wait shows a timer or a title, not an error or empty screen.
- C6: end-status was saved and is not `NO ANSWER`.

## Rubric
1. The UI stays responsive after the burst: the screen shows a coherent player (after-wait).
2. No error toast or garbled frame is left on screen (after-wait).
3. The timer position is believable next to the track length (seek-one, after-wait).
