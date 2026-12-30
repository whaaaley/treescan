#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Times treescan at TREESCAN_REF, the newest tag by default, against go-tree-sitter and gotreesitter, BENCH_RUNS times each (15 by default), and writes results.json, assets/results-time.svg and assets/results-memory.svg here.
root=$(pwd)
work=$(mktemp -d)
trap 'git worktree remove --force "$work/src" 2>/dev/null; rm -rf "$work"' EXIT
git worktree add -q --detach "$work/src" "${TREESCAN_REF:-$(git describe --tags --abbrev=0)}"
cd src/bench
go run ./compare "${BENCH_RUNS:-15}" "$root" "$work/src"
