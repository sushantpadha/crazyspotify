# Help

## Goal
`?` shows every key and toggles off.

## Setup
`start`.

## Steps
1. `keys ?`
2. `snap help`
3. `keys ?`
4. `snap help-off`

## Checks
- C1: help has `toggle help`, `play pause`, `seek +`, `seek -`, `volume -`, `volume +`.
- C2: help has `next`, `previous`, `shuffle`, `repeat`, `like`, `add to playlist`, `queue`, `lyrics`, `visualizer`, `settings`, `output device`, `cycle panel`, `quit`.
- C3: help-off lacks `volume -` and `output device`.

## Rubric
1. The key list is in aligned columns and each key is next to its action (help).
2. The list reads as complete for a music player: transport, queue, likes, settings and quit (help).
