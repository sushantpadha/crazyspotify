# Skins (#43)

A skin is a whole look in one file. It can be saved, shared, imported and switched in the app.
Settled with the user on 2026-12-24. Points marked *(orchestrator)* were not asked.

Build only after Session B comments on #43 that #49 is settled.

## What a skin holds

| In the skin | Personal, never in a skin |
|---|---|
| `theme.name`, `theme.colors.*` | `ui.panel_width` |
| `ui.cassette`, own art | `ui.art_mode` |
| `visualizer.enabled`, `visualizer.color` | `visualizer.fps` |
| `lyrics.layout`, `lyrics.max_lines` | `lyrics.enabled` (sends data to lrclib.net) |

## File

`~/.config/crazyspotify/skins/<name>.yml`. The file name is the skin's name: lower-case letters, digits,
`-` and `_`, up to 32 characters. Typed names are lower-cased and spaces become `-`. *(orchestrator)*

```yaml
skin: 1                # format version
theme:
  name: gruvbox
  colors: {accent: "#8ec07c"}
ui:
  cassette: art
  art_file: vinyl      # built-in pieces only, never a path
art:                   # own art, instead of ui.art_file
  type: png            # png, jpg, txt or ans
  data: <base64>
visualizer: {enabled: true, color: gradient}
lyrics: {layout: wrap, max_lines: 0}
```

- Skins come from strangers. The loader takes only the keys above, only from a regular file of at most
  4 MB, and checks art with the existing `core/art` limits. A path in `ui.art_file` is skipped.
- A key left out keeps the user's current value. A bad value is skipped with a notice.
- Exceptions, so that the old look does not leak into the new one: *(orchestrator)*
  - `theme.name` without `theme.colors` clears the colour overrides.
  - `ui.cassette: art` without art clears `ui.art_file`, so covers show.
- A newer format version is refused with a message.
- A skin may turn on the `art` style, which downloads covers from Spotify.

## Applying

- Picking a skin writes its keys to `config.yml` in one atomic write and applies them live. The skin has no
  further hold on the settings.
- Packed art is applied as `ui.art_file: skin:<name>`, read from the skin file. Saving a look that uses it
  packs the art again. *(orchestrator)*
- State file `skins.json` (`core/state`) holds the applied skin's name and `your look`.

## Settings menu

- **Skin** is the first row. `h`/`l` step through the built-in skins, the user's skins by name, then
  `your look`. Skins are listed again each time the menu opens, so an import shows up.
- `your look` is the last look that was not a saved skin. It is stored when the user steps off it and
  survives a restart. The newest one wins.
- After a change to any look setting, also with `v`, the row shows `<name> (changed)`. A look that no skin
  set shows as `your look`, or `default` if it equals that skin.
- **Save as skin** asks for a name. An existing name asks before replacing. Built-in names are refused.
- Changing the Theme row drops colour overrides that came from a skin; otherwise the new theme would be
  hidden under them. Overrides the user wrote by hand stay. *(orchestrator)*
- "Reset all to defaults" also clears `theme.colors` and `ui.art_file`. The old look stays available as
  `your look`. *(orchestrator)*

## Commands

None of them needs a client ID or the daemon.

| Command | Does |
|---|---|
| `crazyspotify skin list` | Built-in and own skins, with the applied one marked. |
| `crazyspotify skin import <file>` | Checks the file, names what it skipped, writes a clean copy to the skins directory. |
| `crazyspotify skin export <name>` | Writes `<name>.yml` to the current directory. Works for built-in skins. |
| `crazyspotify skin remove <name>` | Deletes the skin without asking. Built-in skins are refused. If its art is in use, the record shows instead. |

Import and export ask before replacing a file, and exit with an error when there is no terminal to ask on.
Importing from a URL is out.

## Built-in skins

| Skin | Theme | Cassette | Visualizer | Lyrics |
|---|---|---|---|---|
| `default` | `default` | `classic` | `solid` | `truncate` |
| `grassland` | `overworld` | `art`, new built-in piece `block` | `height` | `wrap` |
| `pastel` | `catppuccin` | `art`, built-in `vinyl` (a still picture) | `gradient` | `wrap` |
| `phosphor` | new theme `green-screen` | `minimal` | `solid` | `truncate` |

- `default` stays active unless the user picks another. It matches `DefaultConfig()`, and a test keeps it so.
- `block` is our own 24x24 pixel drawing of a grass-topped block with a cassette window, in fixed colours.
  Nothing is copied from the game.
- `green-screen` is green on black and paints its background. Colour overrides cannot set a background, so
  `phosphor` needs a theme of its own. It passes the existing contrast tests. *(orchestrator)*
- The user looks at all four in a terminal before release.

## Tickets

Lane `lane/skins`, label `feature:skins`. Each ships tests.

| Ticket | What | Blocked by |
|---|---|---|
| S01 | `core/skins`: format, checks, list, save, apply, `your look`, "changed" | #49 |
| S02 | `crazyspotify skin` commands | S01 |
| S03 | Menu rows, `skin:<name>` art, Theme and Reset rules | S01 |
| S04 | Built-in skins, `green-screen` theme, `block` art | S01 |
| S05 | README, configuration docs, website, changelog, `qa/` scenario, screenshots | S02, S03, S04 |

S02, S03 and S04 can run in parallel.
