//go:build !cgo

package scan

func (p *Parser) Scan(source []byte, roots, descend []bool) ([]Node, bool) {
	if p.closed {
		panic(scanClosed)
	}
	return nil, false
}
