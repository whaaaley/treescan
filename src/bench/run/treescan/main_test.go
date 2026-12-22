package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
	"github.com/whaaaley/treescan"
	"github.com/whaaaley/treescan/src/bench/run/runtest"
)

func TestRunner(t *testing.T) {
	runtest.Check(t, main)
}

func TestPanicsOnSourceThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	if err := os.WriteFile(path, []byte("package p\n\nfunc f( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, failure := runtest.Run(t, main, dir); fmt.Sprint(failure) != "scan failed on "+path || out != "" {
		t.Fatalf("printed %q, failure %v", out, failure)
	}
}

func TestParserOnlyScansWholeSources(t *testing.T) {
	parser := reflect.TypeFor[*treescan.Parser]()
	var methods []string
	for i := range parser.NumMethod() {
		methods = append(methods, parser.Method(i).Name)
	}
	if fmt.Sprint(methods) != "[Close Scan]" {
		t.Fatalf("the parser has %v: the README says it has no queries and reparses no edit", methods)
	}
}

func TestScanGivesOnlyTheNodesAskedFor(t *testing.T) {
	lang := treescan.Load(golang.Language())
	parser := treescan.NewParser(lang)
	defer parser.Close()
	source := []byte("package p\n\nvar a, b = f(1), 2\n")
	roots, descend := make([]bool, lang.Symbols()), make([]bool, lang.Symbols())
	for i := range roots {
		roots[i], descend[i] = lang.Name(uint16(i)) == "call_expression", true
	}
	nodes, ok := parser.Scan(source, roots, descend)
	if !ok || len(nodes) == 0 || int(nodes[0].Next) != len(nodes) {
		t.Fatalf("scanned %v, %v, want the call alone", nodes, ok)
	}
	for _, n := range nodes {
		if text := string(source[n.Start:n.End]); !strings.Contains("f(1)", text) {
			t.Fatalf("scanned %q, outside the call", text)
		}
	}
}
