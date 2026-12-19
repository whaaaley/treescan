package scan

import (
	"strings"
	"testing"
)

var charted = []byte("package sample\n" + strings.Repeat("var example = \"text naming panic and Fatal and Print\"\n", 40))

func TestScanAllocatesNothing(t *testing.T) {
	p, source, roots, descend := scanCase()
	defer p.Close()
	p.Scan(source, roots, descend)
	if n := testing.AllocsPerRun(20, func() { p.Scan(source, roots, descend) }); n != 0 {
		t.Fatalf("Scan allocates %v times", n)
	}
}

func TestNameAllocatesNothing(t *testing.T) {
	l := &Language{names: []string{"end", "identifier"}}
	if n := testing.AllocsPerRun(100, func() { l.Name(1) }); n != 0 || l.Name(1) != "identifier" {
		t.Fatalf("Name allocates %v times", n)
	}
}

func BenchmarkScan(b *testing.B) {
	p, _, roots, descend := scanCase()
	defer p.Close()
	b.ReportAllocs()
	for b.Loop() {
		p.Scan(charted, roots, descend)
	}
}

func BenchmarkParse(b *testing.B) {
	p, _, roots, _ := scanCase()
	defer p.Close()
	none := make([]bool, len(roots))
	b.ReportAllocs()
	for b.Loop() {
		p.Scan(charted, none, none)
	}
}
