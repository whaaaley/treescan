package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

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
