//go:build cgo

package scan

/*
#include "scan.h"
*/
import "C"

import (
	"math"
	"unsafe"
)

func (p *Parser) Scan(source []byte, roots, descend []bool) ([]Node, bool) {
	if p.s == nil {
		panic(scanClosed)
	}
	whole := roots == nil && descend == nil
	if !whole && (len(roots) != p.symbols || len(descend) != p.symbols) {
		panic("treescan: roots and descend must both be nil or both hold one entry for each of the language's Symbols()")
	}
	if uint64(len(source)) > math.MaxUint32 {
		return nil, false
	}
	var src *C.char
	if len(source) > 0 {
		src = (*C.char)(unsafe.Pointer(&source[0]))
	}
	var r, d *C.uint8_t
	if !whole {
		r, d = (*C.uint8_t)(unsafe.Pointer(&roots[0])), (*C.uint8_t)(unsafe.Pointer(&descend[0]))
	}
	if C.treescan_scan(p.s, src, C.uint32_t(len(source)), r, d) != 1 {
		return nil, false
	}
	if p.s.count == 0 {
		return nil, true
	}
	return unsafe.Slice((*Node)(unsafe.Pointer(p.s.recs)), int(p.s.count)), true
}
