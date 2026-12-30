package main

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/whaaaley/treescan/src/bench/run/runtest"
)

func TestRunner(t *testing.T) {
	runtest.Check(t, main)
}

func TestComparedRows(t *testing.T) {
	lang := tree_sitter.NewLanguage(golang.Language())
	parser := tree_sitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(lang); err != nil {
		t.Fatal(err)
	}
	source := []byte("package p\n\nvar a = f(1)\n")
	tree := parser.Parse(source, nil)
	defer tree.Close()
	query, failure := tree_sitter.NewQuery(lang, "(call_expression) @call")
	if failure != nil {
		t.Fatal(failure)
	}
	defer query.Close()
	cursor := tree_sitter.NewQueryCursor()
	defer cursor.Close()
	matches := cursor.Matches(query, tree.RootNode(), source)
	if matches.Next() == nil || matches.Next() != nil {
		t.Fatal("the query did not match the one call")
	}
	edited := []byte("package p\n\nvar a = f(12)\n")
	start, end := tree_sitter.Point{Row: 2, Column: 11}, tree_sitter.Point{Row: 2, Column: 12}
	tree.Edit(&tree_sitter.InputEdit{StartByte: 22, OldEndByte: 22, NewEndByte: 23, StartPosition: start, OldEndPosition: start, NewEndPosition: end})
	again := parser.Parse(edited, tree)
	defer again.Close()
	if again.RootNode().HasError() || int(again.RootNode().EndByte()) != len(edited) {
		t.Fatalf("parsed the edit as %s", again.RootNode().ToSexp())
	}
	broken := parser.Parse([]byte("package p\n\nfunc f( {\n"), nil)
	defer broken.Close()
	if !broken.RootNode().HasError() {
		t.Fatal("a syntax error gave no tree marked with it")
	}
}
