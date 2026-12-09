#!/usr/bin/env bash
set -euo pipefail
script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/release-version.sh"
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
cd "$repo"
git init -q
git -c user.name=Test -c user.email=test@example.invalid commit --allow-empty -qm base
git tag v0.0.7
git -c user.name=Test -c user.email=test@example.invalid commit --allow-empty -qm next

check() {
  local mode=$1 expected=$2 actual
  actual=$(bash "$script" "$mode")
  if [[ "$actual" != "$expected" ]]; then
    echo "$mode: expected $expected, got $actual" >&2
    exit 1
  fi
  echo "$mode => $actual"
  [[ "$(git tag --list)" == v0.0.7 ]]
}
check release-major v1.0.0
check release-minor v0.1.0
check release-patch v0.0.8
check release-rc v0.0.8-rc01
check release-alpha v0.0.8-alpha01
if bash "$script" unsupported; then
  echo "Unsupported release mode unexpectedly succeeded" >&2
  exit 1
fi
