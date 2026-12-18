//go:build !cgo

package treescan

import "unsafe"

const Available = false

func Load(pointer unsafe.Pointer) *Language { return &Language{pointer: pointer} }

type Parser struct{}

func NewParser(l *Language) *Parser { return &Parser{} }

func (p *Parser) Close() {}
