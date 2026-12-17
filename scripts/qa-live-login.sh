#!/usr/bin/env bash
# One-time login for `make qa-live`: runs the real app on .qa-live/ in the foreground.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
. qa/live/env.sh

live_confirm "Test login: starts the real app and daemon on .qa-live/." || exit 1
live_gen_config
live_build

cat <<MSG

The app starts now. Complete both logins in it: the Spotify login (browser) and the player
(daemon) login. When the library shows, quit with ctrl+c.
MSG
live_env "$live/bin/crazyspotify" || true

echo
for f in "$live_cfg/token.json" "$live_cfg/librespot/credentials.json"; do
  if [ -s "$f" ]; then echo "ok:      $f"; else echo "MISSING: $f"; missing=1; fi
done
[ -z "${missing:-}" ] && echo "login complete: make qa-live is ready" || { echo "login incomplete: run make qa-live-login again" >&2; exit 1; }
