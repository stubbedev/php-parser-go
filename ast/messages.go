package ast

const (
	ClosedMessage          = "ast: syntax tree used after Close"
	msgListIndexOutOfRange = "ast: list index %d out of range [0,%d)"
	msgNodeOutOfRange      = "ast: node %d out of range [0,%d)"
	msgListsInterleaved    = "ast: list %d used while list %d is open"
	msgGraftOutside        = "ast: grafted subtree refers to %d outside [%d,%d)"

	errAllocatingTree = "allocating a syntax tree of %d nodes: %w"
	errFreeingTree    = "freeing the syntax tree: %w"
	errFreeingBuilder = "freeing a syntax tree builder: %w"
	errAddingNodes    = "adding %d nodes: %w"
	errAddingWords    = "adding %d words of node data: %w"
	errAddingDoc      = "adding a doc comment: %w"

	errEncoding            = "writing a syntax tree of %d nodes: %w"
	errDecodingHeader      = "reading a syntax tree header: %w"
	errDecodingDiagnostics = "reading %d bytes of diagnostics: %w"
	errDecodingTree        = "reading a syntax tree of %d nodes: %w"
	errShortRead           = "%w: %w"
	errNotEncoded          = "not an encoded syntax tree: %w"
	errByteOrder           = "written in another byte order: %w"
	errFormat              = "format %d, want %d: %w"
	errHeaderChecksum      = "header checksum mismatch: %w"
	errBodyChecksum        = "checksum mismatch: %w"
	errSchema              = "written by another build: %w"
	errVersion             = "parsed for PHP %s, want %s: %w"
	errMode                = "parsed in mode %d, want %d: %w"
	errSource              = "parsed from other source: %w"
)
