package analyzer_test

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/codextest"
)

const (
	updateFlag  = "update"
	updateUsage = "rewrite the golden files from the current output"
	testdata    = "testdata"
	goldenExt   = ".txt"
	newline     = "\n"
	lineIssue   = "%s:%d:%d %s %s"
	errMismatch = "output differs from %s:\n got:\n%s\nwant:\n%s"
)

var update = flag.Bool(updateFlag, false, updateUsage)

func TestAnalyzer(t *testing.T) {
	entries, err := os.ReadDir(testdata)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			cb, files := codextest.Load(t, filepath.Join(testdata, e.Name()))
			a := analyzer.New(cb)
			var lines []string
			for _, f := range files {
				positions := ast.NewLines(f.Src)
				for _, issue := range a.File(f.Tree, f.Src, f.Names, f.Scan) {
					line, col := positions.Position(issue.Span.Start)
					lines = append(lines, fmt.Sprintf(lineIssue, filepath.Base(f.Path), line+1, col+1, issue.Code, issue.Message))
				}
			}
			got := strings.Join(lines, newline)
			golden := filepath.Join(testdata, e.Name()+goldenExt)
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf(errMismatch, golden, got, want)
			}
		})
	}
}
