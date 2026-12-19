package laravel

const (
	msgNotLaravel = frameworkPackage + " is not installed"
	msgNotStatic  = "not an alias list that can be read without running it"
	msgNoAliases  = "no aliases entry"

	errReading  = "reading %s: %w"
	errParsing  = "parsing %s: %w"
	errExtra    = "decoding the extra of %s: %w"
	errIn       = "%s: %w"
	errAt       = "%s: %s: %w"
	errNoClass  = "finding %s: %w"
	errNoMethod = "%s: %s has no method %s"
)
