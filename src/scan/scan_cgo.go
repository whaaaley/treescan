//go:build cgo

package scan

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/tree-sitter/include -I${SRCDIR}/../../third_party/tree-sitter/src -I${SRCDIR}/../../third_party/tree-sitter -I${SRCDIR} -std=c11 -O2 -D_POSIX_C_SOURCE=200112L -D_DEFAULT_SOURCE
#include "scan.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

const Available = true

func Load(pointer unsafe.Pointer) *Language {
	lang := (*C.TSLanguage)(pointer)
	if v := C.ts_language_abi_version(lang); v < C.TREE_SITTER_MIN_COMPATIBLE_LANGUAGE_VERSION || v > C.TREE_SITTER_LANGUAGE_VERSION {
		panic(fmt.Sprintf("treescan: the grammar's ABI version is %d, and this tree-sitter runtime loads %d to %d", v, C.TREE_SITTER_MIN_COMPATIBLE_LANGUAGE_VERSION, C.TREE_SITTER_LANGUAGE_VERSION))
	}
	count := int(C.ts_language_symbol_count(lang))
	l := &Language{pointer: pointer, names: make([]string, count), named: make([]bool, count)}
	for i := range count {
		sym := C.TSSymbol(i)
		l.names[i] = C.GoString(C.ts_language_symbol_name(lang, sym))
		l.named[i] = C.ts_language_symbol_type(lang, sym) == C.TSSymbolTypeRegular
	}
	return l
}

type Parser struct {
	s       *C.treescan_scan_t
	symbols int
}

func NewParser(l *Language) *Parser {
	return &Parser{s: C.treescan_new((*C.TSLanguage)(l.pointer)), symbols: l.Symbols()}
}

func (p *Parser) Close() {
	if p.s != nil {
		C.treescan_free(p.s)
		p.s = nil
	}
}
