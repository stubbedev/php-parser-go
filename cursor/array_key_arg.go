package cursor

import (
	"github.com/stubbedev/php-parser-go/ast"
)

// ArrayKeyArgAt reads the call argument at offset off when it is an array
// literal and off is on one of its keys: a key being typed (`['lab|' => …]`),
// an item with no key yet (`['lab|']`) or the empty space between items.
// Value, Partial, Text and Quote describe that key, and ArrayKey and
// InArray are set. It reports false for a value of a keyed item, a nested
// array, or an argument that isn't an array.
func ArrayKeyArgAt(tree *ast.File, src string, off uint32) (CallArg, bool) {
	cur := cursor{src: src, off: off, grammar: tree.Version}
	call, args := cur.call(tree.Program().Node())
	if call.IsNil() {
		return CallArg{}, false
	}
	index, arg, ok := itemAt(cur, args.Args())
	if !ok || arg.IsNil() {
		return CallArg{}, false
	}
	array, ok := ast.As[ast.Array](arg.Value())
	if !ok || !cur.inBrackets(array.Span().Start, array.Span().End, array.Unclosed()) {
		return CallArg{}, false
	}
	_, item, ok := itemAt(cur, array.Items())
	if !ok {
		return CallArg{}, false
	}
	var key ast.Expr
	if !item.IsNil() {
		switch {
		case item.Unpack() || item.ByRef():
			return CallArg{}, false
		case !item.Key().IsNil() && off <= item.Key().Span().End:
			key = item.Key()
		case !item.Key().IsNil():
			return CallArg{}, false // on the item's value
		default:
			key = item.Value()
		}
	}
	out := CallArg{Call: call, Index: index, InArray: true, ArrayKey: true, src: src, args: args}
	if name := arg.Name(); !name.IsNil() {
		out.Name = name.Span().Text(src)
	}
	cur.callee(call, &out)
	out.Value, out.Partial, out.Text, out.Quote, ok = cur.classify(key)
	if !ok || out.Value == ArgName {
		return CallArg{}, false
	}
	return out, true
}
