package symbols_test

import (
	"bytes"
	"errors"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	testdata       = "testdata"
	sampleFile     = "sample.php"
	buildCases     = "build.txt"
	flagByRef      = "byref"
	flagVariadic   = "variadic"
	flagPromoted   = "promoted"
	flagOptional   = "optional"
	flagGuarded    = "guarded"
	flagSeparator  = ","
	partSeparator  = " "
	paramSeparator = "; "
	lineSeparator  = "\n"
	sourceSuffix   = " "
	scribble       = 'x'
	foldedUser     = `app\user`
	userClass      = `App\User`
	varTagStart    = "/** @var "
	commentEnd     = " */"

	describePart     = "%s:%s"
	describeParts    = "[%s]"
	describeParam    = "%s $%s [%s] = %s"
	describeClass    = "%s %s [%s] extends %v implements %v traits %v backing %q doc %q"
	describeMember   = "  %s %s %s/%s [%s] %q (%s) = %s"
	describeFunction = "function %s [%s] %q (%s)"
	describeConstant = "const %s = %s at %q %s [%s]"
	describeInclude  = "%s %s %q at %q %s"
	describeAlias    = "alias %s of %s at %q"

	caseOtherSource  = "other source"
	caseOtherVersion = "other version"
	caseFlippedByte  = "flipped byte"
	caseTruncated    = "truncated"
	caseTree         = "a tree"
	benchBuild       = "build"
	benchDecode      = "decode"
	benchWalk        = "walk"
	benchIndex       = "index"

	errReadSample     = "reading %s: %v"
	errBuild          = "got:\n%s\nwant:\n%s"
	errClassLookup    = "Class lookup found %v %q"
	errPath           = "%s: %v"
	errDecodedDiffers = "%s: decoded table differs"
	errDocType        = "%s: %q reads as %q with %v"
	errDecodeRejects  = "%s: %v, want %v"
	errSourceChanged  = "the table changed with its source:\n got %q\nwant %q"
	errPathBase       = "%q: %s, want %s"
	errIndexed        = "%s: %s by index %v, by iterator %v"
	errNoPanic        = "MemberAt past the members of %s did not panic"
	whatClasses       = "classes"
	whatMembers       = "members"
	whatParams        = "params"
	whatNames         = "names"
	whatFunctions     = "functions"
	whatConstants     = "constants"
	whatIncludes      = "includes"
	whatAliases       = "aliases"
)

func readSample(tb testing.TB) string {
	tb.Helper()
	src, err := os.ReadFile(filepath.Join(testdata, sampleFile))
	if err != nil {
		tb.Fatalf(errReadSample, sampleFile, err)
	}
	return string(src)
}

func build(tb testing.TB, src string) *symbols.Table {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	return symbols.Build(tree, src, names.Resolve(tree, src))
}

func flags(f symbols.Flags) string {
	var out []string
	for i, name := range []string{token.TextAbstract, token.TextFinal, token.TextReadonly, token.TextStatic, flagByRef, flagVariadic, flagPromoted, flagOptional, flagGuarded} {
		if f&(1<<i) != 0 {
			out = append(out, name)
		}
	}
	return strings.Join(out, flagSeparator)
}

func text(src string, s ast.Span) string { return s.Text(src) }

func partsText(parts []consteval.Part) string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = fmt.Sprintf(describePart, p.Kind, p.Text)
	}
	return fmt.Sprintf(describeParts, strings.Join(out, partSeparator))
}

func describe(t *symbols.Table, src string) []string {
	var lines []string
	params := func(ps func(func(symbols.ParamSymbol) bool)) string {
		var out []string
		for p := range ps {
			out = append(out, fmt.Sprintf(describeParam, p.Type(), p.Name(), flags(p.Flags()), text(src, p.Default())))
		}
		return strings.Join(out, paramSeparator)
	}
	for c := range t.Classes() {
		lines = append(lines, fmt.Sprintf(describeClass,
			c.Kind(), c.Name(), flags(c.Flags()), slices.Collect(c.Extends()), slices.Collect(c.Implements()),
			slices.Collect(c.Traits()), c.BackingType(), text(src, c.Doc())))
		for m := range c.Members() {
			lines = append(lines, fmt.Sprintf(describeMember, m.Kind(), m.Name(), m.Visibility(), m.SetVisibility(),
				flags(m.Flags()), m.Type(), params(m.Params()), text(src, m.Value())))
		}
	}
	for f := range t.Functions() {
		lines = append(lines, fmt.Sprintf(describeFunction, f.Name(), flags(f.Flags()), f.ReturnType(), params(f.Params())))
	}
	for c := range t.Constants() {
		lines = append(lines, fmt.Sprintf(describeConstant, c.Name(), text(src, c.Value()), text(src, c.NameSpan()), partsText(c.Parts()), flags(c.Flags())))
	}
	for i := range t.Includes() {
		lines = append(lines, fmt.Sprintf(describeInclude, i.Kind().Text(), i.Base(), filepath.ToSlash(i.Path()), text(src, i.Span()), partsText(i.Parts())))
	}
	for a := range t.Aliases() {
		lines = append(lines, fmt.Sprintf(describeAlias, a.Name(), a.Original(), text(src, a.Span())))
	}
	return lines
}

func TestBuild(t *testing.T) {
	sample := readSample(t)
	got := describe(build(t, sample), sample)
	want := casefile.Strings(t, buildCases)
	if !slices.Equal(got, want) {
		t.Errorf(errBuild, strings.Join(got, lineSeparator), strings.Join(want, lineSeparator))
	}
	if c, ok := build(t, sample).Class(foldedUser); !ok || c.Name() != userClass {
		t.Errorf(errClassLookup, ok, c.Name())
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
			t.Fatalf(errPath, path, err)
		}
		if got, want := describe(decoded, src), describe(table, src); !slices.Equal(got, want) {
			t.Fatalf(errDecodedDiffers, path)
		}
	}
}

func TestTypesParseAsDocTypes(t *testing.T) {
	var doc phpdoc.Doc
	check := func(path, typ string) {
		if typ == token.TextNone {
			return
		}
		comment := varTagStart + typ + commentEnd
		doc.Parse(comment, ast.Span{End: uint32(len(comment))})
		if len(doc.Errors) > 0 || doc.Tags[0].Type.String() != typ {
			t.Errorf(errDocType, path, typ, doc.Tags[0].Type, doc.Errors)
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
	sample := readSample(t)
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
		{caseOtherSource, encoded, sample + sourceSuffix, token.Latest, symbols.ErrStale},
		{caseOtherVersion, encoded, sample, token.PHP80, symbols.ErrStale},
		{caseFlippedByte, flipped, sample, token.Latest, symbols.ErrCorrupt},
		{caseTruncated, encoded[:len(encoded)-1], sample, token.Latest, symbols.ErrCorrupt},
		{caseTree, treeBytes(t, sample), sample, token.Latest, symbols.ErrCorrupt},
	} {
		if _, err := symbols.Decode(bytes.NewReader(c.data), c.src, c.version, lexer.ModeFile); !errors.Is(err, c.want) {
			t.Errorf(errDecodeRejects, c.name, err, c.want)
		}
	}
}

func treeBytes(t *testing.T, sample string) []byte {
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
	b.Run(benchBuild, func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for _, f := range files {
				symbols.Build(f.tree, f.src, f.names)
			}
		}
	})
	tables := make([]*symbols.Table, len(files))
	for i, f := range files {
		tables[i] = symbols.Build(f.tree, f.src, f.names)
	}
	for name, visit := range map[string]func(*symbols.Table) int{benchWalk: walk, benchIndex: walkIndexed} {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for _, t := range tables {
					visit(t)
				}
			}
		})
	}
	b.Run(benchDecode, func(b *testing.B) {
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

func walk(t *symbols.Table) int {
	n := 0
	for c := range t.Classes() {
		for m := range c.Members() {
			for p := range m.Params() {
				n += len(p.Name())
			}
		}
		for name := range c.Extends() {
			n += len(name)
		}
	}
	for f := range t.Functions() {
		for p := range f.Params() {
			n += len(p.Name())
		}
	}
	for c := range t.Constants() {
		n += len(c.Name())
	}
	for i := range t.Includes() {
		n += len(i.Path())
	}
	return n
}

func walkIndexed(t *symbols.Table) int {
	n := 0
	for i := range t.NumClasses() {
		c := t.ClassAt(i)
		for j := range c.NumMembers() {
			m := c.MemberAt(j)
			for k := range m.NumParams() {
				n += len(m.ParamAt(k).Name())
			}
		}
		for j := range c.NumExtends() {
			n += len(c.ExtendsAt(j))
		}
	}
	for i := range t.NumFunctions() {
		f := t.FunctionAt(i)
		for j := range f.NumParams() {
			n += len(f.ParamAt(j).Name())
		}
	}
	for i := range t.NumConstants() {
		n += len(t.ConstantAt(i).Name())
	}
	for i := range t.NumIncludes() {
		n += len(t.IncludeAt(i).Path())
	}
	return n
}

func TestParseKeepsNoPartOfTheSource(t *testing.T) {
	sample := readSample(t)
	buf := []byte(sample)
	table, err := symbols.Parse(unsafe.String(unsafe.SliceData(buf), len(buf)), token.Latest)
	if err != nil {
		t.Fatal(err)
	}
	for i := range buf {
		buf[i] = scribble
	}
	if got, want := describe(table, sample), describe(build(t, sample), sample); !slices.Equal(got, want) {
		t.Errorf(errSourceChanged, got, want)
	}
}

func indexed[V any](n uint32, at func(uint32) V) []V {
	out := make([]V, n)
	for i := range n {
		out[i] = at(i)
	}
	return out
}

func checkIndexed[V comparable](t *testing.T, path, what string, n uint32, at func(uint32) V, all iter.Seq[V]) {
	t.Helper()
	if got, want := indexed(n, at), slices.Collect(all); !slices.Equal(got, want) {
		t.Errorf(errIndexed, path, what, got, want)
	}
}

func TestIndexAccessorsMatchIterators(t *testing.T) {
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	sources[sampleFile] = readSample(t)
	for path, src := range sources {
		table := build(t, src)
		checkIndexed(t, path, whatClasses, table.NumClasses(), table.ClassAt, table.Classes())
		for c := range table.Classes() {
			checkIndexed(t, path, whatMembers, c.NumMembers(), c.MemberAt, c.Members())
			checkIndexed(t, path, whatNames, c.NumExtends(), c.ExtendsAt, c.Extends())
			checkIndexed(t, path, whatNames, c.NumImplements(), c.ImplementsAt, c.Implements())
			checkIndexed(t, path, whatNames, c.NumTraits(), c.TraitAt, c.Traits())
			for m := range c.Members() {
				checkIndexed(t, path, whatParams, m.NumParams(), m.ParamAt, m.Params())
			}
		}
		checkIndexed(t, path, whatFunctions, table.NumFunctions(), table.FunctionAt, table.Functions())
		for f := range table.Functions() {
			checkIndexed(t, path, whatParams, f.NumParams(), f.ParamAt, f.Params())
		}
		checkIndexed(t, path, whatConstants, table.NumConstants(), table.ConstantAt, table.Constants())
		checkIndexed(t, path, whatIncludes, table.NumIncludes(), table.IncludeAt, table.Includes())
		checkIndexed(t, path, whatAliases, table.NumAliases(), table.AliasAt, table.Aliases())
	}
}

func TestMemberAtStopsAtItsClass(t *testing.T) {
	table := build(t, readSample(t))
	c := table.ClassAt(0)
	defer func() {
		if recover() == nil {
			t.Errorf(errNoPanic, c.Name())
		}
	}()
	c.MemberAt(c.NumMembers())
}

func TestPathBaseOf(t *testing.T) {
	for _, c := range casefile.Fixed(t, pathBaseCases, 2) {
		if got := symbols.PathBaseOf(c[0]); got.String() != c[1] {
			t.Errorf(errPathBase, c[0], got, c[1])
		}
	}
}
