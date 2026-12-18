//go:build !cgo

package treescan

import "testing"

func TestWithoutCgoNothingParses(t *testing.T) {
	p := NewParser(Load(nil))
	defer p.Close()
	if Available || Load(nil).Symbols() != 0 {
		t.Fatal("a build without cgo claims tree-sitter")
	}
	if _, ok := p.Scan([]byte("package p\n"), nil, nil); ok {
		t.Fatal("a build without cgo parsed")
	}
	if n := testing.AllocsPerRun(20, func() { NewParser(nil).Close() }); n != 0 {
		t.Fatalf("NewParser allocates %v times without cgo", n)
	}
}

func scanCase() (*Parser, []byte, []bool, []bool) {
	return NewParser(Load(nil)), []byte("package p\n"), nil, nil
}
