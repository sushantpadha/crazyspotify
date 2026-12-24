#!/usr/bin/env bash
# Build this checkout and run the real app: `make try`. Safe to run again; only what changed is
# rebuilt. The first run asks for sudo if audio libraries are missing.
#
# TRY_BUILD_ONLY=1 stops before starting the app.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source scripts/release/common.sh

if ! command -v go >/dev/null 2>&1; then
  echo "Go is missing. Run this, then try again:" >&2
  echo "  sudo snap install go --classic" >&2
  exit 1
fi
# Ubuntu's Go is older than go.mod asks for; this lets it fetch the right one.
export GOTOOLCHAIN=auto

daemon=target/crazyspotify-librespot
stamp="${daemon}.commit"
pin="$(daemon_commit)"

# An installed package made with the same daemon saves building it.
installed_daemon() {
  local version
  version="$(dpkg-query -W -f '${Version}' crazyspotify 2>/dev/null)" || return 1
  [[ "${version}" =~ ^"$(release_version)"([^0-9.]|$) ]] || return 1
  dpkg -L crazyspotify | grep -m1 '/crazyspotify-librespot$'
}

if [[ ! -x "${daemon}" || "$(cat "${stamp}" 2>/dev/null)" != "${pin}" ]]; then
  mkdir -p target
  rm -f "${stamp}"
  if found="$(installed_daemon)" && [[ -x "${found}" ]]; then
    echo "Using the daemon of the installed crazyspotify."
    install -m 755 "${found}" "${daemon}"
  else
    missing=()
    for pkg in libasound2-dev libogg-dev libvorbis-dev libflac-dev libmpg123-dev pkg-config gcc git; do
      dpkg -s "${pkg}" >/dev/null 2>&1 || missing+=("${pkg}")
    done
    if ((${#missing[@]})); then
      echo "Installing ${missing[*]}"
      sudo apt-get install -y "${missing[@]}"
    fi
    # A clone of its own, so ../go-librespot is never touched.
    src="${PWD}/target/go-librespot"
    [[ -e "${src}/.git" ]] || git clone "$(daemon_repo)" "${src}"
    git -C "${src}" cat-file -e "${pin}^{commit}" 2>/dev/null || git -C "${src}" fetch origin "${pin}"
    git -C "${src}" checkout --quiet --detach "${pin}"
    echo "Building the daemon. The first time takes a few minutes."
    scripts/release/build-librespot-daemon.sh --source-dir "${src}" --output "${PWD}/${daemon}"
  fi
  echo "${pin}" > "${stamp}"
fi

make build
[[ -z "${TRY_BUILD_ONLY:-}" ]] || exit 0

if (exec 3<>/dev/tcp/127.0.0.1/4040) 2>/dev/null; then
  echo "Port 4040 is in use, probably by another crazyspotify. Quit it, then try again." >&2
  exit 1
fi
exec ./target/crazyspotify
