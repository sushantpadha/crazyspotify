# Shared by qa/drive.sh, scripts/qa.sh and scripts/qa-live-login.sh. Source it; needs $root.
# Everything the live suite touches lives in $live (.qa-live/, gitignored).
live="$root/.qa-live"
live_cfg="$live/xdg/config/crazyspotify"
live_port=4041

# live_env CMD...: run CMD with the test folder as config, state, cache and runtime dir.
live_env() {
  env -u CRAZYSPOTIFY_STATE_DIR XDG_CONFIG_HOME="$live/xdg/config" XDG_STATE_HOME="$live/xdg/state" \
    XDG_CACHE_HOME="$live/xdg/cache" XDG_RUNTIME_DIR="$live/run" \
    QA_REAL_RUNTIME_DIR="${QA_REAL_RUNTIME_DIR:-${XDG_RUNTIME_DIR:-/run/user/$(id -u)}}" \
    "$@"
}

# live_gen_config: write the test config.yml when missing. Reads only auth.client_id from the
# maintainer's own config.
live_gen_config() {
  [ -f "$live_cfg/config.yml" ] && return 0
  local src="${XDG_CONFIG_HOME:-$HOME/.config}/crazyspotify/config.yml" id="" backend=alsa
  if [ -f "$src" ]; then
    id=$(awk '/^auth:/{a=1;next} /^[^ #]/{a=0} a && $1=="client_id:"{print $2; exit}' "$src" | tr -d "\"'")
  fi
  case "$id" in your_spotify_app_client_id) id="" ;; esac
  if [ -z "$id" ]; then
    [ -r /dev/tty ] || { echo "no auth.client_id in $src and no terminal to ask" >&2; return 1; }
    printf 'Spotify client ID for the test setup: ' >/dev/tty
    read -r id </dev/tty
    [ -n "$id" ] || { echo "no client ID given" >&2; return 1; }
  fi
  pactl info >/dev/null 2>&1 && backend=pulseaudio
  mkdir -p "$live_cfg/librespot" "$live/xdg/state" "$live/xdg/cache" "$live/run" "$live/bin"
  chmod 700 "$live/run"
  cat > "$live_cfg/config.yml" <<YML
log_level: INFO
auth:
  client_id: $id
  token-store:
    backend: file
librespot:
  port: $live_port
  daemon:
    cmd:
      - $root/qa/live/daemon.sh
    log_level: info
    audio_backend: $backend
visualizer:
  enabled: false
lyrics:
  enabled: false
YML
  echo "wrote $live_cfg/config.yml"
}

# live_daemon_src: $DAEMON_SRC, else ../go-librespot next to the main checkout (also from a worktree).
live_daemon_src() {
  [ -n "${DAEMON_SRC:-}" ] && { echo "$DAEMON_SRC"; return; }
  local common; common=$(git -C "$root" rev-parse --path-format=absolute --git-common-dir)
  echo "$(dirname "$common")/../go-librespot"
}

# live_build: build the daemon and the app into $live/bin.
live_build() {
  local src; src=$(live_daemon_src)
  mkdir -p "$live/bin"
  echo "building daemon from $src"
  "$root/scripts/release/build-librespot-daemon.sh" --source-dir "$src" --output "$live/bin/crazyspotify-librespot"
  echo "building app"
  (cd "$root" && go build -o "$live/bin/crazyspotify" ./cmd/crazyspotify/main.go)
}

# live_confirm: y/N on the terminal. QA_LIVE_YES=1 skips it.
live_confirm() {
  [ "${QA_LIVE_YES:-}" = 1 ] && return 0
  (: </dev/tty >/dev/tty) 2>/dev/null || { echo "no terminal for the y/N prompt and QA_LIVE_YES is not 1: aborting" >&2; return 1; }
  local a
  printf '%s\nThis plays audio on your Spotify account and shows up on your other devices. Continue? [y/N] ' "$1" >/dev/tty
  read -r a </dev/tty || return 1
  case "$a" in y|Y|yes) return 0 ;; *) echo "aborted" >&2; return 1 ;; esac
}

# live_logged_in: both logins exist. The daemon keeps its login in librespot/state.json.
live_logged_in() {
  [ -s "$live_cfg/token.json" ] && grep -q '"username":"[^"]' "$live_cfg/librespot/state.json" 2>/dev/null
}
