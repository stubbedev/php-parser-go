package parser

import (
	"reflect"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	grammarRangeCases     = "grammar_ranges.txt"
	noChosenGrammar       = "none"
	unclosedCommentSource = "<?php /* never closed"
	unclosedCommentStart  = 6
	rangeOf81To84         = "8.1-8.4"
	rangeOf74             = "7.4"

	errGrammarParse    = "Parse = PHP %s with errors %v, want PHP %s with errors: %v"
	errGrammarErrors   = "errors = %v, want PHP %s's %v"
	errUnclosedWarning = "errors %v, warnings %v, want one unterminated-comment warning at %d"
	errAnyGrammar      = "AnyGrammar() = %s, want every grammar as the zero value"
	errBoundOrder      = "GrammarsBetween depends on the order of its bounds"
	errBetween         = "GrammarsBetween(8.1, 8.4) = %s (%s to %s)"
	errBetweenAdmits   = "GrammarsBetween(8.1, 8.4) admits the wrong versions"
	errOnlyGrammarOn74 = "OnlyGrammar(7.4) = %s"
)

func TestGrammarRangeParsesWithTheNewestGrammarThatHasNoErrors(t *testing.T) {
	for _, c := range casefile.Fixed(t, grammarRangeCases, 7) {
		name, src, want, errors := c[0], c[4], caseVersion(t, c[5]), casefile.Bool(t, c[6])
		grammars := GrammarsBetween(caseVersion(t, c[1]), caseVersion(t, c[2]))
		if c[3] != noChosenGrammar {
			grammars = grammars.After(caseVersion(t, c[3]))
		}
		t.Run(name, func(t *testing.T) {
			tree := mustParseGrammars(t, grammars, src)
			if tree.Version != want || (len(tree.Errors) > 0) != errors {
				t.Fatalf(errGrammarParse, tree.Version, tree.Errors, want, errors)
			}
			if wantTree := mustParse(t, src, want); !reflect.DeepEqual(tree.Errors, wantTree.Errors) {
				t.Errorf(errGrammarErrors, tree.Errors, want, wantTree.Errors)
			}
		})
	}
}

func TestPHP74WarnsAboutAnUnterminatedComment(t *testing.T) {
	tree := mustParse(t, unclosedCommentSource, token.PHP74)
	if len(tree.Errors) != 0 || len(tree.Warnings) != 1 || tree.Warnings[0].Message != msgUnterminatedComment || tree.Warnings[0].Start != unclosedCommentStart {
		t.Errorf(errUnclosedWarning, tree.Errors, tree.Warnings, unclosedCommentStart)
	}
}

func TestGrammarRange(t *testing.T) {
	if AnyGrammar() != (GrammarRange{}) || AnyGrammar() != GrammarsBetween(token.PHP74, token.Latest) {
		t.Errorf(errAnyGrammar, AnyGrammar())
	}
	if GrammarsBetween(token.PHP83, token.PHP80) != GrammarsBetween(token.PHP80, token.PHP83) {
		t.Error(errBoundOrder)
	}
	r := GrammarsBetween(token.PHP81, token.PHP84)
	if r.Oldest() != token.PHP81 || r.Newest() != token.PHP84 || r.String() != rangeOf81To84 {
		t.Errorf(errBetween, r, r.Oldest(), r.Newest())
	}
	if !r.Admits(token.PHP81) || !r.Admits(token.PHP84) || r.Admits(token.PHP80) || r.Admits(token.PHP85) {
		t.Error(errBetweenAdmits)
	}
	if got := OnlyGrammar(token.PHP74).String(); got != rangeOf74 {
		t.Errorf(errOnlyGrammarOn74, got)
	}
}
