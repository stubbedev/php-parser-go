package parser

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

func (p *parser) unterminated(comment lexer.Token) {
	text := comment.Text(p.src)
	if !strings.HasPrefix(text, token.TextBlockCommentStart) || len(text) >= len(token.TextBlockCommentStart)+len(token.TextBlockCommentEnd) && strings.HasSuffix(text, token.TextBlockCommentEnd) {
		return
	}
	start := ast.Span{Start: comment.Start, End: comment.Start + uint32(len(token.TextBlockCommentStart))}
	if p.version < token.PHP80 {
		p.warnings = append(p.warnings, ast.Error{Span: start, Message: msgUnterminatedComment})
		return
	}
	p.unterminatedAt(start, msgUnterminatedComment)
}

func (p *parser) unterminatedAt(span ast.Span, message string) {
	p.errorAt(span, message)
	p.truncated = true
}

func kindName(k token.Kind) string {
	switch k {
	case token.Variable:
		return descVariable
	case token.Identifier:
		return descIdentifier
	case token.NumString:
		return descNumber
	case token.EndHeredoc:
		return descEndOfHeredoc
	}
	return quoted(k.Text())
}

func quoted(text string) string {
	return string(token.CharSingleQuote) + text + string(token.CharSingleQuote)
}

func expected(what string) string { return fmt.Sprintf(msgExpected, what) }

func expectedKind(k token.Kind) string { return expected(kindName(k)) }

func (p *parser) unexpected(message string) {
	t := p.tok()
	found := msgEndOfFile
	if t.Kind != eof {
		found = quoted(t.Text(p.src))
	}
	if message != "" {
		message = msgDetailSeparator + message
	}
	p.errorAt(ast.Span{Start: t.Start, End: t.End}, fmt.Sprintf(msgSyntaxError, found)+message)
}

func (p *parser) errorAt(span ast.Span, message string) {
	p.errorCalls++
	if n := len(p.errors); n > 0 && p.errors[n-1].Start == span.Start || p.truncated && span.Start == uint32(len(p.src)) {
		return
	}
	p.errors = append(p.errors, ast.Error{Span: span, Message: message})
}

func (p *parser) requires(v token.Version, start uint32, feature string) {
	if p.version < v {
		p.errorAt(p.span(start), fmt.Sprintf(msgRequiresVersion, feature, v))
	}
}

func (p *parser) trailingComma(feature string) bool {
	commaStart := p.start()
	if !p.accept(token.Comma) {
		return false
	}
	if p.peek() == token.RightParen {
		p.requires(token.PHP80, commaStart, feature)
	}
	return true
}
