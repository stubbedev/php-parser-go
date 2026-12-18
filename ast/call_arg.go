package ast

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/token"
)

type ArgValue uint8

const (
	ArgEmpty ArgValue = iota
	ArgString
	ArgName
)

type CallArg struct {
	Call     Expr
	Function string
	Method   string
	Class    string
	Receiver Expr
	Static   bool
	New      bool
	// Attribute is set for an argument of an attribute, whose name Class
	// holds as written; Call is nil then.
	Attribute bool
	Index     int
	// Name is the argument's name when it is passed by name.
	Name    string
	InArray bool
	// ArrayKey is set by ArrayKeyArgAt: the cursor is on a key of the array
	// the argument is, or where one may be typed.
	ArrayKey bool
	Value    ArgValue
	Partial  string
	Text     string
	Quote    string
	src      string
	args     ArgList
}

type StringDim struct {
	Fetch   ArrayDimFetch
	Base    Expr
	Keys    []string
	Value   ArgValue
	Partial string
	Quote   string
}

type cursor struct {
	src     string
	off     uint32
	grammar token.Version
}

func CallArgAt(tree *File, src string, off uint32) (CallArg, bool) {
	return cursor{src: src, off: off, grammar: tree.Version}.callArg(tree)
}

// AttributeArgAt reads the argument of the attribute at offset off, as
// CallArgAt reads a call's. It reports false when a call inside the
// attribute's arguments holds off: CallArgAt reads that one.
func AttributeArgAt(tree *File, src string, off uint32) (CallArg, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var attr Attribute
	cur.visit(tree.Program().Node(), func(n Node) {
		if a, ok := As[Attribute](n); ok && cur.inArgs(a.Args()) {
			attr = a
		}
	})
	if attr.IsNil() || attr.Name().IsNil() {
		return CallArg{}, false
	}
	if call, _ := cur.call(attr.Node()); !call.IsNil() {
		return CallArg{}, false
	}
	out, ok := cur.argOf(Expr{}, attr.Args())
	if !ok {
		return CallArg{}, false
	}
	out.Attribute, out.Class = true, attr.Name().Span().Text(src)
	return out, true
}

func StringDimAt(tree *File, src string, off uint32) (StringDim, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	var fetch ArrayDimFetch
	cur.visit(tree.Program().Node(), func(n Node) {
		if f, ok := As[ArrayDimFetch](n); ok && cur.inBrackets(f.Array().Span().End, f.Span().End, f.Unclosed()) {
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

func dimKeys(src string, e Expr) (Expr, []string, bool) {
	var keys []string
	for fetch, ok := As[ArrayDimFetch](e); ok; fetch, ok = As[ArrayDimFetch](e) {
		key, isString := StringValue(fetch.Dim(), src)
		if !isString {
			return Expr{}, nil, false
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
	return StringValue(a.Arg(i), a.src)
}

func (a CallArg) Arg(i int) Expr {
	if args := a.args.Args(); i < args.Len() {
		return args.At(i).Value()
	}
	return Expr{}
}

func (a CallArg) ReceiverCall() (function, firstArg string, ok bool) {
	call, isCall := As[Call](a.Receiver)
	if !isCall || call.Args().Args().Len() == 0 {
		return "", "", false
	}
	function = FunctionName(a.src, call)
	firstArg, ok = StringValue(call.Args().Args().At(0).Value(), a.src)
	return function, firstArg, ok && function != ""
}

func LastSegment(name string) string {
	return name[strings.LastIndexByte(name, '\\')+1:]
}

func CallAt(tree *File, off uint32) (Expr, ArgList) {
	return cursor{off: off}.call(tree.Program().Node())
}

func FunctionName(src string, call Call) string {
	return className(src, call.Callee())
}

func (cur cursor) visit(n Node, f func(Node)) {
	span := n.Span()
	if cur.off < span.Start || cur.off > span.End {
		return
	}
	f(n)
	Children(n, func(c Node) { cur.visit(c, f) })
}

func (cur cursor) inBrackets(open, end uint32, unclosed bool) bool {
	return open < cur.off && (cur.off < end || unclosed && cur.off == end)
}

func (cur cursor) inArgs(args ArgList) bool {
	span := args.Span()
	return !args.IsNil() && cur.inBrackets(span.Start, span.End, args.Unclosed())
}

func argList(n Node) ArgList {
	switch n.Kind() {
	case KindCall:
		return Call{node: n.node}.Args()
	case KindMethodCall:
		return MethodCall{node: n.node}.Args()
	case KindStaticCall:
		return StaticCall{node: n.node}.Args()
	case KindNew:
		return New{node: n.node}.Args()
	}
	return ArgList{}
}

func (cur cursor) call(root Node) (Expr, ArgList) {
	var call Expr
	var args ArgList
	cur.visit(root, func(n Node) {
		if list := argList(n); cur.inArgs(list) {
			call, args = Expr{node: n.node}, list
		}
	})
	return call, args
}

func (cur cursor) callArg(tree *File) (CallArg, bool) {
	call, args := cur.call(tree.Program().Node())
	if call.IsNil() {
		return CallArg{}, false
	}
	return cur.argOf(call, args)
}

// CallArgOf reads the argument of call, a call in tree, that holds offset
// off, as CallArgAt reads the one of the innermost call there.
func CallArgOf(tree *File, src string, call Expr, off uint32) (CallArg, bool) {
	args := argList(call.Node())
	if args.IsNil() {
		return CallArg{}, false
	}
	return cursor{src: src, off: off, grammar: tree.Version}.argOf(call, args)
}

func (cur cursor) argOf(call Expr, args ArgList) (CallArg, bool) {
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
	if array, ok := As[Array](value); ok && cur.inBrackets(array.Span().Start, array.Span().End, array.Unclosed()) {
		out.InArray = true
		if value, ok = cur.arrayElement(array); !ok {
			return CallArg{}, false
		}
	}
	out.Value, out.Partial, out.Text, out.Quote, ok = cur.classify(value)
	return out, ok
}

func (cur cursor) callee(call Expr, out *CallArg) {
	switch call.Kind() {
	case KindCall:
		out.Function = FunctionName(cur.src, Call{node: call.node})
	case KindMethodCall:
		out.Receiver, out.Method = MethodCall{node: call.node}.Object(), MethodName(cur.src, call)
	case KindStaticCall:
		class := StaticCall{node: call.node}.Class()
		out.Receiver, out.Static, out.Method = class, true, MethodName(cur.src, call)
		out.Class = className(cur.src, class)
	case KindNew:
		out.New, out.Class = true, className(cur.src, New{node: call.node}.Class())
	}
}

func className(src string, e Expr) string {
	name, ok := As[ConstFetch](e)
	if !ok {
		return ""
	}
	return strings.TrimPrefix(name.Name().Span().Text(src), `\`)
}

func MethodName(src string, call Expr) string {
	_, name, _ := MemberAccess(call.Node())
	if id, ok := As[IdentifierExpr](name); ok {
		return id.Span().Text(src)
	}
	return ""
}

func (cur cursor) arrayElement(array Array) (Expr, bool) {
	for _, item := range array.Items().All() {
		if !item.IsNil() && !item.Key().IsNil() {
			return Expr{}, false
		}
	}
	_, item, ok := itemAt(cur, array.Items())
	return item.Value(), ok
}

func itemAt[T View[T]](cur cursor, items Nodes[T]) (int, T, bool) {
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

func (cur cursor) classify(e Expr) (value ArgValue, partial, text, quote string, ok bool) {
	span := e.Span()
	if e.IsNil() || IsMissing(e) || cur.off <= span.Start {
		return ArgEmpty, "", "", "", true
	}
	switch e.Kind() {
	case KindLiteral:
		tok := Literal{node: e.node}.Token()
		closed := tok == token.ConstantString
		if !closed && tok != token.EncapsedAndWhitespace || cur.off == span.End && closed {
			return 0, "", "", "", false
		}
		return ArgString, cur.src[span.Start+1 : cur.off], cur.stringText(span, closed), cur.src[span.Start : span.Start+1], true
	case KindInterpolatedString:
		s := InterpolatedString{node: e.node}
		if s.Token() != token.DoubleQuote {
			return 0, "", "", "", false
		}
		for _, part := range s.Parts().All() {
			if part.Kind() != KindStringPart && part.Span().Start < cur.off {
				return 0, "", "", "", false
			}
		}
		closed := span.End-span.Start > 1 && cur.src[span.End-1] == '"'
		return ArgString, cur.src[span.Start+1 : cur.off], cur.stringText(span, closed), `"`, true
	case KindConstFetch:
		return ArgName, cur.src[span.Start:cur.off], span.Text(cur.src), "", true
	}
	return 0, "", "", "", false
}

func (cur cursor) stringText(span Span, closed bool) string {
	if closed {
		return cur.src[span.Start+1 : span.End-1]
	}
	return cur.src[span.Start+1 : span.End]
}
