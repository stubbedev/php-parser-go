package difftest

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/codextest"
)

func Analyze(a *analyzer.Analyzer, files []codextest.File) []Issue {
	var issues []Issue
	for _, f := range files {
		positions := ast.NewLines(f.Src)
		for _, issue := range a.File(analyzer.Input{Tree: f.Tree, Src: f.Src, Names: f.Names, Scan: f.Scan}).Issues() {
			first, _ := positions.Position(issue.Span.Start)
			last, _ := positions.Position(issue.Span.End)
			issues = append(issues, Issue{Path: f.Path, Lines: Lines{first + 1, last + 1}, Code: issue.Code, Message: issue.Message()})
		}
	}
	return issues
}
