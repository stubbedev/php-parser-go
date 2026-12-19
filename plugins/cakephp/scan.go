package cakephp

import (
	"bytes"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	tableNeedle     = `\Model\Table`
	columnNeedle    = addColumnMethod + string(rune(token.CharLeftParen))
	addBehavior     = "addBehavior"
	setEntityClass  = "setEntityClass"
	setTable        = "setTable"
	setClassName    = "setClassName"
	setProperty     = "setProperty"
	classNameOption = "className"
	propertyOption  = "propertyName"
	migrationTable  = "table"
	addColumnMethod = "addColumn"
	changeColumn    = "changeColumn"
	nullOption      = "null"
	idOption        = "id"
	variablePrefix  = string(rune(token.CharDollar))
	firstArg        = 0
	secondArg       = 1
	columnArgs      = 2
)

func interesting(src []byte) bool {
	return bytes.Contains(src, []byte(tableNeedle)) || bytes.Contains(src, []byte(columnNeedle))
}

func (app *App) scan(f *discovery.File) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if decl.Name.IsNil() {
			return false
		}
		if r, ok := f.Names.Lookup(decl.Name.ID()); ok {
			app.classDecl(f, r.Name, decl)
		}
		return false
	})
}

func (app *App) classDecl(f *discovery.File, class string, decl symbols.ClassDecl) {
	if isTableClass(class) {
		app.table(class)
	}
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		b := body{app: app, f: f, class: class}
		ast.Walk(method.Body().Node(), b.visit)
	}
}

func isTableClass(class string) bool {
	return strings.Contains(class, tableNeedle+textBackslash) && strings.HasSuffix(class, suffixTable)
}

type body struct {
	app    *App
	f      *discovery.File
	class  string
	tables map[string]string
}

func (b *body) visit(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindAssign:
		assign := ast.Narrow[ast.Assign](n)
		v, isVar := ast.As[ast.Variable](assign.Target())
		call, isCall := ast.As[ast.MethodCall](assign.Value())
		if !isVar || !isCall {
			return true
		}
		if name, ok := b.migration(call); ok {
			if b.tables == nil {
				b.tables = map[string]string{}
			}
			b.tables[v.Span().Text(b.f.Src)] = name
			return false
		}
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](n)
		if _, ok := b.migration(call); ok {
			return false
		}
		return !b.tableCall(call)
	}
	return true
}

func (b *body) name(call ast.MethodCall) string {
	id, ok := ast.As[ast.IdentifierExpr](call.Name())
	if !ok {
		return token.TextNone
	}
	return id.Span().Text(b.f.Src)
}

func (b *body) onThis(call ast.MethodCall) bool {
	v, ok := ast.As[ast.Variable](call.Object())
	return ok && v.Span().Text(b.f.Src) == variablePrefix+token.TextThis
}

func (b *body) arg(call ast.MethodCall, i int) (ast.Expr, bool) {
	args := call.Args().Args()
	if args.Len() <= i {
		return ast.Expr{}, false
	}
	return args.At(i).Value(), true
}

func (b *body) text(call ast.MethodCall, i int) (string, bool) {
	x, ok := b.arg(call, i)
	if !ok {
		return token.TextNone, false
	}
	return b.f.Text(x)
}

func (b *body) option(call ast.MethodCall, i int, key string) (ast.Expr, bool) {
	x, ok := b.arg(call, i)
	options, isArray := ast.As[ast.Array](x)
	if !ok || !isArray {
		return ast.Expr{}, false
	}
	return b.f.Item(options, key)
}

func (b *body) textOption(call ast.MethodCall, i int, key string) string {
	x, ok := b.option(call, i, key)
	if !ok {
		return token.TextNone
	}
	text, _ := b.f.Text(x)
	return text
}

func (b *body) boolOption(call ast.MethodCall, i int, key string) (bool, bool) {
	x, ok := b.option(call, i, key)
	if !ok {
		return false, false
	}
	v, ok := b.f.Eval(x)
	if !ok {
		return false, false
	}
	return v.Bool()
}

func (b *body) tableCall(call ast.MethodCall) bool {
	var className, property string
	for {
		name := b.name(call)
		inner, chained := ast.As[ast.MethodCall](call.Object())
		switch {
		case chained && strings.EqualFold(name, setClassName):
			className, _ = b.text(call, firstArg)
		case chained && strings.EqualFold(name, setProperty):
			property, _ = b.text(call, firstArg)
		case chained:
		default:
			return b.own(call, name, className, property)
		}
		call = inner
	}
}

func (b *body) own(call ast.MethodCall, name, className, property string) bool {
	if !b.onThis(call) {
		return false
	}
	arg, ok := b.text(call, firstArg)
	if !ok {
		return false
	}
	if kind, ok := associationKindOf(name); ok {
		if className == token.TextNone {
			className = b.textOption(call, secondArg, classNameOption)
		}
		if property == token.TextNone {
			property = b.textOption(call, secondArg, propertyOption)
		}
		t := b.app.table(b.class)
		t.associations = append(t.associations, newAssociation(kind, arg, className, property))
		return true
	}
	switch {
	case strings.EqualFold(name, addBehavior):
		t := b.app.table(b.class)
		t.behaviors = append(t.behaviors, strings.Clone(arg))
	case strings.EqualFold(name, setEntityClass):
		b.app.table(b.class).entity = strings.Clone(arg)
	case strings.EqualFold(name, setTable):
		b.app.table(b.class).name = strings.Clone(arg)
	default:
		return false
	}
	return true
}

func (b *body) migration(call ast.MethodCall) (string, bool) {
	var columns []ast.MethodCall
	for {
		name := b.name(call)
		if strings.EqualFold(name, addColumnMethod) || strings.EqualFold(name, changeColumn) {
			columns = append(columns, call)
		}
		if strings.EqualFold(name, migrationTable) && b.onThis(call) {
			return b.migrated(call, columns)
		}
		switch object := call.Object(); object.Kind() {
		case ast.KindMethodCall:
			call = ast.Narrow[ast.MethodCall](object)
		case ast.KindVariable:
			table, ok := b.tables[object.Span().Text(b.f.Src)]
			if ok {
				b.columns(table, columns)
			}
			return table, ok
		default:
			return token.TextNone, false
		}
	}
}

func (b *body) migrated(call ast.MethodCall, columns []ast.MethodCall) (string, bool) {
	name, ok := b.text(call, firstArg)
	if !ok {
		return token.TextNone, false
	}
	if id, set := b.boolOption(call, secondArg, idOption); !set || id {
		b.app.schema(name)[idOption] = column{typ: columnInt}
	}
	b.columns(name, columns)
	return name, true
}

func (b *body) columns(table string, calls []ast.MethodCall) {
	schema := b.app.schema(table)
	for _, call := range calls {
		name, named := b.text(call, firstArg)
		kind, typed := b.text(call, secondArg)
		if !named || !typed {
			continue
		}
		typ, ok := columnTypes[strings.ToLower(kind)]
		if !ok {
			continue
		}
		nullable, _ := b.boolOption(call, columnArgs, nullOption)
		schema[strings.Clone(name)] = column{typ: typ, nullable: nullable}
	}
}

func (app *App) schema(table string) map[string]column {
	s, ok := app.schemas[table]
	if !ok {
		s = map[string]column{}
		app.schemas[strings.Clone(table)] = s
	}
	return s
}
