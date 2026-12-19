package wordpress

const (
	errReading  = "reading %s: %w"
	errParsing  = "parsing %s: %w"
	errEmbedded = "reading the embedded %s: %w"
	errGlobal   = "converting the embedded type of global $%s: %w"
)
