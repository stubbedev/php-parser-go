package consteval_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	unknown         = "unknown"
	returnedCases   = "returned.txt"
	lookupCases     = "lookups.txt"
	sourcePrefix    = token.TextOpenTag + " "
	lookupSource    = sourcePrefix + `return ['a' => 'x', 3 => 'y'];`
	quoted          = "%q"
	pathPrefix      = "path "
	partFormat      = "%s %q"
	partsPrefix     = "parts "
	listSeparator   = ", "
	itemArrow       = " => "
	arrayOpen       = "["
	arrayClose      = "]"
	errReturned     = "%s\n got %s\nwant %s"
	errNotEvaluated = "not evaluated"
	errLookup       = "Lookup(%q) = %s, want %s"
)

func show(v consteval.Value) string {
	switch v.Kind() {
	case consteval.String:
		s, _ := v.Text()
		return fmt.Sprintf(quoted, s)
	case consteval.Path:
		p, _ := v.Path()
		return pathPrefix + p
	case consteval.Int:
		n, _ := v.Int()
		return strconv.FormatInt(n, 10)
	case consteval.Bool:
		b, _ := v.Bool()
		return strconv.FormatBool(b)
	case consteval.Composite:
		parts, _ := v.Parts()
		out := make([]string, len(parts))
		for i, p := range parts {
			out[i] = fmt.Sprintf(partFormat, p.Kind, p.Text)
		}
		return partsPrefix + strings.Join(out, listSeparator)
	case consteval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			parts = append(parts, show(item.Key)+itemArrow+show(item.Value))
		}
		return arrayOpen + strings.Join(parts, listSeparator) + arrayClose
	}
	return v.Kind().String()
}

func returned(t *testing.T, src string) string {
	t.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Returned(tree, src, names.Resolve(tree, src))
	if !ok {
		return unknown
	}
	return show(v)
}

func TestReturned(t *testing.T) {
	for _, c := range casefile.Fixed(t, returnedCases, 2) {
		src, want := c[0], c[1]
		if got := returned(t, sourcePrefix+src); got != want {
			t.Errorf(errReturned, src, got, want)
		}
	}
}

func TestLookup(t *testing.T) {
	tree, err := parser.Parse(lookupSource, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Returned(tree, lookupSource, names.Resolve(tree, lookupSource))
	if !ok {
		t.Fatal(errNotEvaluated)
	}
	for _, c := range casefile.Fixed(t, lookupCases, 2) {
		key, want := c[0], c[1]
		got := unknown
		if item, ok := v.Lookup(key); ok {
			got = show(item)
		}
		if got != want {
			t.Errorf(errLookup, key, got, want)
		}
	}
}
