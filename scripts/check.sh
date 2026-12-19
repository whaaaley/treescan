#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Runs one of treescan's checks, named by the first argument.
lint() {
  test -z "$(gofmt -l .)" || { gofmt -l .; exit 1; }
  go vet ./...
  go run github.com/nishanths/exhaustive/cmd/exhaustive@v0.18.0 ./...
}

test() {
  go test ./...
}

coverage() {
  report=$(go test -cover ./...)
  echo "$report"
  ! grep -v -e 'coverage: 100.0% of statements' -e '^?.*\[no test files\]$' <<<"$report"
}

decisions() {
  go run github.com/whaaaley/canon@latest check
}

# The chart is measured from the newest release: treescan's row names that tag and the commit it points at.
# In CI a release tags its commit after this check runs, so there any release tag the row names is enough.
chart() {
  local results=${1:-results.json} tag version commit
  tag=$(git describe --tags --abbrev=0)
  version=$(awk '/"library": "treescan"/ { c = 1 } c && /"version"/ { gsub(/.*: "|",?$/, ""); print; exit }' "$results")
  [ -z "${CI:-}" ] || ! git rev-parse -q --verify "refs/tags/$version" >/dev/null || tag=$version
  commit=$(awk '/"library": "treescan"/ { c = 1 } c && /"commit"/ { gsub(/.*: "|",?$/, ""); print; exit }' "$results")
  [ "$version" = "$tag" ] || { echo "$results measures treescan $version, not the newest release $tag" >&2; exit 1; }
  [ "$commit" = "$(git rev-list -n 1 "$tag")" ] || { echo "$results measures commit $commit, not $tag's" >&2; exit 1; }
}

third-party() {
  scripts/third-party.sh
  git diff --exit-code -- third_party
}

declare -F "${1:-}" >/dev/null || { echo "usage: scripts/check.sh lint|test|coverage|decisions|third-party|chart" >&2; exit 2; }
"$@"
