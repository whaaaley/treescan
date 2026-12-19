package main

import (
	"fmt"
	"os"
	"path/filepath"

	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/whaaaley/treescan"
)

func main() {
	lang := treescan.Load(golang.Language())
	roots := make([]bool, lang.Symbols())
	descend := make([]bool, lang.Symbols())
	call := -1
	for sym := range lang.Symbols() {
		descend[sym] = true
		if lang.Named(uint16(sym)) && lang.Name(uint16(sym)) == "call_expression" {
			roots[sym], call = true, sym
		}
	}
	p := treescan.NewParser(lang)
	defer p.Close()
	count := 0
	for _, path := range files(os.Args[1]) {
		source, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		nodes, ok := p.Scan(source, roots, descend)
		if !ok {
			panic("scan failed on " + path)
		}
		for at := 0; at < len(nodes); at = int(nodes[at].Next) {
			if int(nodes[at].Symbol) == call {
				count++
			}
		}
	}
	fmt.Println(count)
}

func files(dir string) []string {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		panic(err)
	}
	return paths
}
