package codex_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/internal/codextest"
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
	cb, files := codextest.Load(tb, dir)
	var classes []string
	for _, f := range files {
		for c := range f.Scan.Classes() {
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

const (
	lookupGoroutines = 8
	errConcurrent    = "goroutine %d: %s differs from a sequential lookup:\n%s"
)

func builtinClasses() []string {
	var classes []string
	for c := range codex.Builtins(token.Latest).Classes() {
		classes = append(classes, c.Name())
	}
	return classes
}

func TestConcurrentLookups(t *testing.T) {
	cb, classes := codebase(t, projectDir)
	classes = append(classes, builtinClasses()...)
	sequential, _ := codebase(t, projectDir)
	want := make([][]string, len(classes))
	for i, name := range classes {
		k, ok := sequential.Class(name)
		if !ok {
			t.Fatalf(errNoClass, name)
		}
		want[i] = describeClass(k)
	}
	var wg sync.WaitGroup
	for g := range lookupGoroutines {
		wg.Go(func() {
			for n := range classes {
				i := (n + g*len(classes)/lookupGoroutines) % len(classes)
				k, ok := cb.Class(classes[i])
				if !ok {
					t.Errorf(errNoClass, classes[i])
					return
				}
				if got := describeClass(k); !slices.Equal(got, want[i]) {
					t.Errorf(errConcurrent, g, classes[i], diff(strings.Join(got, newline), strings.Join(want[i], newline)))
				}
			}
		})
	}
	wg.Wait()
}
