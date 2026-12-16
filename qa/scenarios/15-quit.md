# Quit

## Goal
`ctrl+c` exits cleanly, from idle and while playing and with a modal open.

## Setup
`start`.

## Steps
1. `alive`
2. `keys P Enter Enter`, `wait 3`
3. `keys ,`
4. `snap settings-open`
5. `keys C-c`
6. `wait 2`
7. `alive`

## Checks
- C1: step 1 reports ALIVE.
- C2: settings-open has `Settings`.
- C3: step 7 reports EXITED (the process ended and the session closed).

## Rubric
1. Nothing odd is left on the screen at the moment before quitting (settings-open).
