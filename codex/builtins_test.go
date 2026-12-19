package codex_test

import (
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	builtinCases    = "builtins.txt"
	builtinsGolden  = "testdata/builtins.golden"
	builtinClass    = "class"
	builtinFunction = "function"
	errNoFunction   = "function %s is not in the codebase"
	errBuiltinKind  = "unknown builtin kind %q"
)

func TestBuiltins(t *testing.T) {
	cb := codex.New(project.New(nil, token.Latest), token.Latest)
	var d description
	for _, c := range casefile.Fixed(t, builtinCases, 2) {
		switch kind, name := c[0], c[1]; kind {
		case builtinClass:
			k, ok := cb.Class(name)
			if !ok {
				t.Fatalf(errNoClass, name)
			}
			d.class(k.Decl())
		case builtinFunction:
			fn, ok := cb.Function(name)
			if !ok {
				t.Fatalf(errNoFunction, name)
			}
			d.member(token.TextNone, lineFunction, fn)
		default:
			t.Fatalf(errBuiltinKind, kind)
		}
	}
	golden(t, builtinsGolden, strings.Join(d, newline)+newline)
}
