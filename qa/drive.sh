#!/usr/bin/env bash
# Black-box driver for the demo UI, or with QA_LIVE=1 for the real app on .qa-live/ (make qa-live).
# Needs QA_RES (results dir of one scenario).
# Usage: qa/drive.sh start [--theme NAME] [COLSxROWS] | keys KEY... | burst KEY N | text STR | wait SECS
#        | snap NAME | has NAME STR | lacks NAME STR | timer NAME | resize COLS ROWS | alive | quit | stop
#        | daemon status|queue NAME   (live only: read-only GET on the test daemon, saves snapshots/NAME.json)
set -u
: "${QA_RES:?QA_RES not set}"
root=$(cd "$(dirname "$0")/.." && pwd)
id=$(printf %s "$QA_RES" | cksum | cut -d' ' -f1)
sock="qa-$id"; ses=ui
t() { tmux -L "$sock" "$@"; }
is_live=${QA_LIVE:-}
[ "$is_live" = 1 ] && . "$root/qa/live/env.sh"
snapfile() { printf '%s/snapshots/%s.txt' "$QA_RES" "$1"; }
port_bound() { (exec 3<>"/dev/tcp/127.0.0.1/$live_port") 2>/dev/null; }
cmd=${1:-}; [ $# -gt 0 ] && shift
case "$cmd" in
start)
  size=120x40; args=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --theme) [ "$is_live" = 1 ] && { echo "--theme is not supported in live mode" >&2; exit 2; }
        args+=(--theme "$2"); shift 2 ;;
      *x*) size=$1; shift ;;
      *) echo "bad arg $1" >&2; exit 2 ;;
    esac
  done
  mkdir -p "$QA_RES/snapshots"
  t kill-server 2>/dev/null || true
  if [ "$is_live" = 1 ]; then
    [ -x "$live/bin/crazyspotify" ] || { echo "no live build: run scripts/qa.sh --live" >&2; exit 1; }
    t new-session -d -s "$ses" -x "${size%x*}" -y "${size#*x}" \
      env -u CRAZYSPOTIFY_STATE_DIR XDG_CONFIG_HOME="$live/xdg/config" XDG_STATE_HOME="$live/xdg/state" \
        XDG_CACHE_HOME="$live/xdg/cache" XDG_RUNTIME_DIR="$live/run" \
        QA_REAL_RUNTIME_DIR="${QA_REAL_RUNTIME_DIR:-${XDG_RUNTIME_DIR:-/run/user/$(id -u)}}" \
        "$live/bin/crazyspotify"
    sleep 8
  else
    t new-session -d -s "$ses" -x "${size%x*}" -y "${size#*x}" "$root/target/crazyspotify-demo" "${args[@]}"
    sleep 3
  fi ;;
keys) for k in "$@"; do t send-keys -t "$ses" "$k"; sleep 0.6; done ;;
text) t send-keys -t "$ses" -l "$1"; sleep 0.6 ;;
burst) n=$2; ks=(); for ((i = 0; i < n; i++)); do ks+=("$1"); done; t send-keys -t "$ses" "${ks[@]}"; sleep 0.6 ;;
wait) sleep "$1" ;;
snap) mkdir -p "$QA_RES/snapshots"; t capture-pane -t "$ses" -p > "$(snapfile "$1")"; cat "$(snapfile "$1")" ;;
has) if grep -qF -- "$2" "$(snapfile "$1")"; then echo "HAS: $2"; else echo "MISSING: $2"; exit 1; fi ;;
lacks) if grep -qF -- "$2" "$(snapfile "$1")"; then echo "PRESENT: $2"; exit 1; else echo "ABSENT: $2"; fi ;;
timer) grep -oE '[0-9]+:[0-9]{2}( / |/)[0-9]+:[0-9]{2}' "$(snapfile "$1")" | head -1 ;;
resize) t resize-window -t "$ses" -x "$1" -y "$2"; sleep 1 ;;
alive) if t has-session -t "$ses" 2>/dev/null; then echo ALIVE; else echo EXITED; exit 1; fi ;;
quit)
  t send-keys -t "$ses" C-c 2>/dev/null || true
  for _ in $(seq 20); do t has-session -t "$ses" 2>/dev/null || break; sleep 0.5; done
  if t has-session -t "$ses" 2>/dev/null; then echo "quit: app still running after 10 s"; exit 1; fi
  if [ "$is_live" = 1 ]; then
    for _ in $(seq 20); do port_bound || break; sleep 0.5; done
    if port_bound; then echo "quit: app exited, port $live_port still bound"; exit 1; fi
    echo "quit: app exited, port $live_port closed"
  else
    echo "quit: app exited"
  fi ;;
daemon)
  [ "$is_live" = 1 ] || { echo "daemon: live mode only (QA_LIVE=1)" >&2; exit 2; }
  case "${1:-}" in status) path=/status ;; queue) path=/player/queue ;; *) echo "daemon status|queue NAME" >&2; exit 2 ;; esac
  [ -n "${2:-}" ] || { echo "daemon status|queue NAME" >&2; exit 2; }
  mkdir -p "$QA_RES/snapshots"; out="$QA_RES/snapshots/$2.json"
  tmp=$(mktemp); code=$(curl -s --max-time 3 -o "$tmp" -w '%{http_code}' "http://127.0.0.1:$live_port$path" || true)
  body=$(cat "$tmp"); rm -f "$tmp"
  if [ "$code" = 204 ]; then
    echo "EMPTY (204: nothing loaded)" > "$out"; cat "$out"
  elif [ "${code#2}" != "$code" ] && [ -n "$body" ]; then
    if command -v jq >/dev/null && printf %s "$body" | jq . >/dev/null 2>&1; then printf %s "$body" | jq . > "$out"; else printf '%s\n' "$body" > "$out"; fi
    cat "$out"
  else
    if [ "${code:-000}" = 000 ]; then echo "NO ANSWER" > "$out"; else echo "HTTP $code" > "$out"; fi; cat "$out"; exit 1
  fi ;;
stop)
  if [ "$is_live" = 1 ]; then
    "$0" quit >/dev/null 2>&1 || true
    t kill-server 2>/dev/null || true
    pkill -f "$live/bin/crazyspotify-librespot" 2>/dev/null || true
    sleep 0.5
    if port_bound; then echo "stopped; WARNING: port $live_port still bound"; else echo stopped; fi
  else
    t kill-server 2>/dev/null || true; echo stopped
  fi ;;
*) echo "unknown command: $cmd" >&2; exit 2 ;;
esac
