package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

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
