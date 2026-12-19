package parser

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	benchPHPParser      = "php/parser"
	benchCleanNewest    = "clean/8.6"
	benchCleanAny       = "clean/7.4-8.6"
	benchHalfNewest     = "cut in half/8.6"
	benchHalfFirst      = "cut in half/7.4-8.6, first parse"
	benchHalfAfterWhole = "cut in half/7.4-8.6, after the whole file"
)

func BenchmarkParse(b *testing.B) {
	sources := phpref.ReadAll(b, phpref.Corpus(b))
	size := 0
	for _, src := range sources {
		size += len(src)
	}
	b.Run(benchPHPParser, func(b *testing.B) {
		b.SetBytes(int64(size))
		b.ReportAllocs()
		for b.Loop() {
			for _, src := range sources {
				tree, err := Parse(src, token.Latest)
				treetest.Close(b, tree, err)
			}
		}
	})
}

func BenchmarkGrammarRangeParse(b *testing.B) {
	type input struct {
		src    string
		chosen token.Version
	}
	var clean, typing []input
	for _, src := range phpref.ReadAll(b, phpref.Corpus(b)) {
		if len(mustParse(b, src, token.Latest).Errors) == 0 {
			clean = append(clean, input{src: src})
		}
		if half := src[:len(src)/2]; len(mustParse(b, half, token.Latest).Errors) > 0 {
			typing = append(typing, input{src: half, chosen: mustParseGrammars(b, AnyGrammar(), src).Version})
		}
	}
	cases := []struct {
		name     string
		inputs   []input
		grammars func(input) GrammarRange
	}{
		{benchCleanNewest, clean, func(input) GrammarRange { return OnlyGrammar(token.Latest) }},
		{benchCleanAny, clean, func(input) GrammarRange { return AnyGrammar() }},
		{benchHalfNewest, typing, func(input) GrammarRange { return OnlyGrammar(token.Latest) }},
		{benchHalfFirst, typing, func(input) GrammarRange { return AnyGrammar() }},
		{benchHalfAfterWhole, typing, func(in input) GrammarRange { return AnyGrammar().After(in.chosen) }},
	}
	for _, c := range cases {
		size := 0
		grammars := make([]GrammarRange, len(c.inputs))
		for i, in := range c.inputs {
			size += len(in.src)
			grammars[i] = c.grammars(in)
		}
		b.Run(c.name, func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for b.Loop() {
				for i, in := range c.inputs {
					tree, err := grammars[i].Parse(in.src)
					treetest.Close(b, tree, err)
				}
			}
		})
	}
}
