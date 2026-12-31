---
name: treescan
description: Parse source with tree-sitter from Go through treescan, and read the flat nodes it returns. Use when calling Load, NewParser or Scan, choosing roots and descend symbols, walking nodes with Next and Kids, or diagnosing a Scan that returns nothing.
---

# treescan

Import `github.com/whaaaley/treescan`. Every call goes through the root package, which re-exports `src/scan`. For the walk over each tree and the benchmark, see the [README](README.md).

## Load a grammar once

- Pass a grammar's `TSLanguage` pointer to `treescan.Load`, such as `golang.Language()` from `github.com/tree-sitter/tree-sitter-go/bindings/go`.
  Add the grammar with `go get github.com/tree-sitter/tree-sitter-go`, the module root, since `go get` on the `bindings/go` path picks an old pseudo-version that does not build.
  Load panics on a grammar built for an ABI version outside 13 to 15, which this tree-sitter runtime cannot load.
- Keep the `*Language` for the program's life. `Symbols()` gives the number of symbols, `Name(symbol)` its grammar name, and `Named(symbol)` whether it is named.

## Scan a file

- Make one `Parser` per goroutine with `treescan.NewParser(lang)`, and `defer p.Close()`, since it holds C memory.
- Build `roots` and `descend` as `[]bool` of length `lang.Symbols()`. Set `roots[s]` for each symbol whose subtrees you want copied out. Set `descend[s]` for each symbol whose subtree can hold a root, so the walk skips every other subtree.
- Pass nil for both to copy the whole tree. Built with cgo, `Scan` panics when only one is nil, or when either is not `lang.Symbols()` long; built without cgo, it returns `nil, false` whatever their lengths.
- `p.Scan(source, roots, descend)` returns the nodes and true. It returns false when the build has no cgo, when the source is 4 GiB or longer, past tree-sitter's length type, or when tree-sitter could not parse.

## Read the nodes

- The nodes live in the parser's own memory, so they stay valid only until its next `Scan` or `Close`; copy any you keep with `slices.Clone`. `Scan` on a closed parser panics, and a second `Close` does nothing.
- A node tree-sitter marks extra, such as a comment, never comes back as a root, even when its symbol is in `roots`; it appears only inside a copied subtree, with `Extra` set.
- Each outermost root comes back once, with everything inside it. Step from one to the next with `at = int(nodes[at].Next)`, or through every node with `at++` to find the roots nested inside them too.
- A `Node` holds `Symbol`, `Named`, `Extra`, the byte range `Start` to `End`, and `Next`, the index just past its own subtree.
- `nodes[at].Kids(nodes, at)` yields the index of each direct child.
- Slice `source[n.Start:n.End]` for a node's text.
- `lang.Scratch(source)` parses once with a parser the `Language` keeps, and returns a copy of every node of the tree and, as `Scan` does, whether it parsed; it serves one-off parses, such as a pattern's own source, and takes a lock, so keep `Scan` for the hot path.

## Builds without cgo

- treescan still compiles with `CGO_ENABLED=0`: `treescan.Available` is false and `Scan` returns nothing. Check `Available` before relying on results.
- go-tree-sitter also compiles tree-sitter's C runtime, so it cannot be linked into the same binary as treescan.

## Check changes

Run `scripts/check lint`, `test`, `coverage`, `decisions`, `github`, `chart` and `third-party` before a commit.
`chart` fails on your machine until `results.json` measures the newest release tag, while CI accepts any release tag it names, so a failing `chart` after a release asks for `scripts/bench.sh` on the benchmark machine, not a code change.
`scripts/bench.sh` reruns the comparison and rewrites `results.json`, `charts.json`, `assets/results-time.svg` and `assets/results-memory.svg`, and `scripts/walk-share.sh` measures the walk's share of a scan.
