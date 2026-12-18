package ast

const (
	ClosedMessage          = "ast: syntax tree used after Close"
	msgListIndexOutOfRange = "ast: list index %d out of range [0,%d)"
	msgNodeOutOfRange      = "ast: node %d out of range [0,%d)"
	msgListsInterleaved    = "ast: list %d used while list %d is open"

	errAllocatingTree = "allocating a syntax tree of %d nodes: %w"
	errFreeingTree    = "freeing the syntax tree: %w"
	errFreeingBuilder = "freeing a syntax tree builder: %w"
	errAddingNode     = "adding a %s node: %w"
	errAddingWords    = "adding %d words of node data: %w"
	errAddingDoc      = "adding a doc comment: %w"
)
