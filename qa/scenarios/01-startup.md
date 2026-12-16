# Startup and first frame

## Goal
The app opens to a usable idle player with no errors.

## Setup
`start` (default theme, 120x40).

## Steps
1. `snap first-frame`
2. `wait 4`
3. `snap after-4s`
4. `alive`

## Checks
- C1: first-frame has `crazyspotify: terminal music player`.
- C2: first-frame has `CRAZYSPOTIFY C-60`.
- C3: first-frame has `READY`.
- C4: first-frame has the footer `? toggle help`, `ctrl+c quit` and `P cycle panel`.
- C5: after-4s lacks `panic`, `error` and `missing required config` (any case).
- C6: `alive` reports ALIVE after step 3.
- C7: first-frame lacks the library panel (`PL - TR - AL - AR - RE`).

## Rubric
1. The idle screen is centred and the cassette art is intact (no broken borders) (first-frame).
2. The footer is readable and does not overlap other content (first-frame).
3. Nothing flickers or changes between the two frames except time-driven art (first-frame, after-4s).
