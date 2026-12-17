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
if live_logged_in; then echo "login complete: make qa-live is ready"; else echo "login incomplete: run make qa-live-login again" >&2; exit 1; fi
