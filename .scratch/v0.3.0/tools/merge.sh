#!/bin/bash
# merge.sh <lane-branch> <ticket-branch> <msg>: merge the ticket, then build, vet and test in parallel
cd "$(git rev-parse --show-toplevel)" || exit 1 # run from the main checkout
[ "$(git branch --show-current)" = "$1" ] || git checkout -q "$1" || exit 1
git merge --no-ff -q "$2" -m "$3" || exit 1
[ -z "$(gofmt -l $(git ls-files '*.go'))" ] || echo "GOFMT PROBLEM"
make build >/dev/null & B=$!
go vet ./... & V=$!
trap 'wait' EXIT
go test ./... 2>&1 | grep -v 'no test files' | grep -v '^ok' ; r=${PIPESTATUS[0]}
wait $B || r=1; wait $V || r=1
echo "tests exit $r; HEAD $(git rev-parse --short HEAD)"
[ $r = 0 ] && git worktree remove .claude/worktrees/$(basename $2) && git push -q origin "$1" "$2" 2>&1 | grep -v remote
exit $r
