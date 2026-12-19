package main

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/project"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	dynamicKey    = "dynamicConstantNames" + string(rune(token.CharColon))
	listItem      = string(rune(token.CharMinus)) + space
	neonComment   = string(rune(token.CharHash))
	constAt       = token.TextConst + space
	assign        = space + string(rune(token.CharEquals)) + space
	statementEnd  = string(rune(token.CharSemicolon)) + token.TextNewline
	varDoc        = token.TextDocCommentStart + space + varTag + space
	varDocEnd     = space + token.TextBlockCommentEnd + token.TextNewline
	bootstrapPath = token.TextPathSeparator + bootstrapFile
	defineArgs    = 2
	decimal       = 10
)

func dynamicNames(neon string) []string {
	var out []string
	inList := false
	for line := range strings.Lines(neon) {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == dynamicKey:
			inList = true
		case !inList || trimmed == token.TextNone || strings.HasPrefix(trimmed, neonComment):
		case strings.HasPrefix(trimmed, listItem):
			out = append(out, strings.TrimSpace(strings.TrimPrefix(trimmed, listItem)))
		default:
			inList = false
		}
	}
	return out
}

func constantsSource(bootstrap, neon string) (string, error) {
	dynamic := dynamicNames(neon)
	var b strings.Builder
	b.WriteString(fileStart)
	ints := folded{}
	err := parser.Inspect(bootstrap, target, func(tree *ast.File) {
		resolved := names.Resolve(tree, bootstrap)
		index := project.New(nil, target)
		index.Set(bootstrapPath, symbols.Build(tree, bootstrap, resolved))
		cb := codex.New(index, target)
		scan := codex.Scan(tree, bootstrap, resolved)
		cb.Set(bootstrapPath, scan)
		arena := types.NewArena()
		result := analyzer.New(cb, analyzer.Configure(analyzer.DefaultLevel)).
			Inspect(analyzer.Input{Tree: tree, Src: bootstrap, Names: resolved, Scan: scan}, arena)
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			call, ok := ast.As[ast.Call](n)
			if !ok {
				return true
			}
			fetch, ok := ast.As[ast.ConstFetch](call.Callee())
			args := call.Args().Args()
			if !ok || !strings.EqualFold(fetch.Name().Span().Text(bootstrap), token.TextDefine) || args.Len() != defineArgs {
				return true
			}
			name := result.TypeOf(args.At(0).Value().ID())
			if name.Kind() != types.KindStringLit {
				return false
			}
			if slices.Contains(dynamic, name.Literal()) {
				b.WriteString(varDoc + arena.Generalize(result.TypeOf(args.At(1).Value().ID())).String() + varDocEnd)
			}
			value := args.At(1).Value().Span().Text(bootstrap)
			if v, ok := ints.eval(args.At(1).Value(), bootstrap); ok {
				ints[name.Literal()] = v
				value = strconv.FormatInt(v, decimal)
			}
			b.WriteString(constAt + name.Literal() + assign + value + statementEnd)
			return false
		})
	})
	return b.String(), err
}

type folded map[string]int64

func (f folded) eval(e ast.Expr, src string) (int64, bool) {
	switch e.Kind() {
	case ast.KindLiteral:
		if ast.Narrow[ast.Literal](e).Token() != token.IntegerLiteral {
			return 0, false
		}
		v, err := strconv.ParseInt(e.Span().Text(src), 0, 64)
		return v, err == nil
	case ast.KindConstFetch:
		v, ok := f[ast.Narrow[ast.ConstFetch](e).Name().Span().Text(src)]
		return v, ok
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](e)
		l, lok := f.eval(b.Left(), src)
		r, rok := f.eval(b.Right(), src)
		if !lok || !rok {
			return 0, false
		}
		switch b.Op() {
		case token.Asterisk:
			v := l * r
			return v, l == 0 || v/l == r && (l != -1 || r != math.MinInt64)
		case token.BitwiseOr:
			return l | r, true
		}
	}
	return 0, false
}
