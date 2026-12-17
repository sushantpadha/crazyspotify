---
name: release-pages
description: After a release, pitch its changes on the GitHub Pages site and add its section to the changelog page.
disable-model-invocation: true
---

# Release pages

Turns one version's `CHANGELOG.md` section into site updates. The site is `docs/index.html`,
and GitHub Pages serves it from `docs/` on `main`. Run it after the GitHub Release for the
version exists, so the release links resolve. The argument is the version, such as `v0.2.0`.
Without one, use `crazyspotify_version` in `packaging/release-manifest.yaml`.

## 1. Read the release

Read the version's `CHANGELOG.md` section, then `git log <previous origin tag>..v<version>`
for anything the changelog compresses. List tags with `git ls-remote --tags origin`. The local
tags `v0.2.0` to `v0.6.1` belong to upstream and point at the wrong commits. Read the current
`docs/index.html` to see what the site already pitches.

Done when every changelog entry is in your notes with the code it touches.

## 2. Pitch triage

Give every changelog entry one tier:

- **Shot.** A user would try it after seeing it, and it changes what the screen shows. It gets
  a screenshot in `#tour` and a 1-2 line caption.
- **Line.** Worth knowing, but a picture adds nothing. Config keys, key bindings and behaviour
  changes land here. It gets 1-2 lines in a `#features` card or a tour caption, with the key or
  config snippet that turns it on.
- **Fix.** Bug fixes.
- **Dev.** Changes for developers, such as the daemon test suite, QA scenarios, CI and build
  tooling.
- **Log.** Internals, size and speed changes. They go on the changelog page only.

A fix earns Line only when users hit the old bug often. A version with no Shot is normal.

Ask the user, once for Fix and once for Dev, whether `index.html` mentions that group in a
collapsed `<details>` section or omits it. Collapsed is the default. A collapsed section is a
few short lines that name the changes and link to the version's section on the changelog page.
Both groups always go on the changelog page.

Some entries are large or unclear. A feature spans several behaviours, or the code doesn't show
who uses it, how they reach it, or what the screen shows. Grill the user on each such entry with
the `mattpocock-skills:grilling` skill before you tier it.

Show the user a table with the entry, tier, one-line pitch and place on the page. Then stop. The
user decides what gets marketed. Apply their edits to the table before step 3.

Done when the user has approved the table.

## 3. Screenshots

Shots come from the demo build through VHS. The demo build uses invented data and needs no
account. `docs/vhs/screens.tape` writes `docs/assets/screens/*.png`, and `make demo-assets`
reruns all tapes. Before the first render, write a 3-line spec per shot. It names the terminal
size from `docs/vhs/lib/common.tape`, the keys that reach the state, and what must be visible.

Add each shot as a `Screenshot` block in `screens.tape`, with a short `Sleep` after it. When the
demo data can't show the feature, add the data in `cmd/crazyspotify-demo/` and tell the user,
because that commit is no longer docs-only. Config-driven features such as lyrics layout and
visualizer colour may need a config the tape sets up. Read `docs/vhs/lib/launch.tape` first.

Run `make demo-assets`, then Read every new or changed PNG. Done when each PNG shows its spec
and `git diff --stat docs/assets` lists only the shots you meant to change.

## 4. Edit the site

- `docs/index.html`. Shots go in `#tour` as a `.shot` block that copies the markup of the
  existing ones. Lines go in a `#features` card or an existing caption. Update `#keys` for new
  bindings. Add the collapsed Fix and Dev sections the user chose in step 2. Keep the page's
  lowercase `h2`s and its voice.
- `docs/changelog.html`. One page, newest version first, with one `<section id="v0.2.0">` per
  version so `changelog.html#v0.2.0` links to it. Each section has its date, a link to
  `https://github.com/sushantpadha/crazyspotify/releases/tag/v<version>`, and the
  `CHANGELOG.md` entries. Copy the head, nav and stylesheet from `index.html`. If the file
  doesn't exist, create it with every version in `CHANGELOG.md`. Link it from the `index.html`
  nav.

Write the prose with the `big-human-docs` skill, then apply `~/.agents/skills/unslop/SKILL.md`.
The house style is plain and dry, with no jokes.

## 5. Check claims

Check every key, config name and value on the page against the code in
`ui/v1/common/keys.go`, `ui/v1/mediacenter/workspace.go` and `core/utils`. The first README
draft had three wrong keys. Check that every `<img src>` and `href` in both pages exists.

Done when every claim has a file:line behind it and no link is broken.

## 6. Hand over

Commit on `main`. Keep the commit to docs paths so `scripts/ship.sh --docs` accepts it. Give the
user the commit, the table from step 2 and the PNGs to look at. Then stop. The user publishes
with `scripts/ship.sh --docs`.
