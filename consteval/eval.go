package consteval

import (
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	trueText           = "1"
	decimal            = 10
	anyBase            = 0
	constantTrue       = "true"
	constantFalse      = "false"
	constantNull       = "null"
	directorySeparator = "DIRECTORY_SEPARATOR"
	classKeyword       = "class"
	minDirnameLevels   = 1
)

var functions = map[string]func([]Value) (Value, bool){
	"dirname": func(args []Value) (Value, bool) {
		switch len(args) {
		case 1:
			return dirname(args[0], minDirnameLevels)
		case 2:
			levels, ok := args[1].Int()
			if !ok || levels < minDirnameLevels {
				return Value{}, false
			}
			return dirname(args[0], levels)
		}
		return Value{}, false
	},
}

var scopeWriters = map[string]bool{"extract": true, "parse_str": true}

type Evaluator struct {
	src   string
	names *names.Table
	vars  map[string]Value
}

func New(src string, table *names.Table) Evaluator {
	return Evaluator{src: src, names: table}
}

func Returned(tree *ast.File, src string, table *names.Table) (Value, bool) {
	e := New(src, table)
	for s := range tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return e.Eval(ret.Value())
		}
		e.Exec(s)
	}
	return Value{}, false
}

func (e *Evaluator) Exec(s ast.Stmt) {
	name, value, ok := e.assignment(s)
	if !ok {
		e.forget(s.Node())
		return
	}
	if v, ok := e.Eval(value); ok {
		if e.vars == nil {
			e.vars = map[string]Value{}
		}
		e.vars[name] = v
		return
	}
	e.forget(value.Node())
	delete(e.vars, name)
}

func (e *Evaluator) assignment(s ast.Stmt) (string, ast.Expr, bool) {
	stmt, ok := ast.As[ast.ExprStmt](s)
	if !ok {
		return "", ast.Expr{}, false
	}
	assign, ok := ast.As[ast.Assign](stmt.Expr())
	if !ok || assign.Op() != token.Equals || assign.ByRef() {
		return "", ast.Expr{}, false
	}
	v, ok := ast.As[ast.Variable](assign.Target())
	if !ok {
		return "", ast.Expr{}, false
	}
	return e.variableName(v), assign.Value(), true
}

func (e *Evaluator) variableName(v ast.Variable) string {
	return strings.TrimPrefix(v.Span().Text(e.src), string(rune(token.CharDollar)))
}

func (e *Evaluator) forget(n ast.Node) {
	if len(e.vars) == 0 {
		return
	}
	ast.Walk(n, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindVariable:
			delete(e.vars, e.variableName(ast.Narrow[ast.Variable](n)))
		case ast.KindInclude, ast.KindEval, ast.KindVariableVariable:
			clear(e.vars)
		case ast.KindCall:
			if fetch, ok := ast.As[ast.ConstFetch](ast.Narrow[ast.Call](n).Callee()); ok && scopeWriters[strings.ToLower(e.globalName(fetch.Name()))] {
				clear(e.vars)
			}
		}
		return true
	})
}

func (e *Evaluator) Eval(x ast.Expr) (Value, bool) {
	if x.IsNil() {
		return Value{}, false
	}
	switch x.Kind() {
	case ast.KindLiteral:
		return e.literal(ast.Narrow[ast.Literal](x))
	case ast.KindMagicConst:
		return e.magic(ast.Narrow[ast.MagicConst](x))
	case ast.KindConstFetch:
		return e.constant(ast.Narrow[ast.ConstFetch](x))
	case ast.KindClassConstFetch:
		return e.className(ast.Narrow[ast.ClassConstFetch](x))
	case ast.KindBinary:
		return e.binary(ast.Narrow[ast.Binary](x))
	case ast.KindCall:
		return e.call(ast.Narrow[ast.Call](x))
	case ast.KindArray:
		return e.array(ast.Narrow[ast.Array](x))
	case ast.KindVariable:
		v, ok := e.vars[e.variableName(ast.Narrow[ast.Variable](x))]
		return v, ok
	}
	return Value{}, false
}

func (e *Evaluator) literal(lit ast.Literal) (Value, bool) {
	switch lit.Token() {
	case token.ConstantString:
		s, ok := ast.StringValue(lit.Expr(), e.src)
		return stringValue(s), ok
	case token.IntegerLiteral:
		digits := strings.ReplaceAll(lit.Span().Text(e.src), string(rune(token.CharUnderscore)), "")
		n, err := strconv.ParseInt(digits, anyBase, 64)
		return intValue(n), err == nil
	}
	return Value{}, false
}

func (e *Evaluator) magic(m ast.MagicConst) (Value, bool) {
	switch m.Token() {
	case token.DirConst:
		return pathValue(currentDir), true
	case token.FileConst:
		return Value{kind: ThisFile}, true
	case token.NamespaceConst:
		return stringValue(e.names.Namespace(m.Span().Start)), true
	}
	return Value{}, false
}

func (e *Evaluator) globalName(n ast.Name) string {
	if r, ok := e.names.Lookup(n.ID()); ok {
		return r.Effective()
	}
	return strings.TrimPrefix(n.Span().Text(e.src), string(rune(token.CharBackslash)))
}

func (e *Evaluator) constant(fetch ast.ConstFetch) (Value, bool) {
	name := e.globalName(fetch.Name())
	switch {
	case strings.EqualFold(name, constantTrue):
		return boolValue(true), true
	case strings.EqualFold(name, constantFalse):
		return boolValue(false), true
	case strings.EqualFold(name, constantNull):
		return Value{}, true
	case name == directorySeparator:
		return stringValue(separator), true
	}
	ref := Part{PartConstant, name}
	if r, ok := e.names.Lookup(fetch.Name().ID()); ok {
		ref.Text = r.Name
		if r.Fallback {
			ref.Kind = PartConstantOrGlobal
		}
	}
	return Value{kind: Composite, parts: []Part{ref}}, true
}

func (e *Evaluator) className(fetch ast.ClassConstFetch) (Value, bool) {
	id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
	if !ok || !strings.EqualFold(id.Span().Text(e.src), classKeyword) {
		return Value{}, false
	}
	class, ok := ast.As[ast.ConstFetch](fetch.Class())
	if !ok {
		return Value{}, false
	}
	r, ok := e.names.Lookup(class.Name().ID())
	return stringValue(r.Name), ok
}

func (e *Evaluator) binary(b ast.Binary) (Value, bool) {
	if b.Op() != token.Dot {
		return Value{}, false
	}
	left, ok := e.Eval(b.Left())
	if !ok {
		return Value{}, false
	}
	right, ok := e.Eval(b.Right())
	if !ok {
		return Value{}, false
	}
	return concat(left, right)
}

func concat(left, right Value) (Value, bool) {
	r, rightText := right.concatText()
	if left.kind == Path && rightText {
		if v, ok := appendToPath(left.text, r); ok {
			return v, true
		}
	}
	if l, ok := left.concatText(); ok && rightText {
		return stringValue(l + r), true
	}
	return composite(left, right)
}

func (e *Evaluator) call(c ast.Call) (Value, bool) {
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return Value{}, false
	}
	fn, ok := functions[strings.ToLower(e.globalName(fetch.Name()))]
	if !ok {
		return Value{}, false
	}
	args := c.Args().Args()
	values := make([]Value, 0, args.Len())
	for _, arg := range args.All() {
		if !arg.Name().IsNil() || arg.Unpack() || arg.Placeholder() {
			return Value{}, false
		}
		v, ok := e.Eval(arg.Value())
		if !ok {
			return Value{}, false
		}
		values = append(values, v)
	}
	return fn(values)
}

func (e *Evaluator) array(a ast.Array) (Value, bool) {
	if a.Unclosed() {
		return Value{}, false
	}
	items := make([]Item, 0, a.Items().Len())
	at := make(map[itemKey]int, a.Items().Len())
	var next int64
	for _, item := range a.Items().All() {
		if item.IsNil() || item.ByRef() || item.Unpack() {
			return Value{}, false
		}
		value, ok := e.Eval(item.Value())
		if !ok {
			return Value{}, false
		}
		key := intValue(next)
		if !item.Key().IsNil() {
			if key, ok = e.Eval(item.Key()); !ok {
				return Value{}, false
			}
			key = arrayKey(key)
		}
		if key.kind != Int && key.kind != String {
			return Value{}, false
		}
		if key.kind == Int && key.num >= next {
			next = key.num + 1
		}
		k := key.key()
		if i, ok := at[k]; ok {
			items[i].Value = value
			continue
		}
		at[k] = len(items)
		items = append(items, Item{Key: key, Value: value})
	}
	return Value{kind: Array, items: items}, true
}
