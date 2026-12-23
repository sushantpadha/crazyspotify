#!/bin/bash
# land.sh <lane-branch> <docs commit msg>: commit docs on the lane, merge into v0.3.0, test, push, check
cd "$(git rev-parse --show-toplevel)" || exit 1 # run from the main checkout
: "${TRAILER:?set TRAILER to the attribution lines}"
[ "$(git branch --show-current)" = "$1" ] || { echo "not on $1"; exit 1; }
TR=$'\n\n'"$TRAILER"
git commit -qam "$2$TR" && git checkout -q v0.3.0 && git merge --no-ff -q "$1" -m "Merge $1 into v0.3.0$TR" || exit 1
(make build >/dev/null || echo BUILD FAIL) & (go vet ./... || echo VET FAIL) &
go test ./... 2>&1 | grep -v '^ok\|no test files'; r=${PIPESTATUS[0]}; wait
echo "tests exit $r; v0.3.0 $(git rev-parse --short HEAD)"; [ $r = 0 ] || exit 1
git push -q origin v0.3.0 "$1" 2>&1 | grep -v remote
for b in v0.3.0 "$1"; do echo "$b $(git rev-parse --short $b) remote $(git ls-remote origin refs/heads/$b | cut -c1-7)"; done
