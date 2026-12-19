#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# Prints the walk's share of a scan as a whole percent, then the median ns/op of BenchmarkScan and BenchmarkParse.
# The two benchmarks run in alternating pairs from one test binary, so drift on the machine hits both alike, and the share is the one their medians give.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go test -c -o "$work/scan.test" ./src/scan
bench() {
  taskset -c 2 "$work/scan.test" -test.run '^$' -test.bench "^$1\$" -test.benchtime 500ms | awk -v name="$1" '$1 ~ "^" name { print $3 }'
}
for _ in $(seq 25); do
  echo "$(bench BenchmarkScan) $(bench BenchmarkParse)"
done > "$work/pairs"
median() { sort -n | awk '{ v[NR] = $1 } END { print v[int((NR + 1) / 2)] }'; }
scan=$(awk '{ print $1 }' "$work/pairs" | median)
parse=$(awk '{ print $2 }' "$work/pairs" | median)
awk -v s="$scan" -v p="$parse" 'BEGIN { printf "%.0f %s %s\n", 100 * (s - p) / s, s, p }'
