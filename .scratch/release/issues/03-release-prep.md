# R03: Release prep (.deb, install script, CHANGELOG)

Status: resolved
Branch: t/r03-release-prep
Blocked by: 01

## What to build

Supersedes `.scratch/shipping/issues/04-fork-release.md`.
- Delete upstream-only channels: `packaging/{homebrew,aur,rpm}`, their `scripts/release/*` helpers,
  macOS archive script, `docs/site/`, and workflows `build-rpm.yml`, `update-aur.yml`,
  `update-homebrew-tap.yml`, `deploy-site.yml`. Replace `release.yml` with a small tag-driven
  workflow (`v*`): check out the pinned daemon tag from the manifest, build both binaries on
  `ubuntu-24.04`, build the `.deb` (reuse `debian/` + `scripts/release/build-deb.sh` if it stays
  small, else plain `dpkg-buildpackage`/`dpkg-deb`), smoke test in `ubuntu:26.04` (`apt install ./*.deb`,
  `lazify version`, `lazify doctor --no-network` exits and its daemon check passes), then create
  the GitHub Release with the `.deb` and `install.sh`. Keep `test.yml` (renamed paths).
- `packaging/release-manifest.yaml`: version `0.1.0`, daemon repo `https://github.com/sushantpadha/go-librespot.git`,
  tag `v0.8.0-lazify.1`, commit `e11f7d9070eeaa45a2ccece22fba03f0937ee873`. Keep the validator; drop parts
  that only serve deleted channels.
- `debian/control`: `Recommends: cava`, runtime deps for the daemon's audio libs, Homepage `https://github.com/sushantpadha/lazify`.
- `install.sh` at repo root: POSIX sh, amd64 + Ubuntu check, fetch latest release `.deb` from
  `sushantpadha/lazify` via the GitHub API (or `releases/latest/download/lazify_amd64.deb` if the asset
  name is stable, preferred), `sudo apt install -y ./file.deb`, print next step (`lazify doctor`). Make the
  asset name stable in the workflow.
- `CHANGELOG.md` (Keep a Changelog style, `0.1.0` = everything the fork added over upstream v0.6.1:
  read `.scratch/ROADMAP.md`, `.scratch/*/spec.md` and `git log` for the list; user-facing wording,
  no invented features). LICENSE check: confirm license type and that the upstream copyright line stays;
  note result in ticket comments.
- `docs/distribution.md`: rewrite for the fork (tag plan: daemon tag first, then app `v0.1.0`; exact steps).
- Validate the workflow with `actionlint` if available (or `act` dry run); at least YAML-parse it.
  Build the `.deb` locally if `dpkg-buildpackage` is available and run the smoke test in `docker run ubuntu:26.04`
  (or 24.04 if 26.04 image is missing) if docker is available. Report what ran.
- Do not push tags, create releases or repos.

## Acceptance criteria

- [x] Local `.deb` builds and installs in a container (or reason it couldn't).
- [x] Workflow lint/parse clean.
- [x] `make build`, `go vet ./...`, `go test ./...` pass.

## Comments

- LICENSE: MIT, `Copyright (c) 2026 Kartikay Dubey` kept as the only line. Add a "Sushant Padha (lazify fork)" line if wanted (debian/copyright already has both).
- Local smoke (Docker not running): built the .deb with `scripts/release/build-deb.sh` against a clone of the local daemon at e11f7d9. `dpkg-deb -I`: Depends libasound2t64, libc6, libflac12t64, libmpg123-0t64, libogg0, libvorbis0a, libvorbisenc2; Recommends cava, wl-clipboard | xclip | xsel. `dpkg-deb -x` then `lazify version` printed 0.1.0 and the packaged daemon path; `lazify doctor --no-network` (temp HOME, file token store, dummy client id) passed everything except "Daemon binary", because the binary sits under the extract dir, not /usr/lib/lazify. Only the container job proves that check. Not tested: install on 26.04.
- Deviation: shlibs deps differ per Ubuntu release (libflac12t64 vs libflac14 etc.), so the workflow builds and smoke-tests one .deb per release (24.04, 26.04) in containers. Assets are `lazify_24.04_amd64.deb` and `lazify_26.04_amd64.deb`; install.sh picks by VERSION_ID. Doctor in the container uses a file token store and dummy client id, otherwise it fails on keyring and client id.
- Removed: packaging homebrew/aur/rpm, docs/site, six workflows, arch/macos/rpm/source-bundle/sha/render scripts and render_test.go, build-lazify.sh (unused; debian/rules builds the app). build-deb.sh and debian/rules now build straight from the checkout plus a daemon dir (no source bundle or vendoring). Removed stub `auth`/`play` commands from cli.
- actionlint clean on all workflows.
- Publish sequence:
  1. `cd ../go-librespot && git push origin lazyspotify-queue && git tag v0.8.0-lazify.1 e11f7d9070eeaa45a2ccece22fba03f0937ee873 && git push origin v0.8.0-lazify.1`
  2. App: merge lane/release to main, then `git tag v0.1.0 && git push origin main v0.1.0`. The Release workflow builds, smoke-tests and creates the release.
