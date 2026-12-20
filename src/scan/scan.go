package scan

import (
	"math"
	"slices"
	"sync"
	"unsafe"
)

const scanClosed = "treescan: Scan on a closed Parser"

func fits(length uint64) bool { return length <= math.MaxUint32 }

type Node struct {
	Symbol uint16
	Named  bool
	Extra  bool
	Start  uint32
	End    uint32
	Next   uint32
}

type Language struct {
	pointer unsafe.Pointer
	names   []string
	named   []bool
	scratch struct {
		sync.Mutex
		parser *Parser
	}
}

func (l *Language) Symbols() int { return len(l.names) }

func (l *Language) Named(symbol uint16) bool { return l.named[symbol] }

func (n Node) Kids(nodes []Node, at int) func(yield func(int) bool) {
	return func(yield func(int) bool) {
		for i := at + 1; i < int(n.Next); i = int(nodes[i].Next) {
			if !yield(i) {
				return
			}
		}
	}
}

func (l *Language) Scratch(source []byte) ([]Node, bool) {
	l.scratch.Lock()
	defer l.scratch.Unlock()
	if l.scratch.parser == nil {
		l.scratch.parser = NewParser(l)
	}
	nodes, ok := l.scratch.parser.Scan(source, nil, nil)
	return slices.Clone(nodes), ok
}
