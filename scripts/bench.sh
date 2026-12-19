#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Times treescan against go-tree-sitter and gotreesitter, BENCH_RUNS times each (15 by default), and writes results.json and results.svg here.
root=$(pwd)
cd src/bench
go run ./compare "${BENCH_RUNS:-15}" "$root"
