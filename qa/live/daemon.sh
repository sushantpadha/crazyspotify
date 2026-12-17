#!/usr/bin/env bash
# Daemon wrapper for `make qa-live`. The app runs it as `daemon.sh --config_dir DIR` after writing
# DIR/config.yml. It renames the device and turns MPRIS off so the test daemon does not clash with
# the maintainer's running instance, restores the real runtime dir (pulseaudio needs it), then
# starts the daemon built into .qa-live/bin.
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)

dir=""
args=("$@")
for ((i = 0; i < ${#args[@]}; i++)); do
  [ "${args[i]}" = "--config_dir" ] && dir=${args[i + 1]:-}
done
[ -n "$dir" ] || { echo "daemon.sh: --config_dir missing" >&2; exit 2; }

cfg="$dir/config.yml"
sed -i -E 's/^device_name:.*/device_name: crazyspotify-qa/; s/^mpris_enabled:.*/mpris_enabled: false/' "$cfg"

if [ -n "${QA_REAL_RUNTIME_DIR:-}" ]; then export XDG_RUNTIME_DIR=$QA_REAL_RUNTIME_DIR; fi
exec "$root/.qa-live/bin/crazyspotify-librespot" "$@"
