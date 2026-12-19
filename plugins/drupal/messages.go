package drupal

const (
	errNoDrupal = "no Drupal core"
	errNoRoot   = "finding the Drupal root of %s: %w"
	errWalking  = "walking %s: %w"
	errReading  = "reading %s: %w"
	errParsing  = "parsing %s: %w"
	errServices = "%s:%d: %w"
	errSyntax   = "unexpected %q"
)
