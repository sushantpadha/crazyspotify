# Themes

## Goal
The Settings menu switches themes live, and `--theme` starts in one.

## Setup
`start` in the default theme. Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `snap default`
2. `keys ,`
3. `keys l`
4. `snap theme-2`
5. `keys l`
6. `snap theme-3`
7. `keys Escape`
8. `wait 1`
9. `snap closed`
10. `stop`, then `start --theme gruvbox`
11. `snap gruvbox-start`

## Checks
- C1: default, theme-2 and theme-3 show `Theme` with different values among `default`, `gruvbox` and `mono` (three distinct values in total).
- C2: closed has no `Settings` text and still has `Paper Compass`.
- C3: gruvbox-start has `crazyspotify: terminal music player` and lacks `error` (any case).
- C4: the text of default and gruvbox-start is the same layout (plain text cannot show colour: do not judge colour here).

## Rubric
1. The three themes look distinct from each other in the screens given (default, theme-2, theme-3). The judge sees plain text only, so judge by glyph or marker differences, and say when a difference cannot be seen.
2. The settings menu keeps its layout when the theme changes (theme-2, theme-3).
