# Queue, then jump to a later row

## Goal
A queued track survives a jump to a later playlist row and plays next on the real daemon.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track` from baseline. This scenario needs shuffle and repeat off: if shuffle is on, `keys s`; if repeat is not off, press `r` (off, context, track) until both repeat fields are false; `wait 1`. If anything changed, play row 1 again with `keys BSpace`, `wait 2`, `keys Enter`, `wait 4`, `keys Enter`, `wait 5`. The last step restores shuffle and repeat to the noted values.

## Steps
1. `snap playing-row1`, `daemon status status-row1`
2. `keys P`, `keys Down Down Down`, `snap list-cursor`
3. `keys a`, `snap queued-toast`, `wait 2`, `daemon queue queue-after-add`
4. `keys Down Down Down`, `keys Enter`, `wait 5`, `snap after-jump`, `daemon status status-jump`, `daemon queue queue-after-jump`
5. `keys n`, `wait 5`, `snap after-next`, `daemon status status-next`
6. Restore shuffle and repeat to the values noted from baseline (`keys s` or `keys r` as needed), then `daemon status end-status`.

## Checks
- C1: queue-after-add has a track with `provider` `queue`; call its `uri` Q. queued-toast shows the same track name when that name is non-empty.
- C2: status-jump has a `track.uri` different from status-row1 and from Q.
- C3: queue-after-jump still lists Q with `provider` `queue`.
- C4: status-next has `track.uri` equal to Q.
- C5: after-next shows the `track.name` of status-next when that name is non-empty.
- C6: the daemon answered every `daemon` step (no `NO ANSWER`), end-status included.

## Rubric
1. The toast confirming the add is short and names the track (queued-toast).
2. After the jump the screen shows a new track without leftover frames (after-jump).
3. After next, the playing title is clearly the queued track (after-next).
