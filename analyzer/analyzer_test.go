package analyzer_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/codextest"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	updateFlag     = "update"
	updateUsage    = "rewrite the golden files from the current output"
	testdata       = "testdata"
	goldenExt      = ".txt"
	newline        = "\n"
	lineIssue      = "%s:%d:%d %s %s"
	lineLevel      = "level %d: %s"
	lineType       = "%d:%d %s => %s"
	lineScope      = "%d:%d scope %s"
	lineVariable   = "$%s: %s"
	possiblyMark   = "?"
	listSeparator  = ", "
	codeSeparator  = ","
	noCodes        = "-"
	configsFile    = "configs.txt"
	configFields   = 3
	levelsProject  = "issues"
	levelsGolden   = "levels.txt"
	baselineGolden = "baseline.txt"
	inspectProject = "inspect"
	inspectGolden  = "inspect.types.txt"
	extProject     = "extensions"
	errMismatch    = "output differs from %s:\n got:\n%s\nwant:\n%s"
	errUnknownCode = "unknown code %q in %s"
	errFiltered    = "the baseline leaves %d issues, want %d"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func input(f codextest.File) analyzer.Input {
	return analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}
}

func configured(t *testing.T, level, extra string) analyzer.Config {
	t.Helper()
	n, err := strconv.Atoi(level)
	if err != nil {
		t.Fatal(err)
	}
	cfg := analyzer.Configure(analyzer.Level(n))
	if extra == noCodes {
		return cfg
	}
	for name := range strings.SplitSeq(extra, codeSeparator) {
		code, ok := analyzer.ParseCode(name)
		if !ok {
			t.Fatalf(errUnknownCode, name, configsFile)
		}
		cfg.Severities[code] = analyzer.Warning
	}
	return cfg
}

func issueLines(a *analyzer.Analyzer, files []codextest.File) []string {
	var lines []string
	for _, f := range files {
		positions := ast.NewLines(f.Src)
		for _, issue := range a.File(input(f)).Issues() {
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssue, filepath.Base(f.Path), line+1, col+1, issue.Code, issue.Message()))
		}
	}
	return lines
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(testdata, name)
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf(errMismatch, path, got, want)
	}
}

func TestAnalyzer(t *testing.T) {
	for _, c := range casefile.Fixed(t, configsFile, configFields) {
		t.Run(c[0], func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, c[0]))
			a := analyzer.New(cb, configured(t, c[1], c[2]))
			golden(t, c[0]+goldenExt, strings.Join(issueLines(a, files), newline))
		})
	}
}

func TestLevels(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, levelsProject))
	var lines []string
	for level := range analyzer.MaxLevel + 1 {
		a := analyzer.New(cb, analyzer.Configure(level))
		seen := map[analyzer.Code]bool{}
		var reported []string
		for _, f := range files {
			for _, issue := range a.File(input(f)).Issues() {
				if !seen[issue.Code] {
					seen[issue.Code] = true
					reported = append(reported, issue.Code.String())
				}
			}
		}
		lines = append(lines, fmt.Sprintf(lineLevel, level, strings.Join(reported, listSeparator)))
	}
	golden(t, levelsGolden, strings.Join(lines, newline))
}

func TestBaseline(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, levelsProject))
	a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
	var b analyzer.Baseline
	for _, f := range files {
		b.Add(filepath.Base(f.Path), a.File(input(f)).Issues())
	}
	var out bytes.Buffer
	if _, err := b.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	golden(t, baselineGolden, out.String())
	read, err := analyzer.ReadBaseline(&out)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		issues := a.File(input(f)).Issues()
		if left := read.Filter(filepath.Base(f.Path), issues); len(left) != 0 {
			t.Errorf(errFiltered, len(left), 0)
		}
		var partial analyzer.Baseline
		partial.Add(filepath.Base(f.Path), issues[1:])
		if left := partial.Filter(filepath.Base(f.Path), issues); len(left) != 1 {
			t.Errorf(errFiltered, len(left), 1)
		}
	}
}

func TestInspect(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, inspectProject))
	a := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel))
	var lines []string
	for _, f := range files {
		dst := types.NewArena()
		result := a.Inspect(input(f), dst)
		positions := ast.NewLines(f.Src)
		for id := range f.Tree.NumNodes() {
			n := f.Tree.Node(ast.NodeID(id))
			line, col := positions.Position(n.Span().Start)
			if typ := result.TypeOf(n.ID()); !typ.IsNil() {
				lines = append(lines, fmt.Sprintf(lineType, line+1, col+1, n.Span().Text(f.Src), typ))
			}
			if vars, ok := result.Variables(n.ID()); ok {
				lines = append(lines, fmt.Sprintf(lineScope, line+1, col+1, scopeText(vars)))
				if at := result.VariablesAt(n.Span().Start); scopeText(at) != scopeText(vars) {
					t.Errorf(errMismatch, inspectGolden, scopeText(at), scopeText(vars))
				}
			}
			if typ := result.TypeOf(n.ID()); !typ.IsNil() && n.Kind() == ast.KindVariable {
				if at, atType := result.TypeAt(n.Span().Start); at.ID() != n.ID() || atType != typ {
					t.Errorf(errMismatch, inspectGolden, atType, typ)
				}
			}
		}
		for _, issue := range result.Issues() {
			line, col := positions.Position(issue.Span.Start)
			lines = append(lines, fmt.Sprintf(lineIssue, filepath.Base(f.Path), line+1, col+1, issue.Code, issue.Message()))
		}
	}
	golden(t, inspectGolden, strings.Join(lines, newline))
}

func scopeText(vars []analyzer.Variable) string {
	parts := make([]string, 0, len(vars))
	for _, v := range vars {
		part := fmt.Sprintf(lineVariable, v.Name, v.Type)
		if v.Possibly {
			part += possiblyMark
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, listSeparator)
}

const (
	extResolve    = `Ext\resolve`
	extContainer  = `Ext\Container`
	extMake       = "make"
	extCheck      = `Ext\check`
	extMagic      = `Ext\Magic`
	extMagicName  = "magic"
	extMagicParam = "value"
	extProperty   = "prop"
)

type resolver struct{}

func (resolver) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Name: extResolve}, {Class: extContainer, Name: extMake}}
}

func (resolver) ReturnType(c analyzer.Call) (types.Type, bool) {
	if len(c.Args) == 0 || c.Args[0].Kind() != types.KindClassStringLit {
		return types.Type{}, false
	}
	return c.Arena.Named(c.Args[0].Class(), types.Exact), true
}

type nonNull struct{}

func (nonNull) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extCheck}} }

func (nonNull) Specify(c analyzer.Call, when codex.AssertKind) []analyzer.Narrowing {
	if when != codex.AssertsIfTrue {
		return nil
	}
	return []analyzer.Narrowing{{Arg: 0, Type: c.Arena.Null(), Negated: true}}
}

type magic struct{}

func (magic) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if x.Class.Name() != extMagic || x.Name != extMagicName {
		return types.Type{}, false
	}
	param := dst.Param(types.ParamSpec{Type: dst.Int(), Name: extMagicParam})
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: dst.String(0)}), true
}

func (magic) Property(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if x.Class.Name() != extMagic || x.Name != extProperty {
		return types.Type{}, false
	}
	return dst.String(0), true
}

const (
	extDump        = `Ext\dump`
	extDumpCode    = "ext-dump"
	extDumpID      = "ext.dump"
	extDumpFormat  = "dump of %s in %s, names %s"
	extApp         = `Ext\App`
	extTool        = `Ext\Tool`
	extBox         = `Ext\Box`
	extDynamic     = `Ext\Dynamic`
	extSpecial     = "special"
	extOffsetGet   = "offsetGet"
	extBuilder     = `Ext\Builder`
	extReset       = "reset"
	extFlags       = `Ext\Flags`
	extPick        = "pick"
	extFlag        = "flag"
	extGlobal      = "tool"
	extHookPrefix  = "hook_"
	extSeparator   = `\`
	extMember      = "::"
	extListJoin    = "|"
	extNoCaller    = "main"
	extTotalIssues = "%d issues, %d after the baseline"
)

var dumpCode = analyzer.RegisterCode(analyzer.CodeSpec{Name: extDumpCode, Format: extDumpFormat, PHPStan: extDumpID})

type dumper struct{}

func (dumper) Callees() []analyzer.Callee { return []analyzer.Callee{{Name: extDump}} }

func (dumper) ReturnType(c analyzer.Call) (types.Type, bool) {
	parts := make([]string, len(c.Args))
	for i, arg := range c.Args {
		parts[i] = arg.String()
	}
	caller := c.Caller.Name
	switch {
	case c.Caller.Class != token.TextNone && caller != token.TextNone:
		caller = c.Caller.Class + extMember + caller
	case caller == token.TextNone:
		caller = extNoCaller
	}
	c.Report(dumpCode, analyzer.WholeCall, strings.Join(parts, listSeparator), caller, strings.Join(c.Names, extListJoin))
	return types.Type{}, false
}

type refiner struct{}

func (refiner) PropertyType(dst *types.Arena, x analyzer.MemberAccess, _ types.Type) (types.Type, bool) {
	if x.Class.Name() != extApp {
		return types.Type{}, false
	}
	if x.Name == extGlobal {
		return dst.Named(extTool, types.Exact), true
	}
	return dst.Named(extContainer, types.Exact), true
}

func (refiner) Global(dst *types.Arena, name string) (types.Type, bool) {
	if name != extGlobal {
		return types.Type{}, false
	}
	return dst.Named(extTool, types.Exact), true
}

func (refiner) Contracted(fn analyzer.Callee) bool {
	name := fn.Name[strings.LastIndex(fn.Name, extSeparator)+1:]
	return strings.HasPrefix(name, extHookPrefix)
}

type specials struct{}

func (specials) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: extDynamic, Name: extSpecial}, {Class: extBox, Name: extOffsetGet}}
}

func (specials) ReturnType(c analyzer.Call) (types.Type, bool) {
	if c.Callee.Name == extOffsetGet && (c.Args[0].Kind() != types.KindStringLit || c.Args[0].Literal() != extSpecial) {
		return types.Type{}, false
	}
	return c.Arena.String(0), true
}

type resetter struct{}

func (resetter) Callees() []analyzer.Callee {
	return []analyzer.Callee{{Class: extBuilder, Name: extReset}}
}

func (resetter) SelfOut(c analyzer.Call) (types.Type, bool) {
	return c.Arena.Named(extBuilder, types.Exact, c.Arena.String(0)), true
}

type flags struct{}

func (flags) Method(dst *types.Arena, x analyzer.MemberAccess) (types.Type, bool) {
	if x.Class.Name() != extFlags || x.Name != extPick {
		return types.Type{}, false
	}
	param := dst.Param(types.ParamSpec{Type: dst.Bool(), Default: dst.True(), Name: extFlag, Optional: true})
	returns := dst.Conditional(types.ConditionalSpec{Subject: dst.ParamRef(extFlag), Target: dst.True(), Then: dst.Int(), Else: dst.String(0)})
	return dst.Callable(types.CallableSpec{Form: types.Closure, Signature: true, Params: []types.Type{param}, Return: returns}), true
}

func TestExtensions(t *testing.T) {
	cb, files := codextest.Load(t, filepath.Join(testdata, extProject))
	cfg := analyzer.Configure(analyzer.DefaultLevel)
	cfg.Severities[analyzer.UnusedParameter] = analyzer.Error
	cfg.Extensions = analyzer.Extensions{
		ReturnTypes:   []analyzer.ReturnTypeExtension{resolver{}, dumper{}, specials{}},
		Specifiers:    []analyzer.TypeSpecifyingExtension{nonNull{}},
		SelfOuts:      []analyzer.SelfOutExtension{resetter{}},
		Methods:       []analyzer.MethodsExtension{magic{}, flags{}},
		Properties:    []analyzer.PropertiesExtension{magic{}},
		PropertyTypes: []analyzer.PropertyTypeExtension{refiner{}},
		Globals:       []analyzer.GlobalsExtension{refiner{}},
		Contracts:     []analyzer.ContractExtension{refiner{}},
	}
	a := analyzer.New(cb, cfg)
	lines := issueLines(a, files)
	var b analyzer.Baseline
	total := 0
	for _, f := range files {
		issues := a.File(input(f)).Issues()
		total += len(issues)
		b.Add(filepath.Base(f.Path), issues)
	}
	var out bytes.Buffer
	if _, err := b.WriteTo(&out); err != nil {
		t.Fatal(err)
	}
	read, err := analyzer.ReadBaseline(&out)
	if err != nil {
		t.Fatal(err)
	}
	left := 0
	for _, f := range files {
		left += len(read.Filter(filepath.Base(f.Path), a.File(input(f)).Issues()))
	}
	lines = append(lines, fmt.Sprintf(extTotalIssues, total, left))
	golden(t, extProject+goldenExt, strings.Join(lines, newline))
}
