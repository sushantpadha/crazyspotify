# Search and play

## Goal
`/` searches the catalog, results can be browsed and a track plays.

## Setup
`start`.

## Steps
1. `keys P`
2. `keys /`
3. `text lantern`
4. `snap typing`
5. `keys Enter`
6. `wait 2`
7. `snap results`
8. `keys Tab`
9. `snap tracks-tab`
10. `keys Enter`
11. `wait 3`
12. `snap playing`

## Checks
- C1: typing has `Search: lantern`.
- C2: tracks-tab has `Credit in Candlelight` and `The Lantern Ledger`.
- C3: tracks-tab lacks `Paper Compass` (an unrelated track).
- C4: playing has a title bar naming the selected track (one of the Lantern Ledger tracks, for example `Credit in Candlelight`).
- C5: `timer playing` prints a time with a nonzero left value (the track is advancing).
- C6: playing has lyric text (lowercase line from the lyrics area under the cassette), because lyrics are on in the demo.

## Rubric
1. The search prompt shows what was typed and is clearly a text field (typing).
2. Result tabs make it clear which tab is active (results, tracks-tab).
3. The list rows are readable: name on one line, artist/album/duration below (tracks-tab).
4. After playing, the title and timer match the chosen track (playing).
