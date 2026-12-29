# Reference

[Start here](start.md)

Look things up here. To learn how to do something, see the pages listed in [Start here](start.md#what-next).

- [Language](#language)
- [Parser](#parser)
- [Node](#node)
- [Common problems](#common-problems)

## Language

| Call | Gives |
| --- | --- |
| `treescan.Load(pointer)` | the language, from what a grammar's `Language()` returns |
| `lang.Symbols()` | how many kinds of code it knows |
| `lang.Name(symbol)` | the name of a kind, such as `call_expression` |
| `lang.Named(symbol)` | whether the grammar names it, unlike a bracket |
| `lang.Scratch(source)` | a copy of the whole tree, and whether it parsed |

One language serves any number of parsers.

`Scratch` is for a single small source. It takes a lock, so use a parser for many files.

`Load` takes grammars built for tree-sitter ABI 13 to 15, and panics on others.

## Parser

| Call | Does |
| --- | --- |
| `treescan.NewParser(lang)` | makes a parser, for one goroutine |
| `p.Scan(source, roots, descend)` | parses, and gives the nodes and whether it parsed |
| `p.Close()` | frees its C memory |

- `roots` and `descend` are both nil, or both hold `lang.Symbols()` entries. Anything else panics.
- The nodes are valid until the next `Scan` or `Close`.
- `Scan` panics after `Close`.

## Node

| Field | Holds |
| --- | --- |
| `Symbol` | the kind of code |
| `Named` | whether the grammar names it |
| `Extra` | whether it can stand anywhere, as a comment can |
| `Start`, `End` | where its text is, in bytes |
| `Next` | the index just past everything inside it |

`n.Kids(nodes, at)` goes through the indexes of its direct children, where `at` is the node's own index.

## Common problems

**`Scan` gives false.** One of these holds:

- The source has a syntax error.
- The source is 4 GiB or longer.
- The program was built without a C compiler, or with `CGO_ENABLED=0`. `treescan.Available` is false then.

**`build constraints exclude all Go files` names a grammar.** Treescan builds without a C compiler, but the grammars don't. Install one, and leave `CGO_ENABLED` alone.

**The nodes changed.** Another `Scan` ran on that parser. [Copy what you keep](find-code.md#read-many-files).

**The program doesn't link beside go-tree-sitter.** Both bring tree-sitter's C code, so use one of them.

**`go get` on a grammar's `bindings/go` path gives a version that doesn't build.** Get the module's root, such as `github.com/tree-sitter/tree-sitter-go`.
