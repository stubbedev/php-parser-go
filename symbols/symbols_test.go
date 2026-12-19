package symbols_test

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

func build(tb testing.TB, src string) *symbols.Table {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	return symbols.Build(tree, src, names.Resolve(tree, src))
}

func flags(f symbols.Flags) string {
	var out []string
	for i, name := range []string{"abstract", "final", "readonly", "static", "byref", "variadic", "promoted", "optional"} {
		if f&(1<<i) != 0 {
			out = append(out, name)
		}
	}
	return strings.Join(out, ",")
}

func text(src string, s ast.Span) string { return s.Text(src) }

func partsText(parts []consteval.Part) string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = fmt.Sprintf("%s:%s", p.Kind, p.Text)
	}
	return "[" + strings.Join(out, " ") + "]"
}

func describe(t *symbols.Table, src string) []string {
	var lines []string
	params := func(ps func(func(symbols.ParamSymbol) bool)) string {
		var out []string
		for p := range ps {
			out = append(out, fmt.Sprintf("%s $%s [%s] = %s", p.Type(), p.Name(), flags(p.Flags()), text(src, p.Default())))
		}
		return strings.Join(out, "; ")
	}
	for c := range t.Classes() {
		lines = append(lines, fmt.Sprintf("%s %s [%s] extends %v implements %v traits %v backing %q doc %q",
			c.Kind(), c.Name(), flags(c.Flags()), slices.Collect(c.Extends()), slices.Collect(c.Implements()),
			slices.Collect(c.Traits()), c.BackingType(), text(src, c.Doc())))
		for m := range c.Members() {
			lines = append(lines, fmt.Sprintf("  %s %s %s/%s [%s] %q (%s) = %s", m.Kind(), m.Name(), m.Visibility(), m.SetVisibility(),
				flags(m.Flags()), m.Type(), params(m.Params()), text(src, m.Value())))
		}
	}
	for f := range t.Functions() {
		lines = append(lines, fmt.Sprintf("function %s [%s] %q (%s)", f.Name(), flags(f.Flags()), f.ReturnType(), params(f.Params())))
	}
	for c := range t.Constants() {
		lines = append(lines, fmt.Sprintf("const %s = %s at %q %s", c.Name(), text(src, c.Value()), text(src, c.NameSpan()), partsText(c.Parts())))
	}
	for i := range t.Includes() {
		lines = append(lines, fmt.Sprintf("%s %s %q at %q %s", i.Kind().Text(), i.Base(), filepath.ToSlash(i.Path()), text(src, i.Span()), partsText(i.Parts())))
	}
	for a := range t.Aliases() {
		lines = append(lines, fmt.Sprintf("alias %s of %s at %q", a.Name(), a.Original(), text(src, a.Span())))
	}
	return lines
}

const sample = `<?php
namespace App;

use Base\Model;
use Contracts\{Jsonable, Arrayable as Arr};

/** A user. */
final class User extends Model implements Jsonable, Arr {
    use HasName, \Traits\Timestamps;

    public const int LIMIT = 10;
    private static ?self $instance = null;
    public private(set) string $name, $email = 'x';

    public function __construct(protected readonly int|string $id, private ?Model ...$rest) {}

    abstract protected static function &find(int $id, (Jsonable&Arr)|null $with = null): static;
}

interface Repo extends \Countable, Arr {}
trait HasName {}
enum Status: string implements Jsonable {
    case Active = 'a';
    const DEFAULT = self::Active;
}
function helper(array &$a): void {}
const VERSION = '1.0', DEBUG = false;
define('LEGACY', 1);
\define('App\Other', 2);
define(__NAMESPACE__ . '\FROM_NS', 3);
define($dynamic, 4);
$x = new class {};
require_once __DIR__ . '/bootstrap.php';
$root = dirname(__DIR__);
include $root . '/config/app.php';
require 'lib/legacy.php';
include_once './local.php';
require '/etc/php/shared.php';
require $dynamic;
function load() { require $root . '/x.php'; require dirname(__FILE__) . '/y.php'; }
define('ABSPATH', __DIR__ . '/');
foreach (['Old\\Name' => \App\Model::class, 'Other' => 'App\\Other'] as $alias => $class) { if (!class_exists($alias)) { class_alias($class, $alias); } }
foreach (['LOOP_A' => 1, 'LOOP_B' => 2] as $name => $value) define($name, $value);
$alias = 'Stale'; foreach ($runtime as $alias => $class) class_alias('A', $alias);
foreach (['X' => 'Y'] as $alias => $class) { $class .= 'Z'; class_alias($class, $alias); }
require_once ABSPATH . WPINC . '/load.php';
class_alias(User::class, 'LegacyUser');
\class_alias('\Base\Model', 'App\Model', false);
`

func TestBuild(t *testing.T) {
	got := describe(build(t, sample), sample)
	want := []string{
		`class App\User [final] extends [Base\Model] implements [Contracts\Jsonable Contracts\Arrayable] traits [App\HasName Traits\Timestamps] backing "" doc "/** A user. */"`,
		`  constant LIMIT public/public [] "int" () = 10`,
		`  property instance private/private [static] "?self" () = null`,
		`  property name public/private [] "string" () = `,
		`  property email public/private [] "string" () = 'x'`,
		`  method __construct public/public [] "" (int|string $id [readonly,promoted] = ; ?\Base\Model $rest [variadic,promoted] = ) = `,
		`  property id protected/protected [readonly,promoted] "int|string" () = `,
		`  property rest private/private [promoted] "?\\Base\\Model" () = `,
		`  method find protected/protected [abstract,static,byref] "static" (int $id [] = ; (\Contracts\Jsonable&\Contracts\Arrayable)|null $with [optional] = null) = `,
		`interface App\Repo [] extends [Countable Contracts\Arrayable] implements [] traits [] backing "" doc ""`,
		`trait App\HasName [] extends [] implements [] traits [] backing "" doc ""`,
		`enum App\Status [] extends [] implements [Contracts\Jsonable] traits [] backing "string" doc ""`,
		`  case Active public/public [] "" () = 'a'`,
		`  constant DEFAULT public/public [] "" () = self::Active`,
		`function App\helper [] "void" (array $a [byref] = )`,
		`function App\load [] "" ()`,
		`const App\VERSION = '1.0' at "VERSION" [text:1.0]`,
		`const App\DEBUG = false at "DEBUG" [text:]`,
		`const LEGACY = 1 at "'LEGACY'" [text:1]`,
		`const App\Other = 2 at "'App\\Other'" [text:2]`,
		`const App\FROM_NS = 3 at "__NAMESPACE__ . '\\FROM_NS'" [text:3]`,
		`const ABSPATH = __DIR__ . '/' at "'ABSPATH'" [dir:./]`,
		`const LOOP_A = $value at "$name" [text:1]`,
		`const LOOP_B = $value at "$name" [text:2]`,
		`require_once from file "bootstrap.php" at "require_once __DIR__ . '/bootstrap.php'" [dir:bootstrap.php]`,
		`include from file "../config/app.php" at "include $root . '/config/app.php'" [dir:../config/app.php]`,
		`require from include path "lib/legacy.php" at "require 'lib/legacy.php'" [text:lib/legacy.php]`,
		`include_once from working dir "local.php" at "include_once './local.php'" [text:./local.php]`,
		`require absolute "/etc/php/shared.php" at "require '/etc/php/shared.php'" [text:/etc/php/shared.php]`,
		`require dynamic "" at "require $dynamic" []`,
		`require dynamic "" at "require $root . '/x.php'" []`,
		`require from file "y.php" at "require dirname(__FILE__) . '/y.php'" [dir:y.php]`,
		`require_once composite "" at "require_once ABSPATH . WPINC . '/load.php'" [constant or global:App\ABSPATH constant or global:App\WPINC text:/load.php]`,
		`alias Old\Name of App\Model at "class_alias($class, $alias)"`,
		`alias Other of App\Other at "class_alias($class, $alias)"`,
		`alias LegacyUser of App\User at "class_alias(User::class, 'LegacyUser')"`,
		`alias App\Model of Base\Model at "\\class_alias('\\Base\\Model', 'App\\Model', false)"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if c, ok := build(t, sample).Class(`app\user`); !ok || c.Name() != `App\User` {
		t.Errorf("Class lookup found %v %q", ok, c.Name())
	}
}

func TestEncodeRoundTripsTheCorpus(t *testing.T) {
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		table := build(t, src)
		var buf bytes.Buffer
		if err := table.Encode(&buf, src); err != nil {
			t.Fatal(err)
		}
		decoded, err := symbols.Decode(&buf, src, token.Latest, lexer.ModeFile)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if got, want := describe(decoded, src), describe(table, src); !slices.Equal(got, want) {
			t.Fatalf("%s: decoded table differs", path)
		}
	}
}

func TestTypesParseAsDocTypes(t *testing.T) {
	var doc phpdoc.Doc
	check := func(path, typ string) {
		if typ == "" {
			return
		}
		comment := "/** @var " + typ + " */"
		doc.Parse(comment, ast.Span{End: uint32(len(comment))})
		if len(doc.Errors) > 0 || doc.Tags[0].Type.String() != typ {
			t.Errorf("%s: %q reads as %q with %v", path, typ, doc.Tags[0].Type, doc.Errors)
		}
	}
	for path, src := range phpref.ReadAll(t, phpref.Corpus(t)) {
		table := build(t, src)
		for c := range table.Classes() {
			for m := range c.Members() {
				check(path, m.Type())
				for p := range m.Params() {
					check(path, p.Type())
				}
			}
		}
		for f := range table.Functions() {
			check(path, f.ReturnType())
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	table := build(t, sample)
	var buf bytes.Buffer
	if err := table.Encode(&buf, sample); err != nil {
		t.Fatal(err)
	}
	encoded := buf.Bytes()
	flipped := slices.Clone(encoded)
	flipped[len(flipped)-1] ^= 1
	for _, c := range []struct {
		name    string
		data    []byte
		src     string
		version token.Version
		want    error
	}{
		{"other source", encoded, sample + " ", token.Latest, symbols.ErrStale},
		{"other version", encoded, sample, token.PHP80, symbols.ErrStale},
		{"flipped byte", flipped, sample, token.Latest, symbols.ErrCorrupt},
		{"truncated", encoded[:len(encoded)-1], sample, token.Latest, symbols.ErrCorrupt},
		{"a tree", treeBytes(t), sample, token.Latest, symbols.ErrCorrupt},
	} {
		if _, err := symbols.Decode(bytes.NewReader(c.data), c.src, c.version, lexer.ModeFile); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
}

func treeBytes(t *testing.T) []byte {
	tree, err := parser.Parse(sample, token.Latest)
	tree = treetest.Keep(t, tree, err)
	var buf bytes.Buffer
	if err := tree.Encode(&buf, sample); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func BenchmarkSymbols(b *testing.B) {
	type file struct {
		src     string
		tree    *ast.File
		names   *names.Table
		encoded []byte
	}
	var files []file
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		tree, err := parser.Parse(src, token.Latest)
		tree = treetest.Keep(b, tree, err)
		table := names.Resolve(tree, src)
		var buf bytes.Buffer
		if err := symbols.Build(tree, src, table).Encode(&buf, src); err != nil {
			b.Fatal(err)
		}
		files = append(files, file{src, tree, table, buf.Bytes()})
	}
	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, f := range files {
				symbols.Build(f.tree, f.src, f.names)
			}
		}
	})
	b.Run("decode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, f := range files {
				if _, err := symbols.Decode(bytes.NewReader(f.encoded), f.src, token.Latest, lexer.ModeFile); err != nil {
					b.Fatal(err)
				}
			}
		}
	})
}

func TestParseKeepsNoPartOfTheSource(t *testing.T) {
	buf := []byte(sample)
	table, err := symbols.Parse(unsafe.String(unsafe.SliceData(buf), len(buf)), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	for i := range buf {
		buf[i] = 'x'
	}
	if got, want := describe(table, sample), describe(build(t, sample), sample); !slices.Equal(got, want) {
		t.Errorf("the table changed with its source:\n got %q\nwant %q", got, want)
	}
}
