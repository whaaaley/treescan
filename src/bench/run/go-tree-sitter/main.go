package main

import (
	"fmt"
	"os"
	"path/filepath"

	sitter "github.com/tree-sitter/go-tree-sitter"
	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

func main() {
	parser := sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(sitter.NewLanguage(golang.Language())); err != nil {
		panic(err)
	}
	paths, err := filepath.Glob(filepath.Join(os.Args[1], "*.go"))
	if err != nil {
		panic(err)
	}
	count := 0
	for _, path := range paths {
		source, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		tree := parser.Parse(source, nil)
		cursor := tree.Walk()
		for {
			if n := cursor.Node(); n.IsNamed() && n.Kind() == "call_expression" {
				count++
			}
			if cursor.GotoFirstChild() || cursor.GotoNextSibling() {
				continue
			}
			for cursor.GotoParent() && !cursor.GotoNextSibling() {
			}
			if cursor.Depth() == 0 {
				break
			}
		}
		cursor.Close()
		tree.Close()
	}
	fmt.Println(count)
}
