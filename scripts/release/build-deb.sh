#!/usr/bin/env bash
# Build dist/crazyspotify_amd64.deb from this checkout and a daemon checkout.
# Usage: build-deb.sh <daemon-src-dir> [output-dir]
set -euo pipefail

source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/common.sh"

daemon_src="$(cd "${1:?usage: build-deb.sh <daemon-src-dir> [output-dir]}" && pwd)"
out="${2:-${REPO_ROOT}/dist}"
mkdir -p "${out}"
out="$(cd "${out}" && pwd)"

cd "${REPO_ROOT}"
export DAEMON_SRC="${daemon_src}"
export DAEMON_VERSION="$(default_daemon_version)"
export SOURCE_COMMIT="${SOURCE_COMMIT:-$(git rev-parse HEAD 2>/dev/null || echo unknown)}"

# -d: the Go toolchain comes from setup-go, not the golang-any package.
dpkg-buildpackage -us -uc -b -d

# dpkg-buildpackage writes next to the repo; collect under a stable name.
cp "../crazyspotify_$(release_version)-1_amd64.deb" "${out}/crazyspotify_amd64.deb"
