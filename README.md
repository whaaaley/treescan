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

On 10,000 generated Go files that every check must parse, a scan with the runtime compiled in one file took 0.38 s, against 0.57 s with the runtime linked from `github.com/tree-sitter/go-tree-sitter` and 0.40 s for ast-grep 0.51.4.
A scan crosses into C once per file, and its hot paths allocate nothing.

## Project structure

```text
treescan/
  treescan*.go                the package, with a test beside each file
  scan.c, scan.h              the walk, compiled in one file with the runtime
  third_party/                tree-sitter's runtime at the version pins.toml pins, with its license
  scripts/                    check.sh, third-party.sh and ci/create-release.sh
  .github/workflows/          check.yaml and release.yaml
  canon.toml                  the repository's rules
```

## Testing instructions

- `scripts/check.sh lint` checks formatting with `gofmt` and runs `go vet` and exhaustive.
- `scripts/check.sh test` runs `go test ./...`.
- `scripts/check.sh coverage` fails when any statement is uncovered.
- `scripts/check.sh decisions` checks the files against the rules in `canon.toml`.
- `scripts/check.sh third-party` rewrites `third_party/` from `pins.toml` and fails when anything changes.

## License

treescan is released under the [MIT license](LICENSE), copyright 2026 Dustin Dowell.
tree-sitter's runtime in `third_party/tree-sitter` keeps its own MIT license.
