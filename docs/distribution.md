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
- `scripts/release/build-deb.sh <daemon-dir> [out-dir]`: builds the app and the
  daemon with `debian/` and writes `crazyspotify_amd64.deb`.
- `scripts/release/validate-manifest.sh`: checks the manifest.
- `install.sh`: downloads `crazyspotify_<VERSION_ID>_amd64.deb` from the latest release and
  runs `sudo apt install`. Release assets are `crazyspotify_24.04_amd64.deb` and
  `crazyspotify_26.04_amd64.deb` because library package names differ between the two.

## Publishing a release

Both workflows are manual only: nothing runs on push, pull request or tag. A release
happens only when the maintainer (Sushant) has explicitly said to release that version.
Agents prepare everything, then stop and ask; they never start the release workflow,
push a release tag or publish a release on their own.

1. Daemon first, in the go-librespot checkout (branch `lazyspotify-queue`). The remote
   `fork` is `sushantpadha/go-librespot`; `origin` there is upstream, never push to it.

   ```sh
   git tag v0.8.0-crazyspotify.1 e11f7d9070eeaa45a2ccece22fba03f0937ee873
   git push fork v0.8.0-crazyspotify.1
   ```

2. App: make sure the manifest, `debian/changelog` and `CHANGELOG.md` match the
   version, then merge to `main` and push it. The app lives in `sushantpadha/crazyspotify`
   (remote `crazyspotify`; the old `origin` is the lazyspotify fork).

3. Dry run: build and smoke-test without publishing.

   ```sh
   gh workflow run release.yml -R sushantpadha/crazyspotify --ref main -f version=v0.1.0 -f publish=false
   gh run watch -R sushantpadha/crazyspotify
   ```

4. Release: the same with `publish=true`. The workflow creates tag `v0.1.0` on the built
   commit and the GitHub Release with both `.deb` files and `install.sh`.

   ```sh
   gh workflow run release.yml -R sushantpadha/crazyspotify --ref main -f version=v0.1.0 -f publish=true
   ```

`.scratch/release/publish.sh` walks through these steps with a prompt before each one.

## Building a .deb locally

Needs `debhelper`, `dpkg-dev`, `fakeroot` and the `-dev` packages for alsa, flac,
mpg123, ogg and vorbis, plus the Go version from `go.mod`.

```sh
git clone --branch v0.8.0-crazyspotify.1 https://github.com/sushantpadha/go-librespot.git ../daemon-src
scripts/release/build-deb.sh ../daemon-src dist
```

`dpkg-buildpackage` leaves `crazyspotify_*` files in the parent directory and
`debian/` build files in the tree. Run `fakeroot debian/rules clean` afterwards.

## Bumping the release

Edit `crazyspotify_version`, `daemon_tag` and `daemon_commit` in the manifest, add a
`debian/changelog` entry and a `CHANGELOG.md` section.
