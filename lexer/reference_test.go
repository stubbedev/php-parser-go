package lexer

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	detailArg    = "detail"
	tokensScript = `    $out = '';
    foreach (token_get_all($source) as $t) {
        [$name, $text, $line] = is_array($t) ? [token_name($t[0]), $t[1], $t[2]] : [$t, $t, ''];
        $out .= $name . "\0" . $text . "\0" . $line . "\1";
    }
    echo $path, "\t", ($argv[1] ?? '') === '` + detailArg + `' ? base64_encode($out) : sha1($out), "\n";`
	fieldEnd     = 0
	tokenEnd     = 1
	tokenEndText = string(rune(tokenEnd))
	fieldEndText = string(rune(fieldEnd))
	crlfSuffix   = "#crlf"
	crSuffix     = "#cr"
	shownText    = 60
	ellipsis     = "…"
	tokenWord    = "token "
	gotWord      = ": got "
	phpHasWord   = ", PHP has "
	countsDiffer = "token counts differ: "
	versusWord   = " vs "

	errMismatched = "files lex differently from PHP %s"
	errPath       = "%s: %s"
	errDecoding   = "decoding PHP's tokens: %v"
)

func serialize(src string, version token.Version) string {
	var b strings.Builder
	line, counted := 1, 0
	for _, tok := range Lex(src, version) {
		for {
			_, next := token.LineBreak(src[counted:tok.Start])
			if next < 0 {
				break
			}
			counted += next
			line++
		}
		if tok.Kind.IsCharacter() {
			b.WriteString(tok.Text(src))
		} else {
			b.WriteString(tok.Kind.String())
		}
		b.WriteByte(fieldEnd)
		b.WriteString(tok.Text(src))
		b.WriteByte(fieldEnd)
		if !tok.Kind.IsCharacter() {
			b.WriteString(strconv.Itoa(line))
		}
		b.WriteByte(tokenEnd)
	}
	return b.String()
}

var lineBreakVariants = map[string]string{crlfSuffix: token.TextCRLF, crSuffix: carriageReturn}

func withLineBreakVariants(sources map[string]string) map[string]string {
	all := make(map[string]string, len(sources)*(len(lineBreakVariants)+1))
	for path, src := range sources {
		all[path] = src
		lf := strings.ReplaceAll(src, token.TextCRLF, newline)
		for suffix, brk := range lineBreakVariants {
			all[path+suffix] = strings.ReplaceAll(lf, newline, brk)
		}
	}
	return all
}

func TestLexerMatchesPHPTokenizer(t *testing.T) {
	refs := phpref.Versions(t)
	sources := withLineBreakVariants(phpref.ReadAll(t, phpref.Corpus(t)))
	for _, php := range refs {
		t.Run(php.Version.String(), func(t *testing.T) {
			want := php.Run(t, tokensScript, sources)
			mismatched := map[string]string{}
			for path, src := range sources {
				sum := sha1.Sum([]byte(serialize(src, php.Version)))
				if hex.EncodeToString(sum[:]) != want[path] && len(mismatched) < 5 {
					mismatched[path] = src
				}
			}
			if len(mismatched) == 0 {
				return
			}
			t.Errorf(errMismatched, php.Version)
			for path, encoded := range php.Run(t, tokensScript, mismatched, detailArg) {
				t.Errorf(errPath, path, firstDifference(serialize(mismatched[path], php.Version), decode(t, encoded)))
			}
		})
	}
}

func decode(t *testing.T, encoded string) string {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf(errDecoding, err)
	}
	return string(data)
}

func firstDifference(got, want string) string {
	gotTokens := strings.Split(got, tokenEndText)
	wantTokens := strings.Split(want, tokenEndText)
	for i := range min(len(gotTokens), len(wantTokens)) {
		if gotTokens[i] != wantTokens[i] {
			return tokenWord + strconv.Itoa(i) + gotWord + quote(gotTokens[i]) + phpHasWord + quote(wantTokens[i])
		}
	}
	return countsDiffer + strconv.Itoa(len(gotTokens)) + versusWord + strconv.Itoa(len(wantTokens))
}

func quote(tok string) string {
	name, text, _ := strings.Cut(tok, fieldEndText)
	if len(text) > shownText {
		text = text[:shownText] + ellipsis
	}
	return name + space + strconv.Quote(text)
}
