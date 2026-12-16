# Queue add, view and jump

## Goal
`a` queues the highlighted track, `Q` shows the queue and `enter` jumps to a row.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `keys P`
2. `keys Down Down Down`
3. `keys a`
4. `snap queued-toast`
5. `keys Q`
6. `snap queue-open`
7. `keys Down`
8. `snap queue-cursor`
9. `keys Enter`
10. `wait 2`
11. `snap after-jump`
12. `keys Q`
13. `keys Escape`
14. `snap queue-closed`

## Checks
- C1: queued-toast has `Queued: Last Bus to Elsewhere`.
- C2: queue-open has `Queue` and the hint `enter jump  x remove  esc close`.
- C3: queue-open lists `Last Bus to Elsewhere`.
- C4: queue-closed lacks `enter jump  x remove  esc close`.
- C5: queue-closed shows the track on the `>` row of queue-cursor as the playing title or status line, and not `Paper Compass`.
- C6: Observation, not pass/fail: say in Observations whether the queue overlay was still open in after-jump. Mark C6 PASS.

## Rubric
1. The queue overlay is legible and the cursor row is obvious (queue-open, queue-cursor).
2. The toast confirming the add is short and names the track (queued-toast).
3. Jumping lands on the expected track without visual glitches (after-jump).
