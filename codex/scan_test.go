package codex_test

import (
	"flag"
	"fmt"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag   = "update"
	updateUsage  = "rewrite the golden files from the current output"
	scanDir      = "testdata/scan"
	sourceGlob   = "*.php"
	goldenExt    = ".txt"
	sourceExt    = ".php"
	newline      = "\n"
	listSep      = ", "
	flagSep      = ","
	indent       = "  "
	errMismatch  = "output differs from %s:\n%s"
	errGlob      = "no sources in %s"
	lineClass    = "%s %s [%s] doc=%s parent=%q interfaces=%v traits=%v backing=%s"
	lineTemplate = "%stemplate %s of %s = %s variance=%d"
	lineInherit  = "%sinherit %d %s<%s>"
	lineAlias    = "%salias %s = %s"
	lineMixin    = "%smixin %s"
	lineAdapt    = "%sadapt %s::%s as %q insteadof %v visibility=%s changes=%v"
	lineMember   = "%s%s %s %s/%s [%s] doc=%s origin=%d native=%s doc-type=%s value=%s self-out=%s throws=%s"
	lineParam    = "%sparam $%s [%s] native=%s doc-type=%s out=%s default=%s"
	lineAssert   = "%sassert %d %s %s negated=%v"
	lineFunction = "function"
	lineConstant = "const %s value=%s doc-type=%s"
	lineIssue    = "issue %q: %s"
	textNone     = "-"
	diffLine     = "line %d:\n got %s\nwant %s\n"
	diffLength   = "got %d lines, want %d\n"
)

var update = flag.Bool(updateFlag, false, updateUsage)

var (
	flagNames    = [...]string{flagAbstract, flagFinal, flagReadonly, flagStatic, flagByRef, flagVariadic, flagPromoted, flagOptional}
	docFlagNames = [...]string{docDeprecated, docInternal, docFinal, docImmutable, docReadonly, docPure}
)

const (
	flagAbstract  = "abstract"
	flagFinal     = "final"
	flagReadonly  = "readonly"
	flagStatic    = "static"
	flagByRef     = "byref"
	flagVariadic  = "variadic"
	flagPromoted  = "promoted"
	flagOptional  = "optional"
	docDeprecated = "deprecated"
	docInternal   = "internal"
	docFinal      = "final"
	docImmutable  = "immutable"
	docReadonly   = "readonly"
	docPure       = "pure"
)

func setNames(set uint16, words []string) string {
	var out []string
	for i, w := range words {
		if set&(1<<i) != 0 {
			out = append(out, w)
		}
	}
	return strings.Join(out, flagSep)
}

func show(t types.Type) string {
	if t.IsNil() {
		return textNone
	}
	return t.String()
}

func shows(ts iter.Seq[types.Type]) string {
	var out []string
	for t := range ts {
		out = append(out, show(t))
	}
	return strings.Join(out, listSep)
}

func scan(tb testing.TB, src string) *codex.File {
	tb.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(tb, tree, err)
	return codex.Scan(tree, src, names.Resolve(tree, src))
}

type description []string

func (d *description) add(format string, args ...any) { *d = append(*d, fmt.Sprintf(format, args...)) }

func flags(fl symbols.Flags) string { return setNames(uint16(fl), flagNames[:]) }

func docs(f codex.DocFlags) string { return setNames(uint16(f), docFlagNames[:]) }

func (d *description) member(prefix, kind string, m codex.Member) {
	d.add(lineMember, prefix, kind, m.Name(), m.Visibility(), m.SetVisibility(), flags(m.Flags()), docs(m.Doc()), m.Origin(),
		show(m.Native()), show(m.DocType()), show(m.Value()), show(m.SelfOut()), shows(m.Throws()))
	for t := range m.Templates() {
		d.add(lineTemplate, prefix+indent, t.Name(), show(t.Bound()), show(t.Default()), t.Variance())
	}
	for p := range m.Params() {
		d.add(lineParam, prefix+indent, p.Name(), flags(p.Flags()), show(p.Native()), show(p.DocType()), show(p.Out()), show(p.Default()))
	}
	for a := range m.Assertions() {
		d.add(lineAssert, prefix+indent, a.Kind(), a.Target(), show(a.Type()), a.Negated())
	}
}

func (d *description) class(c codex.ClassLike) {
	d.add(lineClass, c.Kind(), c.Name(), flags(c.Flags()), docs(c.Doc()), c.Parent(), slices.Collect(c.Interfaces()),
		slices.Collect(c.Traits()), show(c.Backing()))
	for t := range c.Templates() {
		d.add(lineTemplate, indent, t.Name(), show(t.Bound()), show(t.Default()), t.Variance())
	}
	for h := range c.Inherits() {
		d.add(lineInherit, indent, h.Kind(), h.Name(), shows(h.Args()))
	}
	for a := range c.Aliases() {
		d.add(lineAlias, indent, a.Name(), show(a.Type()))
	}
	for m := range c.Mixins() {
		d.add(lineMixin, indent, show(m))
	}
	for a := range c.Adaptations() {
		v, changes := a.Visibility()
		d.add(lineAdapt, indent, a.Trait(), a.Method(), a.Alias(), slices.Collect(a.InsteadOf()), v, changes)
	}
	for m := range c.Members() {
		d.member(indent, m.Kind().String(), m)
	}
}

func describe(f *codex.File, src string) []string {
	var d description
	for c := range f.Classes() {
		d.class(c)
	}
	for fn := range f.Functions() {
		d.member(token.TextNone, lineFunction, fn)
	}
	for c := range f.Constants() {
		d.add(lineConstant, c.Name(), show(c.Value()), show(c.DocType()))
	}
	for i := range f.Issues() {
		d.add(lineIssue, i.Span().Text(src), i.Message())
	}
	return d
}

func TestScan(t *testing.T) {
	sources, err := filepath.Glob(filepath.Join(scanDir, sourceGlob))
	if err != nil || len(sources) == 0 {
		t.Fatalf(errGlob, scanDir)
	}
	for _, path := range sources {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(describe(scan(t, string(src)), string(src)), newline) + newline
		golden(t, strings.TrimSuffix(path, sourceExt)+goldenExt, got)
	}
}

func golden(tb testing.TB, path, got string) {
	tb.Helper()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			tb.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	if got != string(want) {
		tb.Errorf(errMismatch, path, diff(got, string(want)))
	}
}

func diff(got, want string) string {
	g, w := strings.Split(got, newline), strings.Split(want, newline)
	var b strings.Builder
	for i := range min(len(g), len(w)) {
		if g[i] != w[i] {
			fmt.Fprintf(&b, diffLine, i+1, g[i], w[i])
		}
	}
	if len(g) != len(w) {
		fmt.Fprintf(&b, diffLength, len(g), len(w))
	}
	return b.String()
}
