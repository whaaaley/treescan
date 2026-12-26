package runtest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func Run(t *testing.T, main func(), dir string) (out string, failure any) {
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
		text, err := os.ReadFile(file.Name())
		if err != nil {
			t.Error(err)
		}
		out = string(text)
		file.Close()
	}()
	main()
	return
}

func Check(t *testing.T, main func()) {
	t.Helper()
	t.Run("counts every call", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package p\n\nfunc f() { g(); h(i()) }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, failure := Run(t, main, dir); failure != nil || out != "3\n" {
			t.Fatalf("printed %q, failure %v", out, failure)
		}
	})

	t.Run("panics on a file it cannot read", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, "a.go"), 0o755); err != nil {
			t.Fatal(err)
		}
		if out, failure := Run(t, main, dir); failure == nil || out != "" {
			t.Fatalf("printed %q, failure %v", out, failure)
		}
	})

	t.Run("panics on a folder name that is no pattern", func(t *testing.T) {
		if out, failure := Run(t, main, "["); !strings.Contains(fmt.Sprint(failure), "syntax error in pattern") || out != "" {
			t.Fatalf("printed %q, failure %v", out, failure)
		}
	})
}
