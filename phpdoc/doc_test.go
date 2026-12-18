package phpdoc_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/phpdoc"
)

func parse(src string) *phpdoc.Doc {
	var d phpdoc.Doc
	d.Parse(src, ast.Span{End: uint32(len(src))})
	return &d
}

func returnType(t *testing.T, typ string) phpdoc.Type {
	t.Helper()
	d := parse("/** @return " + typ + " */")
	if len(d.Errors) > 0 {
		t.Fatalf("%s: %v", typ, d.Errors)
	}
	return d.Tags[0].Type
}

func TestTypes(t *testing.T) {
	for _, c := range []struct {
		src, want string
		kind      phpdoc.TypeKind
	}{
		{"int", "int", phpdoc.KindKeyword},
		{"Foo\\Bar", "Foo\\Bar", phpdoc.KindName},
		{"?Foo", "?Foo", phpdoc.KindNullable},
		{"int|string|null", "int|string|null", phpdoc.KindUnion},
		{"A & B", "A&B", phpdoc.KindIntersection},
		{"(A&B)|null", "(A&B)|null", phpdoc.KindUnion},
		{"array<int, list<string>>", "array<int, list<string>>", phpdoc.KindGeneric},
		{"Foo[]", "Foo[]", phpdoc.KindArray},
		{"int[][]", "int[][]", phpdoc.KindArray},
		{"T[K]", "T[K]", phpdoc.KindOffset},
		{"array{a: int, 'b'?: string, 0: bool, Foo}", "array{a: int, 'b'?: string, 0: bool, Foo}", phpdoc.KindShape},
		{"array{a: int, ...}", "array{a: int, ...}", phpdoc.KindShape},
		{"list{int, ...<string>}", "list{int, ...<string>}", phpdoc.KindShape},
		{"object{foo: int}", "object{foo: int}", phpdoc.KindShape},
		{"callable(int, string=): void", "callable(int, string=): void", phpdoc.KindCallable},
		{"\\Closure(Foo &$a, int ...$rest): ?Bar", "\\Closure(Foo &$a, int ...$rest): ?Bar", phpdoc.KindCallable},
		{"($x is int ? A : B)", "($x is int ? A : B)", phpdoc.KindConditional},
		{"T is not null ? T : U", "(T is not null ? T : U)", phpdoc.KindConditional},
		{"Foo::BAR", "Foo::BAR", phpdoc.KindConstFetch},
		{"self::STATUS_*", "self::STATUS_*", phpdoc.KindConstFetch},
		{"'a'|'b'|1|-2|1.5", "'a'|'b'|1|-2|1.5", phpdoc.KindUnion},
		{"$this", "$this", phpdoc.KindVariable},
		{"Generator<covariant T, *>", "Generator<covariant T, *>", phpdoc.KindGeneric},
		{"int<0, max>", "int<0, max>", phpdoc.KindGeneric},
		{"list<\\SIG*>", "list<\\SIG*>", phpdoc.KindGeneric},
		{"(FILTER_*)|null", "FILTER_*|null", phpdoc.KindUnion},
		{"callable(...mixed): mixed", "callable(mixed ...): mixed", phpdoc.KindCallable},
		{"array{a: int, // the a\n * b: int}", "array{a: int, b: int}", phpdoc.KindShape},
		{"non-empty-string", "non-empty-string", phpdoc.KindKeyword},
		{"key-of<T>", "key-of<T>", phpdoc.KindGeneric},
	} {
		typ := returnType(t, c.src)
		if got := typ.String(); got != c.want || typ.Kind() != c.kind {
			t.Errorf("%s: %s %s, want %s %s", c.src, typ.Kind(), got, c.kind, c.want)
		}
	}
}

func describe(d *phpdoc.Doc, src string, tag *phpdoc.Tag) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s", tag.Kind)
	if tag.Prefix != phpdoc.NoPrefix {
		fmt.Fprintf(&b, " prefix=%d", tag.Prefix)
	}
	for _, f := range []struct {
		name string
		typ  phpdoc.Type
	}{{"type", tag.Type}, {"bound", tag.Bound}, {"default", tag.Default}, {"from", tag.From}} {
		if !f.typ.IsNil() {
			fmt.Fprintf(&b, " %s=%s", f.name, f.typ)
		}
	}
	for _, f := range []struct {
		name string
		span ast.Span
	}{{"var", tag.Variable}, {"ident", tag.Ident}, {"alias", tag.Alias}, {"desc", tag.Description}} {
		if f.span.End > 0 {
			fmt.Fprintf(&b, " %s=%q", f.name, f.span.Text(src))
		}
	}
	if tag.Flags != 0 {
		fmt.Fprintf(&b, " flags=%d", tag.Flags)
	}
	if tag.Variance != phpdoc.Invariant {
		fmt.Fprintf(&b, " variance=%d", tag.Variance)
	}
	return b.String()
}

func TestTags(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"@param int $a the a", `param type=int var="$a" desc="the a"`},
		{"@param $a untyped", `param var="$a" desc="untyped"`},
		{"@param string &...$rest", `param type=string var="$rest" flags=6`},
		{"@phpstan-param list<int> $a", `param prefix=2 type=list<int> var="$a"`},
		{"@psalm-return non-empty-list<T>", `return prefix=1 type=non-empty-list<T>`},
		{"@var Foo|null", `var type=Foo|null`},
		{"@var int $count how many", `var type=int var="$count" desc="how many"`},
		{"@throws \\RuntimeException when broken", `throws type=\RuntimeException desc="when broken"`},
		{"@property-read string $name", `property-read type=string var="$name"`},
		{"@method static Foo create(int $a, string $b = 'x')", `method type=(int $a, string $b=): Foo ident="create" flags=1`},
		{"@method static foo()", `method type=(): static ident="foo"`},
		{"@method bar(array $a = [1, 2])", `method type=(array $a=) ident="bar"`},
		{"@method static bool is(...$patterns)", `method type=(...$patterns): bool ident="is" flags=1`},
		{"@var mixed|null Is null for adds", `var type=mixed|null desc="Is null for adds"`},
		{"@return T is null for none", `return type=T desc="is null for none"`},
		{"@template T of object", `template bound=object ident="T"`},
		{"@template-covariant TValue = mixed", `template default=mixed ident="TValue" variance=1`},
		{"@extends Base<int, Foo>", `extends type=Base<int, Foo>`},
		{"@template-implements I<T>", `implements type=I<T>`},
		{"@phpstan-type Pair = array{int, int}", `type prefix=2 type=array{int, int} ident="Pair"`},
		{"@psalm-import-type Pair from Other as P", `import-type prefix=1 from=Other ident="Pair" alias="P"`},
		{"@psalm-assert-if-true !null $this->x", `assert-if-true prefix=1 type=null var="$this->x" flags=8`},
		{"@phpstan-self-out self<T>", `self-out prefix=2 type=self<T>`},
		{"@deprecated since 2.0", `deprecated desc="since 2.0"`},
		{"@ORM\\Column(type=\"string\")", `other desc="(type=\"string\")"`},
	} {
		src := "/** " + c.src + " */"
		d := parse(src)
		if len(d.Tags) != 1 || len(d.Errors) > 0 {
			t.Errorf("%s: %d tags, errors %v", c.src, len(d.Tags), d.Errors)
			continue
		}
		if got := describe(d, src, &d.Tags[0]); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.src, got, c.want)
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
	if got, want := d.Prose(d.Summary), "Sums the values.\nOver two lines."; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	if got, want := d.Prose(d.Description), "The description, with **bold**\nand more.\n\nAnother paragraph."; got != want {
		t.Errorf("description %q, want %q", got, want)
	}
	if len(d.Tags) != 2 || len(d.Errors) > 0 {
		t.Fatalf("%d tags, errors %v", len(d.Tags), d.Errors)
	}
	if got, want := describe(d, src, &d.Tags[0]), `param type=array{a: int, b: int} var="$values" desc="all of them"`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, want := describe(d, src, &d.Tags[1]), `return type=int`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestErrors(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"@return array<int", `phpdoc: expected ">", found the end of the tag`},
		{"@return A|B&C", "phpdoc: | and & need parentheses to be combined"},
		{"@param ) $x", `phpdoc: expected a type, found ")"`},
		{"@template", "phpdoc: expected a name, found the end of the tag"},
		{"@return Foo::", "phpdoc: expected a constant name, found the end of the tag"},
	} {
		d := parse("/** " + c.src + " */")
		if len(d.Errors) != 1 || d.Errors[0].Message != c.want {
			t.Errorf("%s: errors %v, want %s", c.src, d.Errors, c.want)
		}
	}
}

func TestAccessors(t *testing.T) {
	d := parse("/** @return ($x is not int ? array{a?: A} : callable(B $b=): C) */")
	tag := d.Tags[0]
	if !tag.Bound.IsNil() || tag.Bound.Kind() != phpdoc.KindNone || tag.Bound.String() != "" || tag.Bound.Inner().Kind() != phpdoc.KindNone {
		t.Errorf("absent bound: %s %q", tag.Bound.Kind(), tag.Bound)
	}
	cond := tag.Type
	if cond.Subject().Text() != "$x" || cond.Target().Text() != "int" || !cond.Negated() {
		t.Errorf("condition %q is %q", cond.Subject().Text(), cond.Target().Text())
	}
	var items []phpdoc.Type
	for item := range cond.Then().Elems() {
		items = append(items, item)
	}
	if len(items) != 1 || items[0].Key().Text() != "a" || !items[0].Optional() || items[0].Value().Text() != "A" {
		t.Errorf("shape items %v", items)
	}
	callable := cond.Else()
	if callable.Base().Text() != "callable" || callable.Return().Text() != "C" || callable.Len() != 1 {
		t.Errorf("callable %s", callable)
	}
	for param := range callable.Elems() {
		if param.Inner().Text() != "B" || param.Name().Text() != "$b" || !param.Optional() {
			t.Errorf("param %s", param)
		}
	}
	if cond.Inner().Kind() != phpdoc.KindNone || cond.Len() != 0 {
		t.Errorf("a conditional has no inner type or elements")
	}
}
