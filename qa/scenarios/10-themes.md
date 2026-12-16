# Themes

## Goal
The Settings menu switches themes live, and `--theme` starts in one.

## Setup
`start` in the default theme. Play the first track: `keys P Enter Enter`, `wait 3`.

## Steps
1. `snap default`
2. `keys ,`
3. `snap theme-1`
4. `keys l`
5. `snap theme-2`
6. `keys l`
7. `snap theme-3`
8. `keys Escape`
9. `wait 1`
10. `snap closed`
11. `stop`, then `start --theme gruvbox`
12. `snap gruvbox-start`

## Checks
- C1: theme-1, theme-2 and theme-3 show `Theme` with different values among `default`, `gruvbox` and `mono` (three distinct values in total).
- C2: closed has no `Settings` text and `timer closed` prints a time (the title scrolls, so do not match on it).
- C3: gruvbox-start has `crazyspotify: terminal music player` and lacks `error` (any case).
- C4: gruvbox-start shows the same frame structure as default (title bar, cassette, footer). Plain text cannot show colour: do not judge colour.

## Rubric
1. The three themes look distinct from each other in the screens given (theme-1, theme-2, theme-3). The judge sees plain text only, so judge by glyph or marker differences, and say when a difference cannot be seen.
2. The settings menu keeps its layout when the theme changes (theme-2, theme-3).
