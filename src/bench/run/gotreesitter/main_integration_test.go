package main

import (
	"testing"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
	"github.com/whaaaley/treescan/src/bench/run/runtest"
)

func TestRunner(t *testing.T) {
	runtest.Check(t, main)
}

func TestComparedRows(t *testing.T) {
	lang := grammars.GoLanguage()
	parser := gotreesitter.NewParser(lang)
	source := []byte("package p\n\nvar a = f(1)\n")
	tree, err := parser.Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	query, err := gotreesitter.NewQuery("(call_expression) @call", lang)
	if err != nil {
		t.Fatal(err)
	}
	if found := len(query.Execute(tree)); found != 1 {
		t.Fatalf("the query matched %d calls, want 1", found)
	}
	edited := []byte("package p\n\nvar a = f(12)\n")
	start, end := gotreesitter.Point{Row: 2, Column: 11}, gotreesitter.Point{Row: 2, Column: 12}
	tree.Edit(gotreesitter.InputEdit{StartByte: 22, OldEndByte: 22, NewEndByte: 23, StartPoint: start, OldEndPoint: start, NewEndPoint: end})
	again, err := parser.ParseIncremental(edited, tree)
	if err != nil {
		t.Fatal(err)
	}
	if again.RootNode().HasError() || int(again.RootNode().EndByte()) != len(edited) {
		t.Fatalf("parsed the edit as %s", again.RootNode().SExpr(lang))
	}
	broken, err := parser.Parse([]byte("package p\n\nfunc f( {\n"))
	if err != nil || !broken.RootNode().HasError() {
		t.Fatalf("a syntax error gave no tree marked with it: %v", err)
	}
}
