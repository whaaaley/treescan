//go:build cgo && unix && !(386 || arm || mips || mipsle)

package scan

import (
	"math"
	"syscall"
	"testing"
)

func TestScanRefusesOversizeSource(t *testing.T) {
	reserved, err := syscall.Mmap(-1, 0, math.MaxUint32+1, syscall.PROT_NONE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Skip("cannot reserve 4 GiB of address space:", err)
	}
	defer syscall.Munmap(reserved)
	p, _, roots, descend := scanCase()
	defer p.Close()
	if nodes, ok := p.Scan(reserved, roots, descend); ok || nodes != nil {
		t.Fatalf("a source one byte past tree-sitter's limit gave %d nodes and %v, want none and false", len(nodes), ok)
	}
	if n := testing.AllocsPerRun(10, func() { p.Scan(reserved, roots, descend) }); n != 0 {
		t.Fatalf("refusing an oversize source allocated %v times, want 0", n)
	}
	if _, ok := p.Scan([]byte("package a\n"), nil, nil); !ok {
		t.Fatal("the parser refused a short source after refusing an oversize one")
	}
}
