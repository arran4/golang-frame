#!/usr/bin/env bash
# Compute a release tag without modifying the repository.
set -euo pipefail
case "${1:-}" in
  release-major) command=major ;;
  release-minor) command=minor ;;
  release-patch) command=patch ;;
  release-rc) command=rc ;;
  release-alpha) command=alpha ;;
  *) echo "Unsupported release mode: ${1:-}" >&2; exit 1 ;;
esac
tag=$(git-tag-inc --print-version-only "$command")
if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?$ ]]; then
  echo "Invalid computed release tag: $tag" >&2
  exit 1
fi
printf '%s\n' "$tag"
