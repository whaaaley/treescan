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

third-party() {
  scripts/third-party.sh
  git diff --exit-code -- third_party
}

declare -F "${1:-}" >/dev/null || { echo "usage: scripts/check.sh lint|test|coverage|decisions|third-party" >&2; exit 2; }
"$1"
