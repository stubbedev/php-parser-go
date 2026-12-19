package cursor_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/cursor"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	callArgCases          = "call_args.txt"
	callArgRejectedCases  = "call_args_rejected.txt"
	stringDimCases        = "string_dims.txt"
	stringDimRejected     = "string_dims_rejected.txt"
	stringArgCases        = "string_args.txt"
	nameSlotCases         = "name_slots.txt"
	nameSlotRejectedCases = "name_slots_rejected.txt"
	memberAccessCases     = "member_access.txt"
	receiverCallCases     = "receiver_calls.txt"
	cursorMarker          = "|"
	altCursorMarker       = "‸"
	sourcePrefix          = token.TextOpenTag + string(rune(token.CharNewline))
	callKindFunction      = "function"
	callKindMethod        = "method"
	callKindStatic        = "static"
	callKindNew           = "new"
	callKindAttribute     = "attribute"
	argValueEmpty         = "empty"
	argValueString        = "string"
	argValueName          = "name"
	nameKindNew           = "new"
	nameKindUse           = "use"
	nameKindAttribute     = "attribute"
	nameKindPipe          = "pipe"
	callKindField         = "call kind"
	argValueField         = "argument value"
	nameKindField         = "name kind"
	stringArgsCode        = "f('a|', [], \"b\", $c)"
	stringArgCount        = 4
	stringValueCode       = "f('a', 1|);"
	stringValueFirst      = "a"
	stringDimBase         = "$a"
	callAtCode            = "f(1, g(|2));"
	callAtCall            = "g(2)"
	callArgOfCode         = "f('a', 'b|');"
	callArgOfPartial      = "b"
	bareNewCode           = "new Foo;|"
	bareNewOffset         = 6
	attributeArgCode      = `#[\Symfony\Autowire(value: 'x', param: 'app.|')] function f() {}`
	attributeArgClass     = `\Symfony\Autowire`
	attributeArgName      = "param"
	attributeArgPartial   = "app."
	attributeInnerCall    = `#[Autowire(new Expression('a|'))] function f() {}`
	attributeOuterCall    = `#[Autowire('x')] function f() { g('|'); }`
	namedArgCode          = `f(1, name: '|');`
	namedArgName          = "name"
	errUnknownField       = "unknown %s %q"
	errNoCursor           = "no cursor in %q"
	errOK                 = "ok = %v, want %v (%#v)"
	errCallInArray        = "call %v, in array %v"
	errGotWant            = "got %#v, want %#v"
	errStringDim          = "got %#v, %v"
	errStringDimBase      = "base %q"
	errNoCallArgument     = "no call argument"
	errStringArg          = "argument %d = %q, %v"
	errArgCount           = "ArgCount = %d, want %d"
	errFirstArgument      = "first argument = %q, %v"
	errIntegerIsString    = "an integer is not a string"
	errNameSlot           = "got %#v, %v; want %#v, %v"
	errMemberAccess       = "MemberAccessAt(%q) receiver %q static %v, want %q %v"
	errCallAt             = "CallAt = %q, %d arguments"
	errNoCallArgumentIn   = "no call argument in %q"
	errReceiverCall       = "ReceiverCall(%q) = %q, %q, %v; want %q, %q, %v"
	errCallArgOf          = "CallArgOf = %+v, %v"
	errBareNew            = "new without parentheses has no argument"
	errNameIsNoCall       = "a name is no call"
	errAttributeArg       = "got %+v, %v"
	errInnerCall          = "a call inside the attribute's arguments was read as the attribute's argument"
	errOuterCall          = "a call outside the attribute was read as its argument"
	errNamedArg           = "named call argument: got %+v, %v"
)

var (
	callKinds = map[string]cursor.CallKind{
		callKindFunction:  cursor.CallFunction,
		callKindMethod:    cursor.CallMethod,
		callKindStatic:    cursor.CallStatic,
		callKindNew:       cursor.CallNew,
		callKindAttribute: cursor.CallAttribute,
	}
	argValues = map[string]cursor.ArgValue{
		argValueEmpty:  cursor.ArgEmpty,
		argValueString: cursor.ArgString,
		argValueName:   cursor.ArgName,
	}
	nameKinds = map[string]cursor.NameKind{
		nameKindNew:       cursor.NameNew,
		nameKindUse:       cursor.NameUse,
		nameKindAttribute: cursor.NameAttribute,
		nameKindPipe:      cursor.NamePipe,
	}
)

func named[T any](tb testing.TB, field string, names map[string]T, name string) T {
	tb.Helper()
	v, ok := names[name]
	if !ok {
		tb.Fatalf(errUnknownField, field, name)
	}
	return v
}

func quoteOf(field string) byte {
	if field == token.TextNone {
		return 0
	}
	return field[0]
}

// cursorTree parses sourcePrefix followed by marked, with the cursor where
// marked has a cursorMarker (or an altCursorMarker, for code that holds a
// cursorMarker).
func cursorTree(t *testing.T, marked string) (*ast.File, string, uint32) {
	t.Helper()
	marker := cursorMarker
	if strings.Contains(marked, altCursorMarker) {
		marker = altCursorMarker
	}
	before, after, ok := strings.Cut(marked, marker)
	if !ok {
		t.Fatalf(errNoCursor, marked)
	}
	src := sourcePrefix + before + after
	return mustParse(t, src, token.Latest), src, uint32(len(sourcePrefix) + len(before))
}

func callArgAt(t *testing.T, marked string) (cursor.CallArg, bool) {
	t.Helper()
	file, src, off := cursorTree(t, marked)
	return cursor.CallArgAt(file, src, off)
}

func TestCallArg(t *testing.T) {
	for _, c := range casefile.Fixed(t, callArgCases, 12) {
		name, code, inArray := c[0], c[1], casefile.Bool(t, c[2])
		want := cursor.CallArg{
			Kind: named(t, callKindField, callKinds, c[3]), Function: c[4], Method: c[5], Class: c[6],
			Index: casefile.Int(t, c[7]), Value: named(t, argValueField, argValues, c[8]), Partial: c[9], Text: c[10], Quote: quoteOf(c[11]),
		}
		t.Run(name, func(t *testing.T) {
			arg, ok := callArgAt(t, code)
			if !ok {
				t.Fatalf(errOK, ok, true, arg)
			}
			if arg.Call.IsNil() || arg.InArray != inArray {
				t.Fatalf(errCallInArray, arg.Call.Kind(), arg.InArray)
			}
			got := cursor.CallArg{
				Function: arg.Function, Method: arg.Method, Class: arg.Class, Kind: arg.Kind,
				Index: arg.Index, Value: arg.Value, Partial: arg.Partial, Text: arg.Text, Quote: arg.Quote,
			}
			if got != want {
				t.Fatalf(errGotWant, got, want)
			}
		})
	}
	for _, c := range casefile.Fixed(t, callArgRejectedCases, 2) {
		name, code := c[0], c[1]
		t.Run(name, func(t *testing.T) {
			if arg, ok := callArgAt(t, code); ok {
				t.Fatalf(errOK, ok, false, arg)
			}
		})
	}
}

func TestStringDim(t *testing.T) {
	for _, c := range casefile.Read(t, stringDimCases) {
		code, value, partial, keys := c[0], named(t, argValueField, argValues, c[1]), c[2], c[3:]
		t.Run(code, func(t *testing.T) {
			file, src, off := cursorTree(t, code)
			dim, ok := cursor.StringDimAt(file, src, off)
			if !ok || dim.Value != value || dim.Partial != partial || dim.Fetch.IsNil() || !slices.Equal(dim.Keys, keys) {
				t.Fatalf(errStringDim, dim, ok)
			}
			if dim.Base.Span().Text(src) != stringDimBase {
				t.Fatalf(errStringDimBase, dim.Base.Span().Text(src))
			}
		})
	}
	for _, code := range casefile.Strings(t, stringDimRejected) {
		t.Run(code, func(t *testing.T) {
			file, src, off := cursorTree(t, code)
			if dim, ok := cursor.StringDimAt(file, src, off); ok {
				t.Fatalf(errStringDim, dim, ok)
			}
		})
	}
}

func TestStringArg(t *testing.T) {
	arg, ok := callArgAt(t, stringArgsCode)
	if !ok {
		t.Fatal(errNoCallArgument)
	}
	for _, c := range casefile.Fixed(t, stringArgCases, 3) {
		i, want, wantOK := casefile.Int(t, c[0]), c[1], casefile.Bool(t, c[2])
		if got, ok := arg.StringArg(i); ok != wantOK || ok && got != want {
			t.Errorf(errStringArg, i, got, ok)
		}
	}
	if n := arg.ArgCount(); n != stringArgCount {
		t.Errorf(errArgCount, n, stringArgCount)
	}
}

func TestStringValueOfACallArgument(t *testing.T) {
	_, src, _ := cursorTree(t, stringValueCode)
	arg, _ := callArgAt(t, stringValueCode)
	args := treetest.As[ast.Call](t, arg.Call).Args().Args()
	if v, ok := ast.StringValue(args.At(0).Value(), src); !ok || v != stringValueFirst {
		t.Errorf(errFirstArgument, v, ok)
	}
	if _, ok := ast.StringValue(args.At(1).Value(), src); ok {
		t.Error(errIntegerIsString)
	}
}

func TestNameSlot(t *testing.T) {
	check := func(name, code string, wantOK bool, want cursor.NameSlot) {
		t.Run(name, func(t *testing.T) {
			file, src, off := cursorTree(t, code)
			slot, ok := cursor.NameSlotAt(file, src, off)
			if ok != wantOK || slot != want {
				t.Fatalf(errNameSlot, slot, ok, want, wantOK)
			}
		})
	}
	for _, c := range casefile.Fixed(t, nameSlotCases, 4) {
		check(c[0], c[1], true, cursor.NameSlot{Kind: named(t, nameKindField, nameKinds, c[2]), Partial: c[3]})
	}
	for _, c := range casefile.Fixed(t, nameSlotRejectedCases, 2) {
		check(c[0], c[1], false, cursor.NameSlot{})
	}
}

func TestMemberAccessAt(t *testing.T) {
	for _, c := range casefile.Fixed(t, memberAccessCases, 3) {
		code, wantReceiver, wantStatic := c[0], c[1], casefile.Bool(t, c[2])
		file, src, off := cursorTree(t, code)
		receiver, _, static := ast.MemberAccess(cursor.MemberAccessAt(file.Program().Node(), off).Node())
		got := token.TextNone
		if !receiver.IsNil() {
			got = receiver.Span().Text(src)
		}
		if got != wantReceiver || !receiver.IsNil() && static != wantStatic {
			t.Errorf(errMemberAccess, code, got, static, wantReceiver, wantStatic)
		}
	}
}

func TestCallAt(t *testing.T) {
	file, src, off := cursorTree(t, callAtCode)
	call, args := cursor.CallAt(file, off)
	if call.IsNil() || call.Span().Text(src) != callAtCall || args.Args().Len() != 1 {
		t.Errorf(errCallAt, call.Span().Text(src), args.Args().Len())
	}
}

func TestReceiverCall(t *testing.T) {
	for _, c := range casefile.Fixed(t, receiverCallCases, 4) {
		code, wantFunction, wantFirst, wantOK := c[0], c[1], c[2], casefile.Bool(t, c[3])
		arg, ok := callArgAt(t, code)
		if !ok {
			t.Fatalf(errNoCallArgumentIn, code)
		}
		function, first, ok := arg.ReceiverCall()
		if function != wantFunction || first != wantFirst || ok != wantOK {
			t.Errorf(errReceiverCall, code, function, first, ok, wantFunction, wantFirst, wantOK)
		}
	}
}

func TestCallArgOf(t *testing.T) {
	file, src, off := cursorTree(t, callArgOfCode)
	call := treetest.As[ast.ExprStmt](t, file.Program().Stmts().At(0)).Expr()
	if arg, ok := cursor.CallArgOf(file, src, call, off); !ok || arg.Index != 1 || arg.Partial != callArgOfPartial {
		t.Errorf(errCallArgOf, arg, ok)
	}
	bare, bareSrc, _ := cursorTree(t, bareNewCode)
	newFoo := treetest.As[ast.ExprStmt](t, bare.Program().Stmts().At(0)).Expr()
	if _, ok := cursor.CallArgOf(bare, bareSrc, newFoo, bareNewOffset); ok {
		t.Error(errBareNew)
	}
	if _, ok := cursor.CallArgOf(file, src, treetest.As[ast.Call](t, call).Callee(), off); ok {
		t.Error(errNameIsNoCall)
	}
}

func TestAttributeArg(t *testing.T) {
	tree, src, off := cursorTree(t, attributeArgCode)
	arg, ok := cursor.AttributeArgAt(tree, src, off)
	if !ok || arg.Kind != cursor.CallAttribute || arg.Class != attributeArgClass || arg.Index != 1 || arg.Name != attributeArgName || arg.Partial != attributeArgPartial || !arg.Call.IsNil() {
		t.Errorf(errAttributeArg, arg, ok)
	}
	tree, src, off = cursorTree(t, attributeInnerCall)
	if _, ok := cursor.AttributeArgAt(tree, src, off); ok {
		t.Error(errInnerCall)
	}
	tree, src, off = cursorTree(t, attributeOuterCall)
	if _, ok := cursor.AttributeArgAt(tree, src, off); ok {
		t.Error(errOuterCall)
	}
	tree, src, off = cursorTree(t, namedArgCode)
	if arg, ok := cursor.CallArgAt(tree, src, off); !ok || arg.Name != namedArgName || arg.Kind == cursor.CallAttribute {
		t.Errorf(errNamedArg, arg, ok)
	}
}
