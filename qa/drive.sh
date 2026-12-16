#!/usr/bin/env bash
# Black-box driver for the demo UI. Needs QA_RES (results dir of one scenario).
# Usage: qa/drive.sh start [--theme NAME] [COLSxROWS] | keys KEY... | text STR | wait SECS
#        | snap NAME | has NAME STR | lacks NAME STR | timer NAME | resize COLS ROWS | alive | stop
set -u
: "${QA_RES:?QA_RES not set}"
root=$(cd "$(dirname "$0")/.." && pwd)
id=$(printf %s "$QA_RES" | cksum | cut -d' ' -f1)
sock="qa-$id"; ses=ui
t() { tmux -L "$sock" "$@"; }
snapfile() { printf '%s/snapshots/%s.txt' "$QA_RES" "$1"; }
cmd=${1:-}; [ $# -gt 0 ] && shift
case "$cmd" in
start)
  size=120x40; args=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --theme) args+=(--theme "$2"); shift 2 ;;
      *x*) size=$1; shift ;;
      *) echo "bad arg $1" >&2; exit 2 ;;
    esac
  done
  mkdir -p "$QA_RES/snapshots"
  t kill-server 2>/dev/null || true
  t new-session -d -s "$ses" -x "${size%x*}" -y "${size#*x}" "$root/target/crazyspotify-demo" "${args[@]}"
  sleep 3 ;;
keys) for k in "$@"; do t send-keys -t "$ses" "$k"; sleep 0.6; done ;;
text) t send-keys -t "$ses" -l "$1"; sleep 0.6 ;;
wait) sleep "$1" ;;
snap) mkdir -p "$QA_RES/snapshots"; t capture-pane -t "$ses" -p > "$(snapfile "$1")"; cat "$(snapfile "$1")" ;;
has) if grep -qF -- "$2" "$(snapfile "$1")"; then echo "HAS: $2"; else echo "MISSING: $2"; exit 1; fi ;;
lacks) if grep -qF -- "$2" "$(snapfile "$1")"; then echo "PRESENT: $2"; exit 1; else echo "ABSENT: $2"; fi ;;
timer) grep -oE '[0-9]+:[0-9]{2}( / |/)[0-9]+:[0-9]{2}' "$(snapfile "$1")" | head -1 ;;
resize) t resize-window -t "$ses" -x "$1" -y "$2"; sleep 1 ;;
alive) if t has-session -t "$ses" 2>/dev/null; then echo ALIVE; else echo EXITED; exit 1; fi ;;
stop) t kill-server 2>/dev/null || true; echo stopped ;;
*) echo "unknown command: $cmd" >&2; exit 2 ;;
esac
