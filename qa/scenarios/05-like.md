# Like and unlike

## Goal
`L` toggles the like on the playing track and tells the user.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 3`. In the demo `Paper Compass` starts liked.

## Steps
1. `snap before`
2. `keys L`
3. `snap after-unlike`
4. `keys L`
5. `snap after-like`

## Checks
- C1: before has `Paper Compass ♥`.
- C2: after-unlike has `Removed Paper Compass from Liked Songs`.
- C3: after-unlike lacks `Paper Compass ♥`.
- C4: after-like has `Paper Compass ♥` or the toast `Added Paper Compass to Liked Songs` (the toast replaces the title line for a moment).
- C5: after-like has a toast naming `Paper Compass`.

## Rubric
1. The heart marker is easy to notice next to the title (before, after-like).
2. The toast wording is clear about what changed (after-unlike, after-like).
