#!/bin/sh
# Install the latest crazyspotify release (Ubuntu 24.04 or 26.04, amd64).
set -eu

repo=sushantpadha/crazyspotify

[ "$(uname -m)" = x86_64 ] || { echo "crazyspotify only ships amd64 packages" >&2; exit 1; }
[ -r /etc/os-release ] || { echo "cannot read /etc/os-release" >&2; exit 1; }
# shellcheck disable=SC1091
. /etc/os-release
[ "${ID:-}" = ubuntu ] || { echo "crazyspotify only ships Ubuntu packages (this is ${ID:-unknown})" >&2; exit 1; }
case "$VERSION_ID" in
  24.04|26.04) ;;
  *) echo "unsupported Ubuntu $VERSION_ID (need 24.04 or 26.04)" >&2; exit 1 ;;
esac

deb="$(mktemp -d)/crazyspotify_${VERSION_ID}_amd64.deb"
curl -fL "https://github.com/$repo/releases/latest/download/crazyspotify_${VERSION_ID}_amd64.deb" -o "$deb"
sudo apt install -y "$deb"

echo
echo "Installed. Next: run 'crazyspotify doctor' to check your setup, then 'crazyspotify'."
