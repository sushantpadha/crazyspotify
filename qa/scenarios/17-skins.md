# Skins

## Goal
The Skin row in the Settings menu steps through the built-in skins, shows `(changed)` after an edit, saves the look as a skin, and finds it again.

## Setup
`start`.

## Steps
1. `keys ,`
2. `snap skin-default`
3. `keys l`
4. `snap skin-grassland`
5. `keys l`
6. `snap skin-pastel`
7. `keys l`
8. `snap skin-phosphor`
9. `keys h h`
10. `keys Down`
11. `keys l`
12. `snap changed`
13. `burst Down 30`
14. `keys Up Enter`
15. `snap save-prompt`
16. `text mine`
17. `keys Enter`
18. `snap saved`
19. `burst Up 30`
20. `keys l`
21. `snap away`
22. `keys h`
23. `snap back`

## Checks
- C1: skin-default has a `Skin` row with `default`.
- C2: skin-grassland, skin-pastel and skin-phosphor show `Skin` with `grassland`, `pastel` and `phosphor`, one each.
- C3: changed has a `Skin` row with `grassland (changed)`.
- C4: save-prompt has `Save as skin` and `Name:`.
- C5: saved has a `Skin` row with `mine` and lacks `(changed)`.
- C6: away has a `Skin` row that does not say `mine`. back has a `Skin` row with `mine` and lacks `(changed)`.

## Rubric
1. The Skin row is easy to find as the first row and its value changes visibly with each `l` (skin-default to skin-phosphor).
2. `(changed)` reads as a note on the skin's name, not as part of the name (changed).
3. The name prompt and the confirmation after saving are short and clear (save-prompt, saved).
