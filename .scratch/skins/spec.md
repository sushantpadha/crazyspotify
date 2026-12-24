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

## Where skins are stored

- Default: `~/.config/crazyspotify/skins/` (under `$XDG_CONFIG_HOME` when it is set).
- `skins.dir` in `config.yml`, or `SKINS_DIR` in the environment, names another directory. `~` is expanded;
  a relative path is refused with a notice and the default is used. *(orchestrator)*
- The directory is created on the first save or import. Changing `skins.dir` moves nothing.
- The app says where it is: `crazyspotify skin list` prints the path first, and the note under Save as skin
  shows it. README and `docs/configuration.md` name the default and the setting.
- Built-in skins are compiled in and have no file.

In this repo, development must not touch the user's own install:

- `make run` sets `SKINS_DIR` to `.skins/` in the project, which is gitignored.
- `go test`, `make demo` and `make qa` use temporary config and state directories already. They also clear an
  inherited `SKINS_DIR`, and a test guards that.
- `make run` still uses the real `config.yml` and state, because it needs the login. Applying a skin there
  changes the user's settings, so agents try skins only in tests and the demo build.

## File

`<name>.yml` in that directory. The file name is the skin's name: lower-case letters, digits,
`-` and `_`, up to 32 characters. Typed names are lower-cased and spaces become `-`. *(orchestrator)*

```yaml
skin: 1                # format version
theme:
  name: gruvbox
  colors: {accent: "#8ec07c"}
ui:
  cassette: art
  art_file: vinyl      # a built-in piece, or a file name in the skins directory
art:                   # own art, instead of ui.art_file
  type: png            # png, jpg, txt or ans
  data: <base64>
visualizer: {enabled: true, color: gradient}
lyrics: {layout: wrap, max_lines: 0}
```

- Skins come from strangers. The loader takes only the keys above, only from a regular file of at most
  4 MB, and checks art with the existing `core/art` limits.
- `ui.art_file` may name a file that lies in the skins directory, without any `/`. Anything else is skipped.
- A key left out keeps the user's current value. A bad value is skipped with a notice.
- Exceptions, so that the old look does not leak into the new one: *(orchestrator)*
  - `theme.name` without `theme.colors` clears the colour overrides.
  - `ui.cassette` (any style) without art clears `ui.art_file`. The old value stays in `your look`. *(orchestrator)*
- A missing, non-integer or newer `skin:` version is refused with a message. *(orchestrator)*
- Skipped items and error texts carry no control characters. *(orchestrator)*
- A skin may turn on the `art` style, which downloads covers from Spotify.

## Symlinks

For building a skin by hand. Both may be symlinks to files anywhere:

- the skin file itself, for example into a dotfiles repo;
- the art file that `ui.art_file` names in the skins directory.

Rules:

- Links are followed when the skin is read. The target must still be a regular file within the limits. A broken
  link gives a notice; broken art shows the record.
- `skin export` of a skin with linked files warns on stderr that links break on another computer. It packs the
  art as it is now, so the exported file works but no longer follows the link. If the art can't be read, the
  export fails and writes nothing. *(orchestrator)*
- `skin list` marks these skins `(linked)`.
- Replacing a linked skin file with Save as skin or an import replaces the link and leaves its target alone.
  `skin remove` removes only the link. *(orchestrator)*
- `skin import` skips an art file name with a notice, since the file did not come along.

## Applying

- Picking a skin writes its keys to `config.yml` in one atomic write and applies them live. The skin has no
  further hold on the settings.
- Packed or linked art is applied as `ui.art_file: skin:<name>`, read through the skin. Saving a look that uses it
  packs the art again. *(orchestrator)*
- State file `skins.json` (`core/state`) holds the applied skin's name, `your look`, a snapshot of the full look
  right after the skin was applied or adopted, and which `theme.colors` a skin wrote. Parsed skin files are
  cached by path, mtime, size and inode. *(orchestrator)*

## Settings menu

- **Skin** is the first row. `h`/`l` step through the built-in skins, the user's skins by name, then
  `your look`. Skins are listed again each time the menu opens, so an import shows up.
- `your look` is the last look that was not a saved skin. It is stored when the user steps off it and
  survives a restart. The newest one wins.
- After a change to any look setting, also with `v`, the row shows `<name> (changed)`: the full look, keys the
  skin leaves out included, differs from the snapshot. If the applied skin's file is gone, or no skin is applied
  and the look is not the default look, the row shows `your look`. A fresh install shows `default`. *(orchestrator)*
- **Save as skin** asks for a name. An existing name asks before replacing. Built-in names are refused.
  With the art cassette it packs the art, and unreadable art is an error. With another cassette it keeps only
  packed art of a `skin:` reference (dropped if unreadable), so saving `foo` over itself keeps its picture; a
  plain path is not packed, as the user can't see that picture. A bare file name from `config.yml` is read as
  the app reads it, from the working directory. The saved look is then adopted: nothing is written except
  `ui.art_file: skin:<name>` for packed art, and colours the user wrote stay theirs. *(orchestrator)*
- Changing the Theme row drops colour overrides that came from a skin; otherwise the new theme would be
  hidden under them. Overrides the user wrote by hand stay. The state records which colours a skin wrote, and the record travels with `your look`. *(orchestrator)*
- "Reset all to defaults" also clears `theme.colors` and `ui.art_file`. The old look stays available as
  `your look`, unless it was a clean skin or the default, so a second reset keeps the first. *(orchestrator)*

## Commands

None of them needs a client ID or the daemon.

| Command | Does |
|---|---|
| `crazyspotify skin list` | The skins directory, then built-in and own skins, with the applied one marked. |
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
| S01 | `core/skins`: `skins.dir`, symlinks, repo setup, format, checks, list, save, apply, `your look`, "changed" | #49 |
| S02 | `crazyspotify skin` commands | S01 |
| S03 | Menu rows, `skin:<name>` art, Theme and Reset rules | S01 |
| S04 | Built-in skins, `green-screen` theme, `block` art | S01 |
| S05 | README, configuration docs, website, changelog, `qa/` scenario, screenshots | S02, S03, S04 |

S02, S03 and S04 can run in parallel.
