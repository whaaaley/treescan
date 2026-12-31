#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Times treescan at TREESCAN_REF, the newest tag by default, against go-tree-sitter and gotreesitter, BENCH_RUNS times each (15 by default), and writes results.json here. Stave draws the time and memory charts once charts.json has the new numbers.
root=$(pwd)
work=$(mktemp -d)
trap 'git worktree remove --force "$work/src" 2>/dev/null; rm -rf "$work"' EXIT
git worktree add -q --detach "$work/src" "${TREESCAN_REF:-$(git describe --tags --abbrev=0)}"
go build -C src/bench -o "$work/compare" ./compare
env -C src/bench "$work/compare" "${BENCH_RUNS:-15}" "$root" "$work/src"
"$work/compare" --fill "$work"
go run github.com/whaaaley/stave@v0.1.2 read assets/results-time.svg hyperfine "$work/times.json"
go run github.com/whaaaley/stave@v0.1.2 read assets/results-memory.svg time "$work/peaks.txt"
