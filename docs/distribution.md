# Distribution

crazyspotify ships as an Ubuntu `.deb` (24.04 and 26.04, amd64) on GitHub Releases.
The `.deb` bundles the app and a patched go-librespot daemon.

## What pins what

`packaging/release-manifest.yaml` holds the app version and the daemon pin
(`daemon_repo`, `daemon_tag`, `daemon_commit`). The release workflow checks that
the version you release is `v<crazyspotify_version>` and that `daemon_tag` in `daemon_repo` points
at `daemon_commit`.

## Files

- `.github/workflows/release.yml`: run by hand only. Builds a `.deb` per Ubuntu
  release in a container, installs it, runs `crazyspotify version` and
  `crazyspotify doctor --no-network`. With `publish=true` it then creates the tag and
  the GitHub Release.
- `.github/workflows/test.yml`: run by hand only (`gh workflow run test.yml`).
- `.github/workflows/pages.yml`: run by hand on `main` to publish the static site in `docs/`.
- `scripts/release/build-deb.sh <daemon-dir> [out-dir]`: builds the app and the
  daemon with `debian/` and writes `crazyspotify_amd64.deb`.
- `scripts/release/validate-manifest.sh`: checks the manifest.
- `install.sh`: downloads `crazyspotify_<VERSION_ID>_amd64.deb` from the latest release and
  runs `sudo apt install`. Release assets are `crazyspotify_24.04_amd64.deb` and
  `crazyspotify_26.04_amd64.deb` because library package names differ between the two.

## Publishing the website

GitHub Pages uses GitHub Actions as its publishing source. Pushing `main` updates the
repository. To publish the website, the maintainer runs **Deploy Pages** on `main` in
GitHub Actions or runs:

```sh
gh workflow run pages.yml -R sushantpadha/crazyspotify --ref main
```

The workflow uploads `docs/` as the site. Agents run it only when asked to deploy Pages.

## Publishing a release

The Release and Test workflows run only on `workflow_dispatch`. A release
happens only when the maintainer (Sushant) has explicitly said to release that version.
Agents prepare everything, then stop and ask; they never start the release workflow,
push a release tag or publish a release on their own.

v0.3.0 was published on 2026-12-24 from `3eef626` with daemon tag `v0.8.0-crazyspotify.3`.
For the next version (`vX.Y.Z` below):

1. Daemon, only if it changed. In `../go-librespot` (branch `lazyspotify-queue`), the remote
   `fork` is `sushantpadha/go-librespot`. `origin` there is upstream: never push to it.
   Tag the new commit `v<upstream version>-crazyspotify.N` (`v0.10.8-crazyspotify.1` for v0.3.1), push the tag to `fork`, and update
   `daemon_tag` and `daemon_commit` in the manifest.
2. App: bump the manifest, `debian/changelog` and `CHANGELOG.md` (see below), merge to
   `main` and push to `origin` (`sushantpadha/crazyspotify`).
3. Dry run: build and smoke-test without publishing.

   ```sh
   gh workflow run release.yml -R sushantpadha/crazyspotify --ref main -f version=vX.Y.Z -f publish=false
   gh run watch -R sushantpadha/crazyspotify
   ```

4. Release: the same with `publish=true`. The workflow creates tag `vX.Y.Z` on the built
   commit and the GitHub Release with both `.deb` files and `install.sh`.

`scripts/ship.sh` wraps steps 2-4 for the maintainer. With no argument it runs the checks and
the tests and reports what is unpushed, without pushing anything. `--docs` pushes docs-only
commits on `main`. Publish the website with **Deploy Pages** when you want it to go live.
`--release-dry` is step 3: the
release workflow with `publish=false`. `--release` is step 4: it asks for the version to be
typed, then runs the workflow with `publish=true`. Both watch the run they started. Agents never
run `--docs`, `--release-dry` or `--release`.

Local tags `v0.2.0` to `v0.6.1` come from `upstream` (lazyspotify's own releases) and
clash with the next crazyspotify version numbers. Check `git ls-remote --tags origin`,
not the local tag list, and fetch upstream with `--no-tags`.

## Building a .deb locally

Needs `debhelper`, `dpkg-dev`, `fakeroot` and the `-dev` packages for alsa, flac,
mpg123, ogg and vorbis, plus the Go version from `go.mod`.

```sh
git clone --branch v0.10.8-crazyspotify.1 https://github.com/sushantpadha/go-librespot.git ../daemon-src
scripts/release/build-deb.sh ../daemon-src dist
```

`dpkg-buildpackage` leaves `crazyspotify_*` files in the parent directory and
`debian/` build files in the tree. Run `fakeroot debian/rules clean` afterwards.

## Bumping the release

Edit `crazyspotify_version`, `daemon_tag` and `daemon_commit` in the manifest, add a
`debian/changelog` entry and a `CHANGELOG.md` section.
