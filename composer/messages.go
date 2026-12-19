package composer

import "errors"

var (
	ErrFormat       = errors.New(msgFormat)
	errNotGenerated = errors.New(msgNotGenerated)
)

const (
	msgFormat       = "not in the form Composer writes"
	msgNotGenerated = "no generated autoload maps"
)

const (
	errReading     = "reading %s: %w"
	errDecoding    = "decoding %s: %w"
	errParsing     = "parsing %s: %w"
	errNotMap      = "%s does not return a constant array: %w"
	errEntry       = "%s: entry %q: %w"
	errNotAbsolute = "project dir %s is not an absolute path"
)
