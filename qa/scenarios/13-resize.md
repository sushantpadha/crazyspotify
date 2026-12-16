# Resize to 80x24 and back

## Goal
The layout survives a small terminal and recovers.

## Setup
`start` (120x40). Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `snap large`
2. `resize 80 24`
3. `snap small`
4. `keys P`
5. `snap small-panel`
6. `keys P P`
7. `resize 120 40`
8. `snap large-again`
9. `alive`

## Checks
- C1: large has `CRAZYSPOTIFY C-60`.
- C2: small has `CRAZYSPOTIFY C-60` and no line longer than 80 columns.
- C3: small has at most 24 lines of content.
- C4: small-panel has `PL - TR - AL - AR - RE` or a list, with no line longer than 80 columns.
- C5: large-again has `CRAZYSPOTIFY C-60` and the footer `? toggle help`.
- C6: `alive` reports ALIVE.

## Rubric
1. At 80x24 the player is complete and nothing is cut at the edges, or the cut is graceful (small).
2. The panel at 80x24 is usable: rows are not wrapped or garbled (small-panel).
3. After returning to 120x40 the layout matches the first frame (large, large-again).
