#!/bin/bash
# eye.sh <theme> <bg> <fg>
S=$(cd "$(dirname "$0")" && pwd); cd "$(git rev-parse --show-toplevel)" || exit 1
export QA_RES=$S/eye/$1; mkdir -p $QA_RES/snapshots; id=$(printf %s "$QA_RES" | cksum | cut -d' ' -f1)
D=qa/drive.sh; c(){ tmux -L qa-$id capture-pane -t ui -p -e > $QA_RES/$1.ans; }
$D start --theme $1; $D keys P Enter Enter; sleep 1; c side; $D keys , ; c settings; $D keys Escape y v; sleep 1; c lyrics; $D keys P; c full; $D keys '?'; c help; $D keys '?' + ; sleep 1; c picker; $D stop
node $S/ansi2png.js $S/eye/$1.png "$2" "$3" $QA_RES/{side,settings,lyrics,full,help,picker}.ans
