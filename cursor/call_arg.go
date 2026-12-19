package cursor

import (
	"slices"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type ArgValue uint8

const (
	ArgEmpty ArgValue = iota
	ArgString
	ArgName
)

type CallKind uint8

const (
	CallFunction CallKind = iota
	CallMethod
	CallStatic
	CallNew
	// CallAttribute is an argument of an attribute, whose name Class holds
	// as written; Call is nil then.
	CallAttribute
)

type CallArg struct {
	Call     ast.Expr
	Function string
	Method   string
	Class    string
	Receiver ast.Expr
	Kind     CallKind
	Index    int
	// Name is the argument's name when it is passed by name.
	Name    string
	InArray bool
	// ArrayKey is set by ArrayKeyArgAt: the cursor is on a key of the array
	// the argument is, or where one may be typed.
	ArrayKey bool
	Value    ArgValue
	Partial  string
	Text     string
	Quote    byte
	src      string
	args     ast.ArgList
}

type StringDim struct {
	Fetch   ast.ArrayDimFetch
	Base    ast.Expr
	Keys    []string
	Value   ArgValue
	Partial string
	Quote   byte
}

type cursor struct {
	src     string
	off     uint32
	grammar token.Version
}

func CallArgAt(tree *ast.File, src string, off uint32) (CallArg, bool) {
	return cursor{src: src, off: off, grammar: tree.Version}.callArg(tree)
}

// AttributeArgAt reads the argument of the attribute at offset off, as
// CallArgAt reads a call's. It reports false when a call inside the
// attribute's arguments holds off: CallArgAt reads that one.
func AttributeArgAt(tree *ast.File, src string, off uint32) (CallArg, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var attr ast.Attribute
	cur.visit(tree.Program().Node(), func(n ast.Node) {
		if a, ok := ast.As[ast.Attribute](n); ok && cur.inArgs(a.Args()) {
			attr = a
		}
	})
	if attr.IsNil() || attr.Name().IsNil() {
		return CallArg{}, false
	}
	if call, _ := cur.call(attr.Node()); !call.IsNil() {
		return CallArg{}, false
	}
	out, ok := cur.argOf(ast.Expr{}, attr.Args())
	if !ok {
		return CallArg{}, false
	}
	out.Kind, out.Class = CallAttribute, attr.Name().Span().Text(src)
	return out, true
}

func StringDimAt(tree *ast.File, src string, off uint32) (StringDim, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var fetch ast.ArrayDimFetch
	cur.visit(tree.Program().Node(), func(n ast.Node) {
		if f, ok := ast.As[ast.ArrayDimFetch](n); ok && cur.inBrackets(f.Array().Span().End, f.Span().End, f.Unclosed()) {
			fetch = f
		}
	})
	if fetch.IsNil() {
		return StringDim{}, false
	}
	value, partial, _, quote, ok := cur.classify(fetch.Dim())
	if !ok || value == ArgName {
		return StringDim{}, false
	}
	base, keys, ok := dimKeys(cur.src, fetch.Array())
	if !ok {
		return StringDim{}, false
	}
	return StringDim{Fetch: fetch, Base: base, Keys: keys, Value: value, Partial: partial, Quote: quote}, true
}

func dimKeys(src string, e ast.Expr) (ast.Expr, []string, bool) {
	var keys []string
	for fetch, ok := ast.As[ast.ArrayDimFetch](e); ok; fetch, ok = ast.As[ast.ArrayDimFetch](e) {
		key, isString := ast.StringValue(fetch.Dim(), src)
		if !isString {
			return ast.Expr{}, nil, false
		}
		keys = append(keys, key)
		e = fetch.Array()
	}
	slices.Reverse(keys)
	return e, keys, true
}

// Source is the text of the file the call is in.
func (a CallArg) Source() string {
	return a.src
}

func (a CallArg) ArgCount() int {
	return a.args.Args().Len()
}

func (a CallArg) StringArg(i int) (string, bool) {
	return ast.StringValue(a.Arg(i), a.src)
}

func (a CallArg) Arg(i int) ast.Expr {
	if args := a.args.Args(); i < args.Len() {
		return args.At(i).Value()
	}
	return ast.Expr{}
}

func (a CallArg) ReceiverCall() (function, firstArg string, ok bool) {
	call, isCall := ast.As[ast.Call](a.Receiver)
	if !isCall || call.Args().Args().Len() == 0 {
		return token.TextNone, token.TextNone, false
	}
	function = ast.FunctionName(a.src, call)
	firstArg, ok = ast.StringValue(call.Args().Args().At(0).Value(), a.src)
	return function, firstArg, ok && function != token.TextNone
}

func CallAt(tree *ast.File, off uint32) (ast.Expr, ast.ArgList) {
	return cursor{off: off}.call(tree.Program().Node())
}

func (cur cursor) visit(n ast.Node, f func(ast.Node)) {
	span := n.Span()
	if cur.off < span.Start || cur.off > span.End {
		return
	}
	f(n)
	ast.Children(n, func(c ast.Node) { cur.visit(c, f) })
}

func (cur cursor) inBrackets(open, end uint32, unclosed bool) bool {
	return open < cur.off && (cur.off < end || unclosed && cur.off == end)
}

func (cur cursor) inArgs(args ast.ArgList) bool {
	span := args.Span()
	return !args.IsNil() && cur.inBrackets(span.Start, span.End, args.Unclosed())
}

func (cur cursor) call(root ast.Node) (ast.Expr, ast.ArgList) {
	var call ast.Expr
	var args ast.ArgList
	cur.visit(root, func(n ast.Node) {
		if list := ast.ArgsOf(n); cur.inArgs(list) {
			call, args = ast.Narrow[ast.Expr](n), list
		}
	})
	return call, args
}

func (cur cursor) callArg(tree *ast.File) (CallArg, bool) {
	call, args := cur.call(tree.Program().Node())
	if call.IsNil() {
		return CallArg{}, false
	}
	return cur.argOf(call, args)
}

// CallArgOf reads the argument of call, a call in tree, that holds offset
// off, as CallArgAt reads the one of the innermost call there.
func CallArgOf(tree *ast.File, src string, call ast.Expr, off uint32) (CallArg, bool) {
	args := ast.ArgsOf(call.Node())
	if args.IsNil() {
		return CallArg{}, false
	}
	return cursor{src: src, off: off, grammar: tree.Version}.argOf(call, args)
}

func (cur cursor) argOf(call ast.Expr, args ast.ArgList) (CallArg, bool) {
	index, arg, ok := itemAt(cur, args.Args())
	if !ok {
		return CallArg{}, false
	}
	out := CallArg{Call: call, Index: index, src: cur.src, args: args}
	cur.callee(call, &out)
	value := arg.Value()
	if name := arg.Name(); !name.IsNil() {
		out.Name = name.Span().Text(cur.src)
	}
	if array, ok := ast.As[ast.Array](value); ok && cur.inBrackets(array.Span().Start, array.Span().End, array.Unclosed()) {
		out.InArray = true
		if value, ok = cur.arrayElement(array); !ok {
			return CallArg{}, false
		}
	}
	out.Value, out.Partial, out.Text, out.Quote, ok = cur.classify(value)
	return out, ok
}

func (cur cursor) callee(call ast.Expr, out *CallArg) {
	switch call.Kind() {
	case ast.KindCall:
		out.Function = ast.FunctionName(cur.src, ast.Narrow[ast.Call](call))
	case ast.KindMethodCall:
		out.Kind, out.Receiver, out.Method = CallMethod, ast.Narrow[ast.MethodCall](call).Object(), ast.MethodName(cur.src, call)
	case ast.KindStaticCall:
		class := ast.Narrow[ast.StaticCall](call).Class()
		out.Receiver, out.Kind, out.Method = class, CallStatic, ast.MethodName(cur.src, call)
		out.Class = ast.ClassName(cur.src, class)
	case ast.KindNew:
		out.Kind, out.Class = CallNew, ast.ClassName(cur.src, ast.Narrow[ast.New](call).Class())
	}
}

func (cur cursor) arrayElement(array ast.Array) (ast.Expr, bool) {
	for _, item := range array.Items().All() {
		if !item.IsNil() && !item.Key().IsNil() {
			return ast.Expr{}, false
		}
	}
	_, item, ok := itemAt(cur, array.Items())
	return item.Value(), ok
}

func itemAt[T ast.View[T]](cur cursor, items ast.Nodes[T]) (int, T, bool) {
	var none T
	prevEnd, i := uint32(0), 0
	for _, item := range items.All() {
		if item.IsNil() {
			continue
		}
		span := item.Span()
		if cur.off < span.Start {
			if i == 0 || cur.tokenIn(prevEnd, cur.off, token.Comma) {
				return i, none, true
			}
			return 0, none, false
		}
		if cur.off <= span.End {
			return i, item, true
		}
		prevEnd = span.End
		i++
	}
	if i == 0 || cur.tokenIn(prevEnd, cur.off, token.Comma) {
		return i, none, true
	}
	return 0, none, false
}

func (cur cursor) tokenIn(from, to uint32, kind token.Kind) bool {
	for _, tok := range lexer.LexCode(cur.src[from:to], cur.grammar) {
		if tok.Kind == kind {
			return true
		}
	}
	return false
}

func (cur cursor) classify(e ast.Expr) (value ArgValue, partial, text string, quote byte, ok bool) {
	span := e.Span()
	if e.IsNil() || ast.IsMissing(e) || cur.off <= span.Start {
		return ArgEmpty, token.TextNone, token.TextNone, 0, true
	}
	switch e.Kind() {
	case ast.KindLiteral:
		tok := ast.Narrow[ast.Literal](e).Token()
		closed := tok == token.ConstantString
		if !closed && tok != token.EncapsedAndWhitespace || cur.off == span.End && closed {
			return 0, token.TextNone, token.TextNone, 0, false
		}
		return ArgString, cur.src[span.Start+1 : cur.off], cur.stringText(span, closed), cur.src[span.Start], true
	case ast.KindInterpolatedString:
		s := ast.Narrow[ast.InterpolatedString](e)
		if s.Token() != token.DoubleQuote {
			return 0, token.TextNone, token.TextNone, 0, false
		}
		for _, part := range s.Parts().All() {
			if part.Kind() != ast.KindStringPart && part.Span().Start < cur.off {
				return 0, token.TextNone, token.TextNone, 0, false
			}
		}
		closed := span.End-span.Start > 1 && cur.src[span.End-1] == token.CharDoubleQuote
		return ArgString, cur.src[span.Start+1 : cur.off], cur.stringText(span, closed), token.CharDoubleQuote, true
	case ast.KindConstFetch:
		return ArgName, cur.src[span.Start:cur.off], span.Text(cur.src), 0, true
	}
	return 0, token.TextNone, token.TextNone, 0, false
}

func (cur cursor) stringText(span ast.Span, closed bool) string {
	if closed {
		return cur.src[span.Start+1 : span.End-1]
	}
	return cur.src[span.Start+1 : span.End]
}
