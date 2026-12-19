package phpdoc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	typeCases  = "types.txt"
	tagCases   = "tags.txt"
	errorCases = "errors.txt"
	tagStart   = "/** "
	returnTag  = tagStart + "@return "
	commentEnd = " */"

	fieldType        = "type"
	fieldBound       = "bound"
	fieldDefault     = "default"
	fieldFrom        = "from"
	fieldVar         = "var"
	fieldIdent       = "ident"
	fieldAlias       = "alias"
	fieldDesc        = "desc"
	describeKind     = "%s"
	describePrefix   = " prefix=%d"
	describeType     = " %s=%s"
	describeSpan     = " %s=%q"
	describeFlags    = " flags=%d"
	describeVariance = " variance=%d"

	proseSummary     = "Sums the values.\nOver two lines."
	proseDescription = "The description, with **bold**\nand more.\n\nAnother paragraph."
	proseParam       = `param type=array{a: int, b: int} var="$values" desc="all of them"`
	proseReturn      = `return type=int`

	accessorsDoc     = "/** @return ($x is not int ? array{a?: A} : callable(B $b=): C) */"
	accessorsSubject = "$x"
	accessorsKey     = "a"
	accessorsValue   = "A"
	accessorsReturn  = "C"
	accessorsParam   = "B"
	accessorsName    = "$b"

	errReturnType  = "%s: %v"
	errType        = "%s: %s %s, want %s %s"
	errTagCount    = "%s: %d tags, errors %v"
	errTag         = "%s:\n got %s\nwant %s"
	errSummary     = "summary %q, want %q"
	errDescription = "description %q, want %q"
	errTags        = "%d tags, errors %v"
	errDescribed   = "got %s, want %s"
	errErrors      = "%s: errors %v, want %s"
	errAbsentBound = "absent bound: %s %q"
	errCondition   = "condition %q is %q"
	errShapeItems  = "shape items %v"
	errCallable    = "callable %s"
	errParam       = "param %s"
	errConditional = "a conditional has no inner type or elements"
)

func parse(src string) *phpdoc.Doc {
	var d phpdoc.Doc
	d.Parse(src, ast.Span{End: uint32(len(src))})
	return &d
}

func returnType(t *testing.T, typ string) phpdoc.Type {
	t.Helper()
	d := parse(returnTag + typ + commentEnd)
	if len(d.Errors) > 0 {
		t.Fatalf(errReturnType, typ, d.Errors)
	}
	return d.Tags[0].Type
}

func TestTypes(t *testing.T) {
	for _, c := range casefile.Fixed(t, typeCases, 3) {
		src, want, kind := c[0], c[1], c[2]
		typ := returnType(t, src)
		if got := typ.String(); got != want || typ.Kind().String() != kind {
			t.Errorf(errType, src, typ.Kind(), got, kind, want)
		}
	}
}

func describe(d *phpdoc.Doc, src string, tag *phpdoc.Tag) string {
	var b strings.Builder
	fmt.Fprintf(&b, describeKind, tag.Kind)
	if tag.Prefix != phpdoc.NoPrefix {
		fmt.Fprintf(&b, describePrefix, tag.Prefix)
	}
	for _, f := range []struct {
		name string
		typ  phpdoc.Type
	}{{fieldType, tag.Type}, {fieldBound, tag.Bound}, {fieldDefault, tag.Default}, {fieldFrom, tag.From}} {
		if !f.typ.IsNil() {
			fmt.Fprintf(&b, describeType, f.name, f.typ)
		}
	}
	for _, f := range []struct {
		name string
		span ast.Span
	}{{fieldVar, tag.Variable}, {fieldIdent, tag.Ident}, {fieldAlias, tag.Alias}, {fieldDesc, tag.Description}} {
		if f.span.End > 0 {
			fmt.Fprintf(&b, describeSpan, f.name, f.span.Text(src))
		}
	}
	if tag.Flags != 0 {
		fmt.Fprintf(&b, describeFlags, tag.Flags)
	}
	if tag.Variance != phpdoc.Invariant {
		fmt.Fprintf(&b, describeVariance, tag.Variance)
	}
	return b.String()
}

func TestTags(t *testing.T) {
	for _, c := range casefile.Fixed(t, tagCases, 2) {
		tag, want := c[0], c[1]
		src := tagStart + tag + commentEnd
		d := parse(src)
		if len(d.Tags) != 1 || len(d.Errors) > 0 {
			t.Errorf(errTagCount, tag, len(d.Tags), d.Errors)
			continue
		}
		if got := describe(d, src, &d.Tags[0]); got != want {
			t.Errorf(errTag, tag, got, want)
		}
	}
}

func TestProse(t *testing.T) {
	const src = `/**
	 * Sums the values.
	 * Over two lines.
	 *
	 * The description, with **bold**
	 * and more.
	 *
	 * Another paragraph.
	 *
	 * @param array{a: int,
	 *              b: int} $values all of them
	 * @return int
	 */`
	d := parse(src)
	if got := d.Prose(d.Summary); got != proseSummary {
		t.Errorf(errSummary, got, proseSummary)
	}
	if got := d.Prose(d.Description); got != proseDescription {
		t.Errorf(errDescription, got, proseDescription)
	}
	if len(d.Tags) != 2 || len(d.Errors) > 0 {
		t.Fatalf(errTags, len(d.Tags), d.Errors)
	}
	if got := describe(d, src, &d.Tags[0]); got != proseParam {
		t.Errorf(errDescribed, got, proseParam)
	}
	if got := describe(d, src, &d.Tags[1]); got != proseReturn {
		t.Errorf(errDescribed, got, proseReturn)
	}
}

func TestErrors(t *testing.T) {
	for _, c := range casefile.Fixed(t, errorCases, 2) {
		tag, want := c[0], c[1]
		d := parse(tagStart + tag + commentEnd)
		if len(d.Errors) != 1 || d.Errors[0].Message != want {
			t.Errorf(errErrors, tag, d.Errors, want)
		}
	}
}

func TestAccessors(t *testing.T) {
	d := parse(accessorsDoc)
	tag := d.Tags[0]
	if !tag.Bound.IsNil() || tag.Bound.Kind() != phpdoc.KindNone || tag.Bound.String() != token.TextNone || tag.Bound.Inner().Kind() != phpdoc.KindNone {
		t.Errorf(errAbsentBound, tag.Bound.Kind(), tag.Bound)
	}
	cond := tag.Type
	if cond.Subject().Text() != accessorsSubject || cond.Target().Text() != token.TextInt || !cond.Negated() {
		t.Errorf(errCondition, cond.Subject().Text(), cond.Target().Text())
	}
	var items []phpdoc.Type
	for item := range cond.Then().Elems() {
		items = append(items, item)
	}
	if len(items) != 1 || items[0].Key().Text() != accessorsKey || !items[0].Optional() || items[0].Value().Text() != accessorsValue {
		t.Errorf(errShapeItems, items)
	}
	callable := cond.Else()
	if callable.Base().Text() != token.TextCallable || callable.Return().Text() != accessorsReturn || callable.Len() != 1 {
		t.Errorf(errCallable, callable)
	}
	for param := range callable.Elems() {
		if param.Inner().Text() != accessorsParam || param.Name().Text() != accessorsName || !param.Optional() {
			t.Errorf(errParam, param)
		}
	}
	if cond.Inner().Kind() != phpdoc.KindNone || cond.Len() != 0 {
		t.Error(errConditional)
	}
}
