//go:build cgo

package scan

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unsafe"

	golang "github.com/tree-sitter/tree-sitter-go/bindings/go"
)

var goLanguage = Load(golang.Language())

func TestScanHandsBackMarkedSubtrees(t *testing.T) {
	if !Available {
		t.Fatal("cgo build reports no tree-sitter")
	}
	lang := goLanguage
	roots := make([]bool, lang.Symbols())
	descend := make([]bool, lang.Symbols())
	for sym := range lang.Symbols() {
		name := lang.Name(uint16(sym))
		roots[sym] = name == "call_expression" && lang.Named(uint16(sym))
		descend[sym] = name != "interpreted_string_literal"
	}
	p := NewParser(lang)
	defer p.Close()
	source := []byte("package p\nvar x = f(g(1), \"h(2)\")\nvar y = k()\n")
	nodes, ok := p.Scan(source, roots, descend)
	if !ok {
		t.Fatal("did not parse")
	}
	var tops, calls []string
	for at := 0; at < len(nodes); at = int(nodes[at].Next) {
		tops = append(tops, string(source[nodes[at].Start:nodes[at].End]))
	}
	for _, node := range nodes {
		if roots[node.Symbol] {
			calls = append(calls, string(source[node.Start:node.End]))
		}
	}
	if !slices.Equal(tops, []string{`f(g(1), "h(2)")`, "k()"}) || !slices.Equal(calls, []string{`f(g(1), "h(2)")`, "g(1)", "k()"}) {
		t.Fatalf("top calls %q, all calls %q", tops, calls)
	}
	if nodes, ok := p.Scan([]byte("package p\n"), roots, descend); !ok || nodes != nil {
		t.Fatalf("no calls: %v %v", nodes, ok)
	}
	if nodes, ok := p.Scan(nil, roots, descend); !ok || nodes != nil {
		t.Fatal("an empty source is an empty Go file")
	}
}

func TestScanMarksNamedAndExtraNodesAndPassesOverExtraOnes(t *testing.T) {
	p, _, roots, descend := scanCase()
	defer p.Close()
	for sym := range goLanguage.Symbols() {
		roots[sym] = roots[sym] || goLanguage.Name(uint16(sym)) == "comment"
	}
	source := []byte("package p\nvar x = f(1, /* c */ 2)\nfunc g() {\n\t/* d */\n}\n")
	nodes, ok := p.Scan(source, roots, descend)
	if !ok {
		t.Fatal("did not parse")
	}
	var tops []string
	for at := 0; at < len(nodes); at = int(nodes[at].Next) {
		tops = append(tops, string(source[nodes[at].Start:nodes[at].End]))
	}
	if !slices.Equal(tops, []string{"f(1, /* c */ 2)"}) {
		t.Fatalf("roots %q, want the call alone, since a comment inside a body is passed over", tops)
	}
	flags := map[string][2]bool{}
	for _, node := range nodes {
		flags[string(source[node.Start:node.End])] = [2]bool{node.Named, node.Extra}
	}
	want := map[string][2]bool{"f(1, /* c */ 2)": {true, false}, "f": {true, false}, "(": {false, false}, "/* c */": {true, true}}
	for text, named := range want {
		if got, found := flags[text]; !found || got != named {
			t.Errorf("%q: copied %v, named and extra %v, want %v", text, found, got, named)
		}
	}
}

func TestScanSearchesOnlyTheSubtreesDescendMarks(t *testing.T) {
	p, _, roots, descend := scanCase()
	defer p.Close()
	for sym := range goLanguage.Symbols() {
		descend[sym] = goLanguage.Name(uint16(sym)) != "function_declaration"
	}
	source := []byte("package p\nvar x = f()\nfunc g() { h() }\n")
	nodes, ok := p.Scan(source, roots, descend)
	var calls []string
	for at := 0; at < len(nodes); at = int(nodes[at].Next) {
		calls = append(calls, string(source[nodes[at].Start:nodes[at].End]))
	}
	if !ok || !slices.Equal(calls, []string{"f()"}) {
		t.Fatalf("calls %q, want only the one outside the function Scan may not descend into", calls)
	}
}

func TestScanCrossesIntoCOnce(t *testing.T) {
	p, source, roots, descend := scanCase()
	defer p.Close()
	before := runtime.NumCgoCall()
	_, ok := p.Scan(source, roots, descend)
	if crossed := runtime.NumCgoCall() - before; !ok || crossed != 1 {
		t.Fatalf("a scan parsed %v and crossed into C %d times, want a parse and one crossing", ok, crossed)
	}
}

func TestScratchCopiesTheWholeTree(t *testing.T) {
	source := []byte("package p\nvar x = f(1)\n")
	nodes, ok := goLanguage.Scratch(source)
	if !ok || goLanguage.Name(nodes[0].Symbol) != "source_file" || int(nodes[0].Next) != len(nodes) {
		t.Fatalf("scratch: %v %v", ok, nodes)
	}
	if _, ok := goLanguage.Scratch([]byte("package p\nfunc (")); ok {
		t.Fatal("a broken source parsed")
	}
	if n := testing.AllocsPerRun(20, func() { goLanguage.Scratch(source) }); n != 1 {
		t.Fatalf("Scratch allocates %v times, want 1 for its copy", n)
	}
	found := false
	for sym := range goLanguage.Symbols() {
		found = found || goLanguage.Name(uint16(sym)) == "call_expression" && goLanguage.Named(uint16(sym))
	}
	if !found {
		t.Fatal("call_expression is not a named symbol")
	}
}

func TestScanWalksDeepSourceOffTheStack(t *testing.T) {
	const depth = 1_000_000
	source := []byte("package p\nvar x = " + strings.Repeat("(", depth) + "f(1)" + strings.Repeat(")", depth) + "\n")
	p, _, roots, descend := scanCase()
	defer p.Close()
	nodes, ok := p.Scan(source, roots, descend)
	if !ok || len(nodes) == 0 || string(source[nodes[0].Start:nodes[0].End]) != "f(1)" || int(nodes[0].Next) != len(nodes) {
		t.Fatalf("scan: %v, %d nodes", ok, len(nodes))
	}
	tree, ok := goLanguage.Scratch(source)
	if !ok || len(tree) < 3*depth || int(tree[0].Next) != len(tree) {
		t.Fatalf("scratch: %v, %d nodes", ok, len(tree))
	}
}

func TestScanRefusesMasksOfTheWrongLength(t *testing.T) {
	p, source, roots, descend := scanCase()
	defer p.Close()
	short, long := make([]bool, len(roots)-1), make([]bool, len(roots)+1)
	for _, c := range [][2][]bool{{short, descend}, {roots, short}, {long, long}, {{}, {}}, {roots, nil}, {nil, descend}} {
		func() {
			defer func() {
				if said, _ := recover().(string); !strings.Contains(said, "Symbols()") {
					t.Errorf("%d roots and %d descend: %q", len(c[0]), len(c[1]), said)
				}
			}()
			p.Scan(source, c[0], c[1])
		}()
	}
}

func TestLoadAcceptsEveryCompatibleGrammar(t *testing.T) {
	for _, version := range []uint32{13, 14, 15} {
		grammar := [4]uint32{version}
		if lang := Load(unsafe.Pointer(&grammar)); lang.Symbols() != 0 {
			t.Errorf("version %d loaded %d symbols from a grammar holding none", version, lang.Symbols())
		}
	}
}

func TestLoadRefusesIncompatibleGrammar(t *testing.T) {
	for _, version := range []uint32{12, 16} {
		grammar := [4]uint32{version}
		func() {
			defer func() {
				want := fmt.Sprintf("treescan: the grammar's ABI version is %d, and this tree-sitter runtime loads 13 to 15", version)
				if said, _ := recover().(string); said != want {
					t.Errorf("Load said %q, want %q", said, want)
				}
			}()
			Load(unsafe.Pointer(&grammar))
		}()
	}
}

func scanCase() (*Parser, []byte, []bool, []bool) {
	lang := goLanguage
	roots := make([]bool, lang.Symbols())
	descend := make([]bool, lang.Symbols())
	for sym := range lang.Symbols() {
		roots[sym] = lang.Name(uint16(sym)) == "call_expression"
		descend[sym] = true
	}
	return NewParser(lang), []byte("package p\nvar x = f(g(1))\n"), roots, descend
}
