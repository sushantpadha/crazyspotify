# Recent tab

## Goal
The Recent tab lists recent tracks, and `R` switches to recent playlists, then to every play.

## Setup
`start`. The demo seeds a listening history.

## Steps
1. `keys P`
2. `keys Tab Tab Tab Tab`
3. `snap recent-tracks`
4. `keys R`
5. `snap recent-contexts`
6. `keys R`
7. `snap recent-played`
8. `keys R`
9. `snap recent-tracks-again`

## Checks
- C1: recent-tracks has `Recent tracks`.
- C2: recent-tracks has `North of the Kitchen` and an age such as `47m ago`.
- C3: recent-contexts has `Recent contexts` and `Late Night Compile`.
- C4: recent-contexts lacks `North of the Kitchen`.
- C5: recent-played has `Played` and `~ Blue Hour Bakery`.
- C6: recent-tracks-again has `Recent tracks`.

## Rubric
1. The tab strip shows which tab is active (recent-tracks).
2. Each row shows name, artist and a relative time that is readable (recent-tracks).
3. The three Recent modes are visibly different lists (recent-tracks, recent-contexts, recent-played).
