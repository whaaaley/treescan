module github.com/whaaaley/treescan/src/bench

go 1.27.4

require (
	github.com/odvcencio/gotreesitter v0.59.0
	github.com/tree-sitter/go-tree-sitter v0.25.0
	github.com/tree-sitter/tree-sitter-go v0.25.0
	github.com/whaaaley/treescan v0.0.0
)

require github.com/mattn/go-pointer v0.0.1 // indirect

replace github.com/whaaaley/treescan => ../..
