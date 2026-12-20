package scan

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestKidsWalkOneLevel(t *testing.T) {
	lang := &Language{names: []string{"root", "a", "b"}, named: []bool{true, true, false}}
	nodes := []Node{{Symbol: 0, Next: 4}, {Symbol: 1, Next: 3}, {Symbol: 2, Next: 3}, {Symbol: 2, Next: 4}}
	var kids []string
	for kid := range nodes[0].Kids(nodes, 0) {
		kids = append(kids, lang.Name(nodes[kid].Symbol))
	}
	if !slices.Equal(kids, []string{"a", "b"}) || lang.Symbols() != 3 || !lang.Named(1) || lang.Named(2) {
		t.Fatalf("kids %q", kids)
	}
	for range nodes[0].Kids(nodes, 0) {
		break
	}
	n := testing.AllocsPerRun(10, func() {
		for range nodes[0].Kids(nodes, 0) {
		}
	})
	if n != 0 {
		t.Fatalf("Kids allocates %v times", n)
	}
}

func TestClosedParserIsSafe(t *testing.T) {
	p, source, roots, descend := scanCase()
	p.Close()
	p.Close()
	defer func() {
		if said, _ := recover().(string); !strings.Contains(said, "closed") {
			t.Errorf("a scan after Close: %q", said)
		}
	}()
	p.Scan(source, roots, descend)
}

func TestScanRefusesOversizeSource(t *testing.T) {
	for _, c := range []struct {
		length uint64
		want   bool
	}{{0, true}, {math.MaxUint32, true}, {math.MaxUint32 + 1, false}, {math.MaxUint64, false}} {
		if got := fits(c.length); got != c.want {
			t.Errorf("fits(%d) = %v, want %v", c.length, got, c.want)
		}
	}
}
