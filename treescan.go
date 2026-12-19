package treescan

import "github.com/whaaaley/treescan/src/scan"

type (
	Language = scan.Language
	Node     = scan.Node
	Parser   = scan.Parser
)

const Available = scan.Available

var (
	Load      = scan.Load
	NewParser = scan.NewParser
)
