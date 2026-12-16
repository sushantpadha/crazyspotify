# Playlist editing keys

## Goal
`c` creates, `e` renames, `x` removes a song, `J`/`K` move a song, `D` deletes a playlist.

## Setup
`start`. Open the first playlist's tracks: `keys P Enter`. The cursor starts on `Paper Compass`.

## Steps
1. `snap tracks`
2. `keys J`
3. `snap moved-down`
4. `keys K`
5. `snap moved-up`
6. `keys x`
7. `snap removed`
8. `keys c`
9. `snap create-dialog`
10. `text Road Mix`
11. `keys Enter`
12. `wait 1`
13. `snap created`
14. `keys e`
15. `snap rename-dialog`
16. `keys Escape`
17. `keys BSpace`
18. `snap playlists`

## Checks
- C1: tracks has `Paper Compass` above `North of the Kitchen`.
- C2: moved-down has `North of the Kitchen` above `Paper Compass`.
- C3: moved-up has `Paper Compass` above `North of the Kitchen`.
- C4: removed has the toast `Removed Paper Compass` and its list no longer holds `Paper Compass` as a row.
- C5: create-dialog has `New playlist` and `enter create  esc cancel`.
- C6: created lacks `New playlist` (the dialog closed) and shows a toast or list change naming `Road Mix`.
- C7: rename-dialog has `Rename playlist` and `enter save  esc cancel`.
- C8: playlists has the `Playlists` list; `Road Mix` appears if the list refreshed.

## Rubric
1. Dialogs are modal, labelled and show the hint line (create-dialog, rename-dialog).
2. After a move, the cursor stays on the moved song (moved-down).
3. Each edit has visible feedback (removed, created).
