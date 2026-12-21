package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, dir string) (out string, failure any) {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout, args := os.Stdout, os.Args
	os.Stdout, os.Args = file, []string{"runner", dir}
	defer func() {
		os.Stdout, os.Args = stdout, args
		failure = recover()
		text, _ := os.ReadFile(file.Name())
		out = string(text)
		file.Close()
	}()
	main()
	return
}

func TestCountsEveryCall(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nfunc f() { g(); h(i()) }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, failure := run(t, dir); failure != nil || out != "3\n" {
		t.Fatalf("printed %q, failure %v", out, failure)
	}
}

func TestPanicsOnAFileItCannotRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "a.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, failure := run(t, dir); failure == nil || out != "" {
		t.Fatalf("printed %q, failure %v", out, failure)
	}
}

func TestPanicsOnAFolderNameThatIsNoPattern(t *testing.T) {
	if out, failure := run(t, "["); !strings.Contains(fmt.Sprint(failure), "syntax error in pattern") || out != "" {
		t.Fatalf("printed %q, failure %v", out, failure)
	}
}

func TestPanicsOnSourceThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.go")
	if err := os.WriteFile(path, []byte("package p\n\nfunc f( {\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, failure := run(t, dir); fmt.Sprint(failure) != "scan failed on "+path || out != "" {
		t.Fatalf("printed %q, failure %v", out, failure)
	}
}
