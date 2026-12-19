# treescan

treescan parses source with tree-sitter's C runtime and hands back, in one call into C per file, the flat subtrees a caller asks for.

It compiles the runtime in one C file with its own walk over each tree, so the compiler inlines the runtime's calls.
It reads any grammar's `TSLanguage` pointer, such as the one a grammar's Go module returns from `Language()`.

## Install

treescan needs cgo and a C compiler:

```sh
go get github.com/whaaaley/treescan
```

Built with `CGO_ENABLED=0`, it still compiles: `Available` is false and `Scan` parses nothing.

## Usage

```go
lang := treescan.Load(golang.Language())
p := treescan.NewParser(lang)
defer p.Close()
nodes, ok := p.Scan(source, roots, descend)
```

`roots` marks each symbol whose subtrees `Scan` copies out, and `descend` marks each symbol whose subtrees can hold one.
Each `Node` holds its symbol, whether it is named or extra, its byte range, and `Next`, the index just past its own subtree.

## Performance

<img src="results.svg" width="100%" alt="Time and peak memory of treescan, go-tree-sitter and gotreesitter parsing Go and collecting every call">

Each library parses every file and collects every `call_expression`, and the harness checks that all three find the same calls.
go-tree-sitter parses, then walks each tree with its cursor from Go; gotreesitter parses and walks in pure Go; treescan parses and walks in C and hands back only the calls.

- On 10,000 generated Go files, treescan took 0.64 s, against 1.30 s for go-tree-sitter and 0.75 s for gotreesitter, peaking at 9.0 MiB against 9.9 and 24.0.
- On one 1.9 MB file, treescan took 0.65 s, against 1.26 s and 0.70 s; its memory, 109.7 MiB, is close to go-tree-sitter's (107.5 MiB), since both hold the same C tree, and under half of gotreesitter's (230.4 MiB).

A scan crosses into C once per file, and its hot paths allocate nothing.
On the charted source, a file of 40 lines that each name `panic`, `Fatal` and `Print` in a string, `BenchmarkScan`, parse and walk for `call_expression`, takes a median 163,567 ns/op and `BenchmarkParse`, the same parse with nothing to walk, 138,197 ns/op, so the walk takes 16% of a scan. `scripts/walk-share.sh` measures this: it runs the two benchmarks in 25 alternating pairs pinned to one core with `taskset`, since unpinned runs of five varied from 6% to 20% on this machine, and three of its runs agree within one point; both allocate nothing.
`scripts/bench.sh` reruns the comparison and rewrites `results.json` and `results.svg`; the competitors live only in `src/bench`, its own Go module, so they never enter treescan's `go.mod`.

## Project structure

```text
treescan/
  SKILL.md                    agent skill for calling treescan
  treescan.go                 re-exports src/scan at the import path github.com/whaaaley/treescan
  src/scan/                   the package, with a test beside each file
    scan.c, scan.h            the walk, compiled in one file with the runtime
  src/bench/                  the comparison, its own Go module: one runner per library and the harness
  results.json, results.svg   the comparison's medians and chart
  third_party/                tree-sitter's runtime at the version pins.toml pins, with its license
  scripts/                    check.sh, bench.sh, walk-share.sh, third-party.sh and ci/create-release.sh
  .github/workflows/          check.yaml and release.yaml
  canon.toml                  the repository's rules
```

## Testing instructions

- `scripts/check.sh lint` checks formatting with `gofmt` and runs `go vet` and exhaustive.
- `scripts/check.sh test` runs `go test ./...`.
- `scripts/check.sh coverage` fails when any statement is uncovered.
- `scripts/check.sh decisions` checks the files against the rules in `canon.toml`.
- `scripts/check.sh chart` fails unless `results.json` measures the newest release tag, at the commit it points at.
- `scripts/check.sh third-party` rewrites `third_party/` from `pins.toml` and fails when anything changes.

## Releases

`.github/workflows/release.yaml` runs `scripts/ci/create-release.sh` once the checks pass.
It runs `scripts/check.sh chart` before tagging, so a stale chart stops the release before a tag exists, then tags the next patch on the commit the checks ran on.

## License

treescan is released under the [MIT license](LICENSE), copyright 2026 Dustin Dowell.
tree-sitter's runtime in `third_party/tree-sitter` keeps its own MIT license.
