# Filter text input

## Goal
`f` filters the current list as you type, and feature keys do not fire while typing.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 3`. Lyrics are on in the demo.

## Steps
1. `keys P`
2. `snap list`
3. `keys f`
4. `text aQLyz+`
5. `snap typed-keys`
6. `keys Escape`
7. `snap after-escape`
8. `keys f`
9. `text north`
10. `snap filtered`
11. `keys Escape`

## Checks
- C1: typed-keys has `Filter: aQLyz+`.
- C2: typed-keys lacks the queue overlay (`enter jump  x remove  esc close`).
- C3: typed-keys lacks the picker (`Add to playlist`).
- C4: typed-keys lacks any toast `Queued:`, `Removed` or `Added`.
- C5: typed-keys still shows lyric text under the cassette (`y` did not toggle lyrics off).
- C6: after-escape lacks `Filter:` and lists tracks again.
- C7: filtered has `Filter: north` and `North of the Kitchen`, and lacks `Chalk Lines`.

## Rubric
1. The filter field is visibly active while typing (typed-keys).
2. Filtered results update immediately and look consistent with the unfiltered list (list, filtered).
