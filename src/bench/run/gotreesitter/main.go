package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
)

func main() {
	lang := grammars.GoLanguage()
	parser := gotreesitter.NewParser(lang)
	paths, err := filepath.Glob(filepath.Join(os.Args[1], "*.go"))
	if err != nil {
		panic(err)
	}
	count := 0
	var walk func(n *gotreesitter.Node)
	walk = func(n *gotreesitter.Node) {
		if n.IsNamed() && n.Type(lang) == "call_expression" {
			count++
		}
		for i := range n.ChildCount() {
			walk(n.Child(i))
		}
	}
	for _, path := range paths {
		source, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		tree, err := parser.Parse(source)
		if err != nil {
			panic(err)
		}
		walk(tree.RootNode())
		tree.Release()
	}
	fmt.Println(count)
}
