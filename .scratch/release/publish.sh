#!/usr/bin/env bash
# Walks through everything left for the crazyspotify v0.1.0 release, from moving your
# local config to publishing. Each step shows its commands and asks first; n skips it.
# The release itself is manual only: a dry run, then a separate yes to publish.
set -euo pipefail

APP=/mnt/linuxdata/projects/lazyspotify
DAEMON=/mnt/linuxdata/projects/go-librespot
DAEMON_COMMIT=e11f7d9070eeaa45a2ccece22fba03f0937ee873
DAEMON_TAG=v0.8.0-crazyspotify.1
REPO=sushantpadha/crazyspotify
VERSION=v0.1.0

step() { printf '\n\033[1m== %s\033[0m\n' "$1"; }
ask() { read -r -p "$1 [y/N] " a; [[ $a == [yY]* ]]; }

step "1/6 Move your local config and state to the new name"
for d in "$HOME/.config" "$HOME/.local/state"; do
  if [[ -d $d/lazyspotify && ! -e $d/crazyspotify ]]; then
    echo "  mv $d/lazyspotify $d/crazyspotify"
    if ask "  Move it?"; then mv "$d/lazyspotify" "$d/crazyspotify"; fi
  else
    echo "  $d: nothing to move"
  fi
done

step "2/6 Build the daemon and app under the new names"
cd "$APP"
git diff --quiet && git diff --cached --quiet || { echo "Uncommitted changes in $APP; commit or stash them first." >&2; exit 1; }
git checkout lane/release
echo "  make daemon build"
if ask "  Build?"; then make daemon build; fi

step "3/6 Try it for real: log in, play a song, queue, like, then quit with ctrl+c"
if ask "  Run ./target/crazyspotify now?"; then ./target/crazyspotify || true; fi
ask "  Did login and playback work? (n stops here)" || { echo "Stopped before publishing."; exit 1; }

step "4/6 Tag the daemon on your fork (remote 'fork', never 'origin')"
cd "$DAEMON"
git fetch -q fork
if git ls-remote --exit-code --tags fork "$DAEMON_TAG" >/dev/null; then
  echo "  $DAEMON_TAG already on fork"
else
  echo "  git tag $DAEMON_TAG $DAEMON_COMMIT && git push fork $DAEMON_TAG"
  if ask "  Tag and push?"; then
    git rev-parse -q --verify "refs/tags/$DAEMON_TAG" >/dev/null || git tag "$DAEMON_TAG" "$DAEMON_COMMIT"
    git push fork "$DAEMON_TAG"
  fi
fi

step "5/6 Create github.com/$REPO, merge lane/release into main, push"
cd "$APP"
if gh repo view "$REPO" >/dev/null 2>&1; then
  echo "  $REPO already exists"
else
  echo "  gh repo create $REPO --public"
  if ask "  Create it?"; then
    gh repo create "$REPO" --public \
      --description "Spotify in your terminal, with a cassette deck, queue, lyrics and a visualizer"
  fi
fi
git remote get-url crazyspotify >/dev/null 2>&1 \
  || git remote add crazyspotify "https://github.com/$REPO.git"
echo "  git checkout main && git merge --no-ff lane/release && git push crazyspotify main"
if ask "  Merge and push main?"; then
  git checkout main
  git merge --no-ff --no-edit lane/release
  git push crazyspotify main
fi

watch_latest() {
  sleep 10
  gh run watch -R "$REPO" --exit-status \
    "$(gh run list -R "$REPO" -w Release -e workflow_dispatch -L 1 --json databaseId -q '.[0].databaseId')"
}

step "6/6 Release workflow (manual only): dry run first, then publish $VERSION"
echo "  gh workflow run release.yml -R $REPO --ref main -f version=$VERSION -f publish=false"
if ask "  Start the dry run (build + smoke test, publishes nothing)?"; then
  gh workflow run release.yml -R "$REPO" --ref main -f version="$VERSION" -f publish=false
  watch_latest || { echo "Dry run failed; nothing was published."; exit 1; }
fi
echo
echo "  gh workflow run release.yml -R $REPO --ref main -f version=$VERSION -f publish=true"
echo "  This creates tag $VERSION and a public GitHub Release."
if ask "  Publish $VERSION now?"; then
  gh workflow run release.yml -R "$REPO" --ref main -f version="$VERSION" -f publish=true
  watch_latest || true
  echo
  echo "Release page: https://github.com/$REPO/releases/tag/$VERSION"
  echo "Friends install with:"
  echo "  curl -fsSL https://raw.githubusercontent.com/$REPO/main/install.sh | sh"
fi
