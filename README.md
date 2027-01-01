<h1 align="center">treescan</h1>

<p align="center">
  <a href="https://github.com/whaaaley/treescan/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/treescan/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/treescan"><img src="https://pkg.go.dev/badge/github.com/whaaaley/treescan.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Search code from Go, and get back only the parts you want.**

Treescan parses source with tree-sitter's C runtime and hands back only the flat subtrees a caller asks for, crossing from Go into C just once for each file it scans.
A Go program that matches code across many files uses it to parse each file fast, with no Go heap allocation once its parser is warm.

## Quick start

### Install

Treescan is a Go library.
With [Go](https://go.dev/dl/) 1.21 or later and a C compiler, run this in a new folder to add it to a module, with the tree-sitter grammar of each language you parse, here Go's:

```sh
go mod init example
go get github.com/whaaaley/treescan github.com/tree-sitter/tree-sitter-go
```

### First run

Save this program as `main.go` in that module.
Run it with `go run .`, and it prints how many nodes it copied out of one Go file, which here is the whole tree of its two lines:

```go
package main

import (
	"fmt"

	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/whaaaley/treescan"
)

func main() {
	lang := treescan.Load(golang.Language())
	p := treescan.NewParser(lang)
	defer p.Close()
	source := []byte("package main\n\nfunc main() {}\n")
	nodes, ok := p.Scan(source, nil, nil)
	fmt.Println(len(nodes), ok)
}
```

It prints `13 true`.

[Start here](docs/start.md) goes on from there, and finds the calls in a file.

## Background

Tree-sitter is written in C, and each call from Go into C costs far more than a call within Go.

A program that walks a parsed tree from Go pays that cost at every node, which on many files takes longer than the parsing.

Treescan walks the tree in C and crosses once for each file, with the nodes the caller asked for.

## Usage

`Scan` takes the source and two lists, `roots` and `descend`, both nil in the [first run](#first-run).

`roots` marks each symbol whose subtrees `Scan` copies out, and `descend` marks each symbol whose subtrees can hold one.
Both hold one entry for each of the language's `Symbols()`, or both are nil to copy the whole tree.
With cgo, any other length panics.

Each `Node` holds its symbol, its byte range, and whether it is named or extra, tree-sitter's word for a node such as a comment that can appear anywhere.
It also holds `Next`, the index just past its own subtree, so a caller can step from one root to the next.

A root inside another root is copied once, as part of the outer one: step through every node to find it.
The nodes stay valid only until the next `Scan` or `Close` on that parser, so copy any you keep.
`Scan` on a closed parser panics.

[Find code](docs/find-code.md) shows each of these with an example, and [the reference](docs/reference.md) lists every call.

## What it does

Treescan compiles the runtime in one C file together with its own walk over each tree, so the compiler can inline the runtime's calls.

It reads any grammar's `TSLanguage` pointer built for tree-sitter ABI versions 13 to 15, such as the one a grammar's Go module returns from `Language()`, so a new language needs nothing changed in treescan itself, only its grammar's module.

- `Load` reads a grammar once, and the language it returns serves any number of parsers.
- `NewParser` makes a parser, which keeps its memory between files.
- `Scan` parses one source and copies out the subtrees asked for.

[SKILL.md](SKILL.md) shows an agent the same three steps.

## Performance

<img src="assets/results-time.svg" width="100%" alt="Time of treescan, go-tree-sitter and gotreesitter to parse Go and collect every call">

<img src="assets/results-memory.svg" width="100%" alt="Peak memory of treescan, go-tree-sitter and gotreesitter parsing Go and collecting every call">

Each library parses every file and collects every `call_expression`, and the harness checks that all three find the same number of calls.
go-tree-sitter parses, then walks each tree with its cursor from Go.
gotreesitter parses and walks in pure Go.

Treescan parses and walks in C, and hands back only the calls.
The numbers below were measured on Linux, on an x86-64 processor with 12 threads, as the median of 15 runs of treescan v0.3.44, built with Go 1.27.4.

- 10,000 generated Go files: treescan took 0.60 s, go-tree-sitter 1.27 s and gotreesitter 0.73 s.
  Treescan peaked at 12.1 MiB, against 12.7 and 27.9.
- One 1.9 MB file: treescan took 0.59 s, go-tree-sitter 1.23 s and gotreesitter 0.64 s.
  Treescan's 111.1 MiB is close to go-tree-sitter's 109.4, since both hold the same C tree, and under half of gotreesitter's 233.5.

Once a parser is warm, its hot paths make no Go heap allocation; the C runtime still allocates each parsed tree.
[Run the benchmarks](docs/run-the-benchmarks.md) explains how to run the benchmarks and compare again.

<img src="assets/results-size.svg" width="100%" alt="Lines of code of treescan, go-tree-sitter and gotreesitter">

The chart counts each library's lines of Go, without tests, blanks, comments or generated code; the C runtime treescan and go-tree-sitter share is left out.
go-tree-sitter's repository has no tag for v0.25.0, the version timed, so the chart counts v0.24.0.

Treescan's whole package stays small enough to read in one sitting.
[Stave](https://github.com/whaaaley/stave) draws the charts from `charts.json`, and `stave count` counts the lines again.
The competitors live only in `src/bench`, its own Go module, so treescan's `go.mod` never names them, and a program that uses treescan never downloads them.

## Compared with others

[Go-tree-sitter](https://github.com/tree-sitter/go-tree-sitter), tree-sitter's own Go binding, and [gotreesitter](https://github.com/odvcencio/gotreesitter), a rewrite in Go, also parse with tree-sitter's grammars.
The tests in `src/bench` try each row on the library it describes:

```
                                       treescan        go-tree-sitter  gotreesitter
One call gives                         a flat list     a tree          a tree
Queries, as (call_expression) @call    no              yes             yes
Reparses an edit from the old tree     no              yes             yes
A source with a syntax error           is refused      has it marked   has it marked
A program built with CGO_ENABLED=0     parses nothing  does not build  parses
```

Choose go-tree-sitter for an editor, which needs queries and edits, and gotreesitter without a C compiler.

## Project structure

```
treescan.go              re-exports src/scan at the import path github.com/whaaaley/treescan
src/
  scan/                  the package, with and without cgo, and the walk itself in scan.c
  bench/                 the comparison, a Go module: the harness, and a runner per library
third_party/             tree-sitter's runtime at the version pins.toml pins, with its license
docs/
  start.md               a first search
  find-code.md           choosing what comes back, and reading it
  reference.md           every call, and common problems
  run-the-benchmarks.md  the Go benchmarks and the library comparison
SKILL.md                 agent skill for calling treescan
AGENTS.md                links to this README, for coding agents
CLAUDE.md                links to this README, for Claude Code
.canon/                  the repository's rules
.canon-shared/           the canon rules shared word for word with the sibling projects
.hooks/                  the maintainer's Git hooks
.parity/                 which files treescan keeps in step with its sibling projects
countersign.toml         the checks and hooks only the maintainer may approve changes to
.gitattributes           checks every text file out with LF line endings, on every platform
results.json             what the comparison measured, and at which commit
charts.json              the numbers behind each chart, from which stave draws it
assets/
  results-time.svg       the comparison's time chart
  results-memory.svg     the comparison's memory chart
  results-size.svg       the lines-of-code chart
scripts/                 check, bench.sh, walk-share.sh and third-party.sh
.github/workflows/       the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint         # gofmt, go vet, exhaustive, dogtag, and the charts
scripts/check test         # go test ./...
scripts/check coverage     # that every statement is covered
scripts/check decisions    # canon's rules in .canon/
scripts/check github       # the page on GitHub, with gh
scripts/check chart        # that results.json measures the newest release tag and its commit
scripts/check third-party  # that third_party/ is what pins.toml gives
```

When `lint` names a chart, it no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.2 count` draws it again.
[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `scripts/check lint` runs it: `go run github.com/whaaaley/dogtag@v0.5.0`.

`test` builds again when `third_party/` changed, which a plain `go test` does not notice.
`third-party` rewrites the folder from `pins.toml` and fails when anything changes.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics including `go`, and the README's badge block.

## Releases

`.github/workflows/release.yaml` runs [cadence](https://github.com/whaaaley/cadence), at the version it pins, once the checks pass.
The checks include `scripts/check chart`, which stops the release when `results.json` names no release, or another commit than its tag's.

It cannot ask for the newest release there, since CI never reruns the benchmark: the chart is remeasured on a machine after a release, where the check does ask for the newest.

Cadence numbers the release from the Conventional Commits since the newest one, where before 1.0.0 a `feat` or a breaking change raises the minor version and anything else the patch, and tags that very commit.

## Code style

Treescan is written in Go and C, and its Go is formatted by `gofmt` and checked by `go vet`.
Go code holds no comments apart from links to upstream sources: its names and tests say what it does, and the rules in `.canon/` give the reasons behind that, one with each rule.

## Unsupported

These were left out on purpose:

- **Queries.** Treescan matches on symbols alone, and a caller that needs more reads the nodes it gets.
- **Editing a tree.** Every `Scan` parses the whole source again, since treescan is for reading files once.
- **Reading files.** The caller hands over the source as bytes.

## Common issues

### Scan returns false for one source

**Why:** The source has a syntax error, or it is 4 GiB or longer.

**Fix:** Mend the source, or skip it. For Go, this names the line:

```sh
gofmt -e main.go
```

### Scan returns false for all

**Why:** The program was built without C, so `Available` returns false too.

**Fix:** Install a C compiler, and build with it:

```sh
CGO_ENABLED=1 go build ./...
```

### The nodes changed

**Why:** They live in the parser, which uses their place again for the next `Scan` or `Close`.

**Fix:** Copy each node you still need before you call either.

## License

Treescan is released under the [MIT license](LICENSE), copyright 2026 Dustin Dowell.
tree-sitter's runtime in `third_party/tree-sitter` keeps its own MIT license.
