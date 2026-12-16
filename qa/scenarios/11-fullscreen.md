# Full screen two-column view

## Goal
`P` cycles closed, side panel, full screen. `t` pins a playlist on the right.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `snap closed`
2. `keys P`
3. `snap side`
4. `keys P`
5. `snap full`
6. `keys Escape`
7. `keys BSpace`
8. `keys Down`
9. `keys t`
10. `snap pinned`
11. `keys P`
12. `snap cycled`

## Checks
- C1: closed lacks `PL - TR - AL - AR - RE`.
- C2: side has `PL - TR - AL - AR - RE` and the cassette frame `CRAZYSPOTIFY C-60`.
- C3: full has `PL - TR - AL - AR - RE` and `Pinned playlist`, and lacks `CRAZYSPOTIFY C-60` (the cassette is replaced by a one-line status).
- C4: full has a status line starting `▶` with the playing track and a `/` duration.
- C5: pinned has a right column titled with a playlist name instead of `Pinned playlist`.
- C6: pinned has the toast `Pinned `.
- C7: cycled leaves full screen (no `Pinned`-column title and the cassette is back) or closes the panel.

## Rubric
1. The two columns are aligned and borders are unbroken (full, pinned).
2. The right column's empty state explains how to pin (full).
3. The status line stays readable and does not overlap a column (full).
