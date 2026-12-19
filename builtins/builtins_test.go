package builtins_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

func TestStubsParseCleanly(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		tree, err := parser.Parse(builtins.Source(v), v)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range tree.Errors {
			t.Errorf("PHP %s: %v", v, e)
		}
		if err := tree.Close(); err != nil {
			t.Error(err)
		}
	}
}

func names[S interface{ Name() string }](seq func(func(S) bool)) []string {
	var out []string
	for s := range seq {
		out = append(out, s.Name())
	}
	return out
}

func TestTables(t *testing.T) {
	for _, c := range []struct {
		what     string
		have     func(*symbols.Table) []string
		name     string
		from, to token.Version
	}{
		{"class", classes, "Exception", token.PHP74, token.Latest},
		{"interface", classes, "Stringable", token.PHP80, token.Latest},
		{"enum", classes, `Random\IntervalBoundary`, token.PHP83, token.Latest},
		{"function", functions, "strlen", token.PHP74, token.Latest},
		{"function", functions, "str_contains", token.PHP80, token.Latest},
		{"removed function", functions, "each", token.PHP74, token.PHP74},
		{"constant", constants, "E_ALL", token.PHP74, token.Latest},
		{"host constant", constants, "PHP_EOL", token.PHP74, token.Latest},
	} {
		for v := token.PHP74; v <= token.Latest; v++ {
			want := v >= c.from && v <= c.to
			if got := slices.Contains(c.have(builtins.Table(v)), c.name); got != want {
				t.Errorf("PHP %s has %s %s: %t, want %t", v, c.what, c.name, got, want)
			}
		}
	}
	for v := token.PHP74; v <= token.Latest; v++ {
		if !slices.Contains(builtins.Extensions(v), "Core") || !strings.HasPrefix(builtins.Release(v), v.String()+".") {
			t.Errorf("PHP %s stubs come from PHP %s with %q", v, builtins.Release(v), builtins.Extensions(v))
		}
	}
}

func TestHostConstantsHaveNoValue(t *testing.T) {
	for c := range builtins.Table(token.Latest).Constants() {
		switch c.Name() {
		case "PHP_EOL", "PHP_OS", "DIRECTORY_SEPARATOR":
			if len(c.Parts()) != 1 || c.Parts()[0].Text != "UNKNOWN" {
				t.Errorf("%s = %v, which differs between hosts", c.Name(), c.Parts())
			}
		case "E_ALL":
			if len(c.Parts()) != 1 || c.Parts()[0].Text == "UNKNOWN" {
				t.Errorf("E_ALL = %v", c.Parts())
			}
		}
	}
}

func TestKeywordsAreNotFunctions(t *testing.T) {
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, keyword := range []string{"exit", "die"} {
			if slices.Contains(functions(builtins.Table(v)), keyword) {
				t.Errorf("PHP %s: %s is a language construct, not a function", v, keyword)
			}
		}
	}
}

func classes(t *symbols.Table) []string   { return names(t.Classes()) }
func functions(t *symbols.Table) []string { return names(t.Functions()) }
func constants(t *symbols.Table) []string { return names(t.Constants()) }
