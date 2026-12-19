package names_test

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

var symbolNames = [...]string{names.Class: "class", names.Function: "function", names.Constant: "constant"}

var roleNames = [...]string{names.Reference: "", names.Declaration: " declared", names.Import: " imported"}

const fallbackNote = " or global"

func describe(t *testing.T, src string, version token.Version) []string {
	t.Helper()
	tree, err := parser.Parse(src, version)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, src)
	type line struct {
		at   uint32
		text string
	}
	var lines []line
	for id, r := range table.All() {
		span := tree.Node(id).Span()
		text := fmt.Sprintf("%s -> %s %s%s", span.Text(src), r.Name, symbolNames[r.Symbol], roleNames[r.Role])
		if r.Fallback {
			text += fallbackNote + " " + r.Global()
		}
		lines = append(lines, line{span.Start, text})
	}
	slices.SortStableFunc(lines, func(a, b line) int { return cmp.Compare(a.at, b.at) })
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l.text
	}
	return out
}

func TestResolve(t *testing.T) {
	cases := []struct {
		name    string
		version token.Version
		src     string
		want    []string
	}{
		{"global namespace", token.Latest, `<?php new Foo; foo(); BAR; \A\B::c(); namespace\C\d();`, []string{
			"Foo -> Foo class",
			"foo -> foo function",
			"BAR -> BAR constant",
			`\A\B -> A\B class`,
			`namespace\C\d -> C\d function`,
		}},
		{"namespace and imports", token.Latest, `<?php
namespace App\Http;
use Lib\Model, Lib\View as V;
use function Lib\helper;
use const Lib\LIMIT;
use Lib\{Query\Builder, function fmt as format, const Lib\MAX};
new Model; new v; new Builder\Grammar; new Local; new \Root;
helper(); format(); strlen(); Sub\call();
LIMIT; MAX; limit; PHP_EOL;`, []string{
			`Lib\Model -> Lib\Model class imported`,
			`Lib\View -> Lib\View class imported`,
			`Lib\helper -> Lib\helper function imported`,
			`Lib\LIMIT -> Lib\LIMIT constant imported`,
			`Query\Builder -> Lib\Query\Builder class imported`,
			`fmt -> Lib\fmt function imported`,
			`Lib\MAX -> Lib\Lib\MAX constant imported`,
			`Model -> Lib\Model class`,
			`v -> Lib\View class`,
			`Builder\Grammar -> Lib\Query\Builder\Grammar class`,
			`Local -> App\Http\Local class`,
			`\Root -> Root class`,
			`helper -> Lib\helper function`,
			`format -> Lib\fmt function`,
			`strlen -> App\Http\strlen function or global strlen`,
			`Sub\call -> App\Http\Sub\call function`,
			`LIMIT -> Lib\LIMIT constant`,
			`MAX -> Lib\Lib\MAX constant`,
			`limit -> App\Http\limit constant or global limit`,
			`PHP_EOL -> App\Http\PHP_EOL constant or global PHP_EOL`,
		}},
		{"braced namespaces reset imports", token.Latest, `<?php
namespace A { use X\Y; new Y; }
namespace { new Y; }`, []string{
			`X\Y -> X\Y class imported`,
			`Y -> X\Y class`,
			`Y -> Y class`,
		}},
		{"declarations", token.Latest, `<?php
namespace N;
function f() { function g() {} }
class C { const K = 1; function m() {} }
interface I {} trait T {} enum E {}
const A = 1, B = 2;
$x = new class {};`, []string{
			`f -> N\f function declared`,
			`g -> N\g function declared`,
			`C -> N\C class declared`,
			`I -> N\I class declared`,
			`T -> N\T class declared`,
			`E -> N\E class declared`,
			`A -> N\A constant declared`,
			`B -> N\B constant declared`,
		}},
		{"class positions", token.Latest, `<?php
namespace N;
#[Attr] class C extends P implements I1, I2 { use T1, T2 { T1::m insteadof T2; } }
interface I extends J {}
enum E: string implements K {}
try {} catch (E1 | \E2 $e) {}
$a instanceof Z; Z::K; Z::$p; Z::class;`, []string{
			`Attr -> N\Attr class`,
			`C -> N\C class declared`,
			`P -> N\P class`,
			`I1 -> N\I1 class`,
			`I2 -> N\I2 class`,
			`T1 -> N\T1 class`,
			`T2 -> N\T2 class`,
			`T1 -> N\T1 class`,
			`T2 -> N\T2 class`,
			`I -> N\I class declared`,
			`J -> N\J class`,
			`E -> N\E class declared`,
			`K -> N\K class`,
			`E1 -> N\E1 class`,
			`\E2 -> E2 class`,
			`Z -> N\Z class`,
			`Z -> N\Z class`,
			`Z -> N\Z class`,
			`Z -> N\Z class`,
		}},
		{"types and special names", token.Latest, `<?php
namespace N;
function f(int $a, ?Foo $b, Bar|null $c, array $d, self $e, MIXED $f, Q\R $g): static {
	new self; parent::x(); static::y(); TRUE; null;
}`, []string{
			`f -> N\f function declared`,
			`Foo -> N\Foo class`,
			`Bar -> N\Bar class`,
			`Q\R -> N\Q\R class`,
		}},
		{"names with spaces on PHP 7.4", token.PHP74, `<?php
namespace N;
use A \ B;
new B \ /* c */ C; namespace \ D::e();`, []string{
			`A \ B -> A\B class imported`,
			`B \ /* c */ C -> A\B\C class`,
			`namespace \ D -> N\D class`,
		}},
	}
	for _, c := range cases {
		got := describe(t, c.src, c.version)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s:\ngot\n\t%s\nwant\n\t%s", c.name, strings.Join(got, "\n\t"), strings.Join(c.want, "\n\t"))
		}
	}
}

func TestClassResolvesWhereItIsWritten(t *testing.T) {
	const src = "<?php\nnamespace A;\n/** first */\nuse B\\C;\nuse D\\E as F;\n/** after */\nclass G {}\nnamespace H { /** braced */ }\n"
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, src)
	first, after, braced := uint32(strings.Index(src, "/** first")), uint32(strings.Index(src, "/** after")), uint32(strings.Index(src, "/** braced"))
	for _, c := range []struct {
		name string
		at   uint32
		want string
	}{
		{"C", after, "B\\C"},
		{"c", after, "B\\C"},
		{"C", first, "A\\C"},
		{"F", after, "D\\E"},
		{"F\\G", after, "D\\E\\G"},
		{"\\X", after, "X"},
		{"namespace\\Y", after, "A\\Y"},
		{"Z", after, "A\\Z"},
		{"C", braced, "H\\C"},
		{"C", 0, "C"},
	} {
		if got := table.Class(c.name, c.at); got != c.want {
			t.Errorf("%s at %d: %s, want %s", c.name, c.at, got, c.want)
		}
	}
}

func TestNamespaceAt(t *testing.T) {
	const src = "<?php\nnamespace A\\B;\n$x;\nnamespace C { $y; }\nnamespace { $z; }\n"
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, src)
	for _, c := range []struct{ at, want string }{{"<?php", ""}, {"$x", "A\\B"}, {"$y", "C"}, {"$z", ""}} {
		if got := table.Namespace(uint32(strings.Index(src, c.at))); got != c.want {
			t.Errorf("namespace at %s: %q, want %q", c.at, got, c.want)
		}
	}
}

func TestLookupFindsEveryEntry(t *testing.T) {
	const src = `<?php namespace N; use A\B; new B; f(); C;`
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	table := names.Resolve(tree, src)
	if table.Len() != 4 {
		t.Fatalf("got %d names, want 4", table.Len())
	}
	for id, want := range table.All() {
		if got, ok := table.Lookup(id); !ok || got != want {
			t.Errorf("Lookup(%d) = %v, %t, want %v", id, got, ok, want)
		}
	}
	if _, ok := table.Lookup(tree.Program().ID()); ok {
		t.Error("the program resolved to a name")
	}
}

func TestResolvedNamesAreWellFormedOnTheCorpus(t *testing.T) {
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(t, tree, err)
		for id, r := range names.Resolve(tree, src).All() {
			if r.Name == "" || strings.HasPrefix(r.Name, `\`) || strings.ContainsAny(r.Name, " \t\n") {
				t.Errorf("%s: %s %q resolved to %q", path, tree.Node(id).Kind(), tree.Node(id).Span().Text(src), r.Name)
			}
		}
	}
}

func BenchmarkResolve(b *testing.B) {
	type parsed struct {
		tree *ast.File
		src  string
	}
	var all []parsed
	size := 0
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree, err := parser.Parse(src, token.Latest)
		all = append(all, parsed{treetest.Keep(b, tree, err), src})
		size += len(src)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range all {
			names.Resolve(p.tree, p.src)
		}
	}
}
