package composer

import "errors"

var (
	ErrFormat       = errors.New("not in the form Composer writes")
	errNotGenerated = errors.New("no generated autoload maps")
)

const (
	errReading       = "reading %s: %w"
	errDecoding      = "decoding %s: %w"
	errParsing       = "parsing %s: %w"
	errNotMap        = "%s does not return a constant array: %w"
	errEntry         = "%s: entry %q: %w"
	errVendorOutside = "vendor dir %s is outside the project"
)
