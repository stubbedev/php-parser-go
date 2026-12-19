package builtins_test

import (
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

func TestStubsParseCleanly(t *testing.T) {
	tree, err := parser.Parse(builtins.Source, token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := tree.Close(); err != nil {
			t.Error(err)
		}
	}()
	for _, e := range tree.Errors {
		t.Errorf("%v", e)
	}
}

func names[S interface{ Name() string }](seq func(func(S) bool)) []string {
	var out []string
	for s := range seq {
		out = append(out, s.Name())
	}
	return out
}

func TestTable(t *testing.T) {
	table := builtins.Table()
	classes, functions, constants := names(table.Classes()), names(table.Functions()), names(table.Constants())
	for _, c := range []struct {
		what string
		have []string
		want string
	}{
		{"class", classes, "Exception"},
		{"interface", classes, "ArrayAccess"},
		{"namespaced class", classes, `Random\Randomizer`},
		{"enum", classes, `Random\IntervalBoundary`},
		{"function", functions, "strlen"},
		{"constant", constants, "PHP_EOL"},
		{"constant", constants, "E_ALL"},
	} {
		if !slices.Contains(c.have, c.want) {
			t.Errorf("no %s %s", c.what, c.want)
		}
	}
	for _, keyword := range []string{"exit", "die"} {
		if slices.Contains(functions, keyword) {
			t.Errorf("%s is a language construct, not a function", keyword)
		}
	}
	for c := range table.Classes() {
		if c.Name() != "Exception" {
			continue
		}
		var methods []string
		for m := range c.Members() {
			if m.Kind() == symbols.Method {
				methods = append(methods, m.Name())
			}
		}
		if !slices.Contains(methods, "getMessage") {
			t.Errorf("Exception methods %q", methods)
		}
	}
	if builtins.PHPVersion == "" || !slices.Contains(builtins.Extensions(), "Core") {
		t.Errorf("PHP %q with %q", builtins.PHPVersion, builtins.Extensions())
	}
}
