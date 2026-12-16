# Lyrics, layout and max lines

## Goal
Lyrics toggle with `y`, and Settings changes `Lyrics layout` (truncate, wrap, wide) and `Lyrics lines` live.

## Setup
`start`. Play the first track: `keys P Enter Enter`, `wait 4`.

## Steps
1. `snap on-default`
2. `keys y`
3. `snap off`
4. `keys y`
5. `wait 2`
6. `snap on-again`
7. `keys ,`
8. `snap settings`
9. `keys Down Down l`
10. `snap layout-wrap`
11. `keys Escape`
12. `wait 2`
13. `snap wrap`
14. `keys , Down Down l`
15. `snap layout-wide`
16. `keys Escape`
17. `wait 2`
18. `snap wide`
19. `keys , Down Down l`
20. `snap layout-truncate`
21. `keys Down l l`
22. `snap lines-2`
23. `keys Escape`
24. `wait 2`
25. `snap two-lines`

## Checks
- C1: on-default has at least one lyric line, for example `hold the line while the morning loads` or another demo verse. Demo verses are lowercase.
- C2: off lacks all demo verses.
- C3: on-again has a lyric line again.
- C4: settings has `Lyrics layout`, `Lyrics lines (0 = all)` and `‹ truncate ›`.
- C5: layout-wrap has `‹ wrap ›`; layout-wide has `‹ wide ›`; layout-truncate has `‹ truncate ›`.
- C6: wrap shows a blank row between consecutive lyric rows; on-again shows none.
- C7: wide still shows the same verse text as on-again, with no clipping. The demo verses are shorter than the player, so wide cannot be told from truncate by width here; do not fail this check for that.
- C8: lines-2 has `Lyrics lines (0 = all)   ‹ 2 ›` (spacing may vary).
- C9: two-lines shows exactly 2 lyric rows.

## Rubric
1. Lyric text is centred under the cassette and the current line is distinguishable (on-default).
2. Wrap spacing reads as intentional, with no clipped words (wrap).
3. Wide uses the terminal width without colliding with the visualizer (wide).
4. The Settings menu shows the changed option as selected and its new value (layout-wrap, lines-2).
