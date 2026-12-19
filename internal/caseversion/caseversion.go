package caseversion

import (
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	Latest     = "latest"
	errVersion = "case version %q: %v"
	errReads   = "case version %q reads as PHP %s"
)

func Read(tb testing.TB, field string) token.Version {
	tb.Helper()
	if field == Latest {
		return token.Latest
	}
	v, err := token.ParseVersion(field)
	if err != nil {
		tb.Fatalf(errVersion, field, err)
	}
	if v.String() != field {
		tb.Fatalf(errReads, field, v)
	}
	return v
}
