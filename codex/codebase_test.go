package codex_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	projectDir    = "testdata/project"
	projectGolden = "testdata/project.txt"
	lineCodeClass = "class %s"
	lineAncestor  = "%sancestor %s<%s>"
	lineLookup    = "%s%s %s %s declared-in=%s type=%s params=(%s)"
	paramShown    = "$%s: %s"
)

func codebase(tb testing.TB, dir string) (*codex.Codebase, []string) {
	tb.Helper()
	sources, err := filepath.Glob(filepath.Join(dir, sourceGlob))
	if err != nil || len(sources) == 0 {
		tb.Fatalf(errGlob, dir)
	}
	index := project.New(nil, token.Latest)
	cb := codex.New(index, token.Latest)
	var classes []string
	for _, path := range sources {
		src, err := os.ReadFile(path)
		if err != nil {
			tb.Fatal(err)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			tb.Fatal(err)
		}
		tree, err := parser.Parse(string(src), token.Latest)
		if err != nil {
			tb.Fatal(err)
		}
		resolved := names.Resolve(tree, string(src))
		index.Set(abs, symbols.Build(tree, string(src), resolved))
		file := codex.Scan(tree, string(src), resolved)
		cb.Set(abs, file)
		for c := range file.Classes() {
			classes = append(classes, c.Name())
		}
	}
	return cb, classes
}

func describeClass(k codex.Class) []string {
	a := types.NewArena()
	lines := []string{fmt.Sprintf(lineCodeClass, k.Name())}
	for anc := range k.Ancestors() {
		args, _ := k.ArgsOf(anc.Name())
		shown := make([]string, len(args))
		for i, arg := range args {
			shown[i] = show(arg)
		}
		lines = append(lines, fmt.Sprintf(lineAncestor, indent, anc.Name(), strings.Join(shown, listSep)))
	}
	for l := range k.Members() {
		var params []string
		i := 0
		for p := range l.Params() {
			params = append(params, fmt.Sprintf(paramShown, p.Name(), show(l.ParamType(a, i))))
			i++
		}
		lines = append(lines, fmt.Sprintf(lineLookup, indent, l.Member().Kind(), l.Name(), l.Visibility(), l.Declaring().Name(),
			show(l.Type(a)), strings.Join(params, listSep)))
	}
	return lines
}

func TestCodebase(t *testing.T) {
	cb, classes := codebase(t, projectDir)
	var lines []string
	for _, name := range classes {
		k, ok := cb.Class(name)
		if !ok {
			t.Fatalf(errNoClass, name)
		}
		lines = append(lines, describeClass(k)...)
	}
	golden(t, projectGolden, strings.Join(lines, newline)+newline)
}

const errNoClass = "class %s is not in the codebase"
