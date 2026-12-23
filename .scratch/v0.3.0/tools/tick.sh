#!/bin/bash
# tick.sh <issue>...: tick items in #17
f=$(mktemp); gh api repos/sushantpadha/crazyspotify/issues/17 --jq .body > $f
for n in "$@"; do sed -i "s/^- \[ \] #$n /- [x] #$n /" $f; done
gh api -X PATCH repos/sushantpadha/crazyspotify/issues/17 -F body=@$f --jq .body | grep -F '[x]'; rm $f
