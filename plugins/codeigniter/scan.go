package codeigniter

import (
	"bytes"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	appNamespaceConst = "APP_NAMESPACE"
	defineFunction    = "define"
	returnTypeNeedle  = string(rune(token.CharDollar)) + returnTypeProp
	createTableNeedle = createTable + string(rune(token.CharLeftParen))
	addField          = "addField"
	createTable       = "createTable"
	typeOption        = "type"
	nullOption        = "null"
	autoIncrement     = "auto_increment"
	idField           = "id"
	defineArgs        = 2
)

func interesting(src []byte) bool {
	return bytes.Contains(src, []byte(appNamespaceConst)) || bytes.Contains(src, []byte(returnTypeNeedle)) || bytes.Contains(src, []byte(createTableNeedle))
}

func (app *App) scan(f *discovery.File) {
	s := scanner{app: app, f: f, models: strings.Contains(f.Src, returnTypeNeedle)}
	ast.Walk(f.Tree.Program().Node(), s.visit)
}

type scanner struct {
	app     *App
	f       *discovery.File
	models  bool
	pending []field
}

func (s *scanner) visit(n ast.Node) bool {
	if decl, ok := symbols.ClassDeclOf(n); ok && s.models && !decl.Name.IsNil() {
		if r, ok := s.f.Names.Lookup(decl.Name.ID()); ok {
			s.app.models = append(s.app.models, strings.Clone(r.Name))
		}
	}
	switch n.Kind() {
	case ast.KindCall:
		s.define(ast.Narrow[ast.Call](n))
	case ast.KindMethodCall:
		s.forge(ast.Narrow[ast.MethodCall](n))
	}
	return true
}

func (s *scanner) define(call ast.Call) {
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	args := call.Args().Args()
	if !ok || args.Len() != defineArgs || !strings.EqualFold(fetch.Name().Span().Text(s.f.Src), defineFunction) {
		return
	}
	name, named := s.f.Text(args.At(0).Value())
	value, valued := s.f.Text(args.At(1).Value())
	if named && valued && name == appNamespaceConst {
		s.app.namespace = strings.Clone(value)
	}
}

func (s *scanner) forge(call ast.MethodCall) {
	id, ok := ast.As[ast.IdentifierExpr](call.Name())
	args := call.Args().Args()
	if !ok || args.Len() == 0 {
		return
	}
	arg := args.At(0).Value()
	switch name := id.Span().Text(s.f.Src); {
	case strings.EqualFold(name, addField):
		s.addFields(arg)
	case strings.EqualFold(name, createTable):
		if table, ok := s.f.Text(arg); ok {
			s.app.schemas[strings.Clone(table)] = append(s.app.schemas[table], s.pending...)
		}
		s.pending = nil
	}
}

func (s *scanner) addFields(arg ast.Expr) {
	if name, ok := s.f.Text(arg); ok && name == idField {
		s.pending = append(s.pending, field{name: idField, typ: columnInt})
		return
	}
	fields, ok := ast.As[ast.Array](arg)
	if !ok {
		return
	}
	for _, item := range fields.Items().All() {
		name, named := s.f.Text(item.Key())
		options, isArray := ast.As[ast.Array](item.Value())
		if !named || !isArray {
			continue
		}
		sqlType, _ := s.text(options, typeOption)
		c := column{typ: affinity(sqlType), nullable: s.flag(options, nullOption) && !s.flag(options, autoIncrement)}
		s.pending = append(s.pending, field{name: strings.Clone(name), column: c})
	}
}

func (s *scanner) text(a ast.Array, key string) (string, bool) {
	x, ok := s.f.Item(a, key)
	if !ok {
		return token.TextNone, false
	}
	return s.f.Text(x)
}

func (s *scanner) flag(a ast.Array, key string) bool {
	x, ok := s.f.Item(a, key)
	if !ok {
		return false
	}
	v, ok := s.f.Eval(x)
	if !ok {
		return false
	}
	set, _ := v.Bool()
	return set
}
