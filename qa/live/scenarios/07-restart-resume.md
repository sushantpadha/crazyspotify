# Restart and resume

## Goal
After quitting and starting again, the app shows the same track paused near the same position.

## Setup
`start`. Play row 1 of the first playlist: `keys P Enter`, `wait 4`, `keys Enter`, `wait 5`. `daemon status baseline`. Note `shuffle_context`, `repeat_context` and `repeat_track`.

## Steps
1. `keys C-f C-f`, `wait 1`, `keys space`, `wait 2`, `snap before-quit`, `daemon status status-before-quit`
2. `quit`
3. `start`, `wait 5`, `snap after-restart`, `daemon status status-after-restart`
4. `daemon queue queue-after-restart`
5. Restore shuffle and repeat to the values noted from baseline if status-after-restart differs from them, then `daemon status end-status`.

## Checks
- C1: status-before-quit has `paused` true.
- C2: `quit` printed that the app exited and the port closed.
- C3: after-restart shows the `track.name` of status-before-quit when that name is non-empty, and `‖` (paused).
- C4: `timer after-restart` is within 5 seconds of `timer before-quit`.
- C5: status-after-restart has the `track.uri` of status-before-quit and `paused` true, with `track.position` within 5000 ms of status-before-quit. If it answers `NO ANSWER` or the track differs, mark ISSUES and cite both files.
- C6: end-status was saved and is not `NO ANSWER`.

## Rubric
1. The restored screen looks like the one before quitting (before-quit, after-restart).
2. The paused marker is visible after the restart (after-restart).
3. No error toast or login prompt is on screen after the restart (after-restart).
