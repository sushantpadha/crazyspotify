#!/bin/sh
# Install the latest crazyspotify release (Ubuntu 24.04 or 26.04, amd64).
set -eu

repo=sushantpadha/crazyspotify

[ "$(uname -m)" = x86_64 ] || { echo "crazyspotify only ships amd64 packages" >&2; exit 1; }
[ -r /etc/os-release ] || { echo "cannot read /etc/os-release" >&2; exit 1; }
# shellcheck disable=SC1091
. /etc/os-release
# Ubuntu derivatives (Mint, Pop!_OS, ...) set UBUNTU_CODENAME to their Ubuntu base.
case "${UBUNTU_CODENAME:-${VERSION_CODENAME:-}}" in
  noble) VERSION_ID=24.04 ;;
  resolute) VERSION_ID=26.04 ;;
  *) echo "crazyspotify ships packages for Ubuntu 24.04 and 26.04 (and derivatives); this is ${PRETTY_NAME:-unknown}" >&2; exit 1 ;;
esac

deb="$(mktemp -d)/crazyspotify_${VERSION_ID}_amd64.deb"
curl -fL "https://github.com/$repo/releases/latest/download/crazyspotify_${VERSION_ID}_amd64.deb" -o "$deb"
sudo apt install -y "$deb"

echo
echo "Installed. Next: run 'crazyspotify doctor' to check your setup, then 'crazyspotify'."
