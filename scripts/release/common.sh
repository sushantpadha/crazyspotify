#!/usr/bin/env bash

set -euo pipefail

script_dir() {
  cd "$(dirname "${BASH_SOURCE[0]}")" && pwd
}

readonly REPO_ROOT="${REPO_ROOT:-$(cd "$(script_dir)/../.." && pwd)}"
readonly MANIFEST_PATH="${MANIFEST_PATH:-${REPO_ROOT}/packaging/release-manifest.yaml}"

manifest_value() {
  local key="$1"

  awk -F ':' -v key="$key" '
    $1 == key {
      value = substr($0, index($0, ":") + 1)
      sub(/^[[:space:]]+/, "", value)
      gsub(/^"/, "", value)
      gsub(/"$/, "", value)
      print value
      exit
    }
  ' "${MANIFEST_PATH}"
}

require_command() {
  local command_name="$1"

  if ! command -v "${command_name}" >/dev/null 2>&1; then
    echo "missing required command: ${command_name}" >&2
    exit 1
  fi
}

release_version() {
  manifest_value "crazyspotify_version" | sed 's/^v//'
}

daemon_repo() {
  manifest_value "daemon_repo"
}

daemon_tag() {
  manifest_value "daemon_tag"
}

daemon_commit() {
  manifest_value "daemon_commit"
}

default_daemon_version() {
  local tag
  tag="$(daemon_tag)"
  if [[ -n "${tag}" ]]; then
    printf '%s\n' "${tag}"
    return
  fi

  local commit
  commit="$(daemon_commit)"
  # go-librespot also sends this as client_version to Spotify's client-token
  # endpoint. An arbitrary label such as daemon-<sha> is rejected with HTTP 400;
  # retain the source revision in the daemon's numeric version format instead.
  printf '0.0.0.g%s\n' "${commit:0:12}"
}

