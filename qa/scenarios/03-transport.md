# Play, pause, seek, volume, next and previous

## Goal
Transport keys change playback state and the screen shows it.

## Setup
`start`. Play the first playlist's first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `snap playing-a`
2. `wait 2`
3. `snap playing-b`
4. `keys space`
5. `wait 1`
6. `snap paused-a`
7. `wait 3`
8. `snap paused-b`
9. `keys space`
10. `wait 2`
11. `snap resumed`
12. `keys Right Right`
13. `snap after-seek`
14. `keys j`
15. `snap volume-down`
16. `keys k k`
17. `snap volume-up`
18. `keys n`
19. `wait 2`
20. `snap next`
21. `keys N`
22. `wait 2`
23. `snap previous`

## Checks
- C1: playing-a has `Paper Compass`.
- C2: `timer playing-b` is later than `timer playing-a` (elapsed time grows).
- C3: paused-a and paused-b show no advancing timer: either `timer` prints the same value for both or neither has a timer and both have `READY`.
- C4: `timer resumed` prints a time, and it is later than `timer playing-b`.
- C5: `timer after-seek` is at least 8 seconds later than `timer resumed` (two seeks of 5 s each, minus slack).
- C6: volume-down has `30%`.
- C7: volume-up has `70%`.
- C8: next has `North of the Kitchen`.
- C9: previous has `Paper Compass`, or its timer is under 00:03 (some players restart the current track first).

## Rubric
1. A paused state is distinguishable from idle and from a playing one at a glance (playing-b, paused-a).
2. The volume change is shown as a labelled value or bar, not silently (volume-down).
3. The title and timer update promptly on next/previous (next, previous).
