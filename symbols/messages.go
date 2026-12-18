package symbols

const (
	errEncoding       = "writing a symbol table of %d classes: %w"
	errDecodingHeader = "reading a symbol table header: %w"
	errDecodingBody   = "reading %d bytes of symbols: %w"
	errBodyChecksum   = "checksum mismatch: %w"
)
