//go:build !cgo

package scan

func (p *Parser) Scan(source []byte, roots, descend []bool) ([]Node, bool) { return nil, false }
