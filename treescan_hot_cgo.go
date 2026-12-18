//go:build cgo

package treescan

/*
#include "scan.h"
*/
import "C"

import "unsafe"

func (p *Parser) Scan(source []byte, roots, descend []bool) ([]Node, bool) {
	var src *C.char
	if len(source) > 0 {
		src = (*C.char)(unsafe.Pointer(&source[0]))
	}
	var r, d *C.uint8_t
	if roots != nil {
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
