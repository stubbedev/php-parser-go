package lexer

import (
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	snippetCases          = "snippets.txt"
	triviaSnippetCases    = "trivia_snippets.txt"
	malformedSnippetCases = "malformed_snippets.txt"
	versionSnippetCases   = "version_snippets.txt"
	sourceNamePrefix      = "s"
	codeAfterCloseTag     = "class A {} ?>x"
	nestedInterpolation   = `"{$a[`
	nestedInterpolations  = 200_000
	interpolationOpen     = "{$"
	spacedStringOffset    = `<?php "$a[ b]";`
	spacedOffsetRest      = " b]"
	denseLine             = "$alphabet = 'letters';\n"
	denseLines            = 8000
	sparseCommentSpaces   = 50000
	denseStatements       = 400000
	htmlLine              = "<p>html</p>\n"
	htmlLines             = 133000
	tinySource            = "<?php echo 1;"
	growthUniform         = "uniform"
	growthSparseThenDense = "sparse then dense"
	maxTinyAllocs         = 2
	allocRuns             = 5
	maxStackBytes         = 8 << 20
	openTagAndSpace       = token.TextOpenTag + string(rune(token.CharSpace))
	openTagAndNewline     = token.TextOpenTag + string(rune(token.CharNewline))
	semicolon             = string(rune(token.CharSemicolon))
	space                 = string(rune(token.CharSpace))
	newline               = string(rune(token.CharNewline))
	carriageReturn        = string(rune(token.CharCarriageReturn))

	errTokenGap    = "%s %q: token %s [%d,%d) doesn't continue at %d"
	errRebuild     = "%s: tokens of %q rebuild %q"
	errDifference  = "%q: %s"
	errGotTokens   = "got %v"
	errTokenKind   = "token %d: %v, want %v"
	errNotRebuilt  = "tokens don't rebuild the source"
	errPastNesting = "the source past the nesting limit should be one bad-character token, got %s [%d,%d)"
	errNestedCount = "lexed %d nested interpolations before giving up, want %d"
	errOffsetText  = "the offset's text runs on as string content, got %q"
	errAllocations = "%s: %v allocations, want at most %v more than the %v of code that fits"
	errReserve     = "%s: %d tokens reserve %d more"
	errCapacity    = "%d tokens reserve a capacity of %d, want at most %d"
	errTinyAllocs  = "lexing %q allocates %v times, want at most %d"
)

func snippetsAnd(tb testing.TB, names ...string) []string {
	tb.Helper()
	var all []string
	for _, name := range names {
		all = append(all, casefile.Strings(tb, name)...)
	}
	return all
}

func TestLexIsLosslessAndMatchesPHP(t *testing.T) {
	all := snippetsAnd(t, snippetCases, versionSnippetCases, triviaSnippetCases, malformedSnippetCases)
	for v := token.PHP74; v <= token.Latest; v++ {
		for _, src := range all {
			var b strings.Builder
			end := uint32(0)
			for _, tok := range Lex(src, v) {
				if tok.Start != end || tok.End <= tok.Start || tok.Kind == token.Invalid {
					t.Fatalf(errTokenGap, v, src, tok.Kind, tok.Start, tok.End, end)
				}
				end = tok.End
				b.WriteString(tok.Text(src))
			}
			if b.String() != src {
				t.Errorf(errRebuild, v, src, b.String())
			}
		}
	}
	compare := snippetsAnd(t, snippetCases, versionSnippetCases, triviaSnippetCases)
	sources := make(map[string]string, len(compare))
	for i, src := range compare {
		sources[sourceNamePrefix+strconv.Itoa(i)] = src
	}
	for _, php := range phpref.Versions(t) {
		t.Run(php.Version.String(), func(t *testing.T) {
			want := php.Run(t, tokensScript, sources, detailArg)
			for name, src := range sources {
				if got, expected := serialize(src, php.Version), decode(t, want[name]); got != expected {
					t.Errorf(errDifference, src, firstDifference(got, expected))
				}
			}
		})
	}
}

func TestLexCodeStartsInPHP(t *testing.T) {
	toks := LexCode(codeAfterCloseTag, token.Latest)
	want := []token.Kind{token.Class, token.Whitespace, token.Identifier, token.Whitespace, token.LeftBrace, token.RightBrace, token.Whitespace, token.CloseTag, token.InlineHTML}
	if len(toks) != len(want) {
		t.Fatalf(errGotTokens, toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf(errTokenKind, i, toks[i].Kind, k)
		}
	}
}

func TestDeeplyNestedInterpolationIsBounded(t *testing.T) {
	defer debug.SetMaxStack(debug.SetMaxStack(maxStackBytes))
	src := openTagAndSpace + strings.Repeat(nestedInterpolation, nestedInterpolations)
	toks := Lex(src, token.Latest)
	var b strings.Builder
	for _, tok := range toks {
		b.WriteString(tok.Text(src))
	}
	if b.String() != src {
		t.Fatal(errNotRebuilt)
	}
	last := toks[len(toks)-1]
	if last.Kind != token.BadCharacter || int(last.End) != len(src) {
		t.Fatalf(errPastNesting, last.Kind, last.Start, last.End)
	}
	if opens := strings.Count(src[:last.Start], interpolationOpen); opens != maxNesting {
		t.Errorf(errNestedCount, opens, maxNesting)
	}
}

func TestSpaceInAStringOffsetEndsItWithoutAnEmptyToken(t *testing.T) {
	want := []token.Kind{token.OpenTag, token.DoubleQuote, token.Variable, token.LeftBracket, token.EncapsedAndWhitespace, token.DoubleQuote, token.Semicolon}
	toks := Lex(spacedStringOffset, token.Latest)
	if len(toks) != len(want) {
		t.Fatalf(errGotTokens, toks)
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf(errTokenKind, i, toks[i].Kind, k)
		}
	}
	if text := toks[4].Text(spacedStringOffset); text != spacedOffsetRest {
		t.Errorf(errOffsetText, text)
	}
}

func TestDenseCodeGrowsTheTokensOnceOrTwice(t *testing.T) {
	dense := strings.Repeat(denseLine, denseLines)
	for _, tc := range []struct {
		name   string
		src    string
		growth float64
	}{
		{growthUniform, openTagAndSpace + dense, 1},
		{growthSparseThenDense, openTagAndNewline + token.TextBlockCommentStart + strings.Repeat(space, sparseCommentSpaces) + token.TextBlockCommentEnd + newline + dense, 2},
	} {
		fits := openTagAndSpace + strings.Repeat(space, len(tc.src))
		base := testing.AllocsPerRun(allocRuns, func() { Lex(fits, token.Latest) })
		got := testing.AllocsPerRun(allocRuns, func() { Lex(tc.src, token.Latest) })
		if got > base+tc.growth {
			t.Errorf(errAllocations, tc.name, got, tc.growth, base)
		}
		toks := Lex(tc.src, token.Latest)
		if spare := cap(toks) - len(toks); spare > len(toks)/4 {
			t.Errorf(errReserve, tc.name, len(toks), spare)
		}
	}
}

func denseThenHTML() string {
	return openTagAndSpace + strings.Repeat(semicolon, denseStatements) + token.TextCloseTag + strings.Repeat(htmlLine, htmlLines)
}

func TestAGrowthStepNeverMoreThanDoublesTheTokens(t *testing.T) {
	toks := Lex(denseThenHTML(), token.Latest)
	if limit := 2*len(toks) + minTokenGrowth; cap(toks) > limit {
		t.Errorf(errCapacity, len(toks), cap(toks), limit)
	}
}

func TestTinySourcesGrowTheTokensOnce(t *testing.T) {
	if got := testing.AllocsPerRun(allocRuns, func() { Lex(tinySource, token.Latest) }); got > maxTinyAllocs {
		t.Errorf(errTinyAllocs, tinySource, got, maxTinyAllocs)
	}
}
