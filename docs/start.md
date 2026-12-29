# Start here

Treescan is a Go library that reads source code, and hands back only the parts you ask for.

## 1. Add it

You need [Go](https://go.dev/dl/) 1.21 or later, and a C compiler. In a new folder:

```sh
go mod init example
go get github.com/whaaaley/treescan github.com/tree-sitter/tree-sitter-go
```

The second module is the grammar for Go. Each language has its own.

## 2. Find the calls

Save this as `main.go`:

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

	roots := make([]bool, lang.Symbols())
	descend := make([]bool, lang.Symbols())
	for s := range lang.Symbols() {
		roots[s] = lang.Name(uint16(s)) == "call_expression"
		descend[s] = true
	}

	source := []byte("package main\n\nfunc main() {\n\tgreet(name())\n\tstop()\n}\n")
	nodes, ok := p.Scan(source, roots, descend)
	if !ok {
		fmt.Println("not parsed")
		return
	}
	for at := 0; at < len(nodes); at = int(nodes[at].Next) {
		n := nodes[at]
		fmt.Println(string(source[n.Start:n.End]))
	}
}
```

```sh
go run .
```

```
greet(name())
stop()
```

A call inside another, here `name()`, comes with the outer one. [Find code](find-code.md#find-the-ones-inside-too) shows how to list it too.

## 3. Know what it did

| Name | Is |
| --- | --- |
| `lang` | the grammar, loaded once |
| `p` | a parser, which keeps its memory from file to file |
| `roots` | which kinds of code you want back, here `call_expression` |
| `descend` | which kinds to look inside, here all of them |
| `nodes` | what was found, as one flat list |

## What next

| I want to | Read |
| --- | --- |
| choose what comes back, and read it | [Find code](find-code.md) |
| look something up, or know why nothing came back | [Reference](reference.md) |
| time treescan | [Run the benchmarks](run-the-benchmarks.md) |
