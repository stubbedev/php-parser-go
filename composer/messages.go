package composer

import "errors"

var (
	ErrFormat       = errors.New(msgFormat)
	ErrRule         = errors.New(msgRule)
	errNotGenerated = errors.New(msgNotGenerated)
)

const (
	msgFormat       = "not in the form Composer writes"
	msgNotGenerated = "no generated autoload maps"
	msgRule         = "not a rule Composer's ClassLoader accepts"
)

const (
	errReading      = "reading %s: %w"
	errDecoding     = "decoding %s: %w"
	errParsing      = "parsing %s: %w"
	errNotMap       = "%s does not return a constant array: %w"
	errEntry        = "%s: entry %q: %w"
	errNotAbsolute  = "project dir %s is not an absolute path"
	errPrefix       = "PSR-4 prefix %q does not end with a namespace separator: %w"
	errRelativeDir  = "dir %s of PSR-4 prefix %q is not an absolute path: %w"
	errRelativeFile = "file %s of class %s is not an absolute path: %w"
)
