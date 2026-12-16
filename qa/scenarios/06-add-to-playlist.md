# Add to playlist

## Goal
`+` opens a playlist picker, `enter` adds the playing track.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `keys +`
2. `snap picker`
3. `keys Down Down`
4. `snap picker-cursor`
5. `keys Enter`
6. `wait 1`
7. `snap after-add`
8. `keys Escape`
9. `snap closed`

## Checks
- C1: picker has `Add to playlist` and the hint `enter add  esc close`.
- C2: picker lists `Late Night Compile`, `Rainy Window Focus` and `Road Trip Cassettes`.
- C3: picker marks the playlists that already hold the track with `✓` (at least one).
- C4: after-add has a toast, or the picker closed, or the third row now shows `✓`.
- C5: closed lacks `Add to playlist`.

## Rubric
1. The picker is a clear modal: title, filter, list, hint (picker).
2. The cursor row and the already-added marks are distinguishable (picker-cursor).
3. The result of adding is visible without opening the playlist (after-add).
