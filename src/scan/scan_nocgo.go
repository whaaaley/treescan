//go:build !cgo

package scan

import "unsafe"

const Available = false

func Load(pointer unsafe.Pointer) *Language { return &Language{pointer: pointer} }

type Parser struct{ closed bool }

func NewParser(l *Language) *Parser { return &Parser{} }

func (p *Parser) Close() { p.closed = true }
