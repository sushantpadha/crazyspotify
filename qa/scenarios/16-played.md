# Played view, runs and auto-add

## Goal
Keep a run of songs from Recent's Played view in a new playlist, then turn auto-add on and off.

## Setup
`start`. The demo seeds a listening history with a run of autoplayed songs, one of them twice.
Step 14 waits for half of a 150 s song.

## Steps
1. `keys P Tab Tab Tab Tab R R`
2. `snap played`
3. `keys Down m Down Down Down Down m`
4. `snap selected`
5. `keys Up Up Up x`
6. `snap dropped`
7. `keys + Up Enter`
8. `snap name-dialog`
9. `text Good Run`, `keys Enter`, `wait 1`, `snap added`
10. `keys Enter`, `wait 2`, `keys n`, `wait 1`, `snap autoplay` (the row under the cursor plays
    alone, then `n` starts autoplay)
11. `keys P Tab`, `snap playlists`
12. `keys P Up t`, `wait 1`, `snap pinned`
13. `keys A`, `snap auto-on`
14. `wait 82`, `snap auto-added`
15. `keys A`, `snap auto-off`
16. `keys A P`, `snap closed-on`

## Checks
- C1: played has `Played`, `~ Blue Hour Bakery` and `~ Bike Lane Boulevard`, and
  `North of the Kitchen` without a `~`.
- C2: selected has `Played, 5 selected`.
- C3: dropped has `Played, 4 selected` and the `Bike Lane Boulevard` row starts with `-`.
- C4: name-dialog has `New playlist` and `enter create  esc cancel`.
- C5: added has `Added 3 to Good Run`.
- C6: playlists has `Good Run` in the `Playlists` list.
- C7: pinned has the column title `Good Run`, listing `Tidepool Telephone`, `Blue Hour Bakery`,
  `First Frost Signal` in that order and no `Bike Lane Boulevard`.
- C8: auto-on has `● auto-add: Good Run` and `Auto-add on: Good Run`.
- C9: auto-added lists `Swallows Over Parking Lots` in the pinned column, below
  `First Frost Signal`.
- C10: auto-off has `Auto-add off` and lacks `● auto-add`.
- C11: closed-on has `● auto-add: Good Run` on the help line.

## Rubric
1. Autoplayed songs can be told apart from the rest (played).
2. Selected, dropped and unselected rows can be told apart without colour (selected, dropped).
3. The result of adding the run is clear (added, pinned).
4. It is clear whether auto-add is on and which playlist it adds to (auto-on, auto-off, closed-on).
