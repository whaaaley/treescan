//go:build !cgo

package treescan

func (p *Parser) Scan(source []byte, roots, descend []bool) ([]Node, bool) { return nil, false }
