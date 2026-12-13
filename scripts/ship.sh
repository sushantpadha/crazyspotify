#!/usr/bin/env bash
# Ship docs and/or a release from main.
#
#   scripts/ship.sh            dry run: run tests and show what --docs and --release would do
#   scripts/ship.sh --docs     push docs-only commits on main to origin (updates GitHub Pages)
#   scripts/ship.sh --release  run the release workflow with publish=true, which creates tag
#                              v<crazyspotify_version> and the GitHub Release
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/release/common.sh

REPO=sushantpadha/crazyspotify
mode=${1:-dry}
case $mode in dry|--docs|--release) ;; *) sed -n 2,7p "$0"; exit 2 ;; esac

ask() { read -rp "$1 [y/N] " a; [[ $a == [yY] ]]; }

[[ $(git branch --show-current) == main ]] || { echo "Check out main first." >&2; exit 1; }
[[ -z $(git status --porcelain) ]] || { echo "Working tree is not clean." >&2; exit 1; }
git fetch -q --no-tags origin main

version="v$(release_version)"
ahead=$(git diff --name-only origin/main..HEAD)
non_docs=$(grep -vE '^docs/|\.md$' <<<"$ahead" || true)
tag_exists=$(git ls-remote --tags origin "refs/tags/$version")

echo "== tests"
scripts/release/validate-manifest.sh
make build
go test ./...

echo "== docs"
if [[ -z $ahead ]]; then echo "main matches origin/main, nothing to push."
else echo "Unpushed files:"; sed 's/^/  /' <<<"$ahead"
  [[ -n $non_docs ]] && echo "Not docs-only, so --docs will refuse."
fi

echo "== release $version"
[[ -n $tag_exists ]] && echo "Tag $version already exists on origin. Bump packaging/release-manifest.yaml."
[[ -n $ahead ]] && echo "main is not pushed; the workflow builds origin/main."

case $mode in
dry)
  echo "Dry run done. Nothing was pushed."
  ;;
--docs)
  [[ -n $ahead ]] || exit 0
  [[ -z $non_docs ]] || { echo "Refusing: commits touch files outside docs." >&2; exit 1; }
  ask "Push main to origin?" && git push origin main
  ;;
--release)
  [[ -z $tag_exists && -z $ahead ]] || { echo "Refusing: fix the problems above first." >&2; exit 1; }
  read -rp "Type $version to publish it: " typed
  [[ $typed == "$version" ]] || { echo "Cancelled."; exit 1; }
  gh workflow run release.yml -R "$REPO" --ref main -f version="$version" -f publish=true
  sleep 5
  gh run watch -R "$REPO" "$(gh run list -R "$REPO" -w release.yml -L1 --json databaseId -q '.[0].databaseId')"
  ;;
esac
