package doctrine

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const variablePrefix = string(rune(token.CharDollar))

type valueKind uint8

const (
	noValue valueKind = iota
	textValue
	classValue
	boolValue
	constValue
)

type value struct {
	kind  valueKind
	text  string
	class string
	truth bool
}

type arg struct {
	key string
	v   value
}

type source struct {
	src   string
	names *names.Table
	eval  consteval.Evaluator
	args  []arg
	lower []byte
}

func (m *Mapping) readSource(path, src string) error {
	err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
		table := names.Resolve(tree, src)
		s := &source{src: src, names: table, eval: consteval.New(src, table)}
		ast.Walk(tree.Program().Node(), func(n ast.Node) bool {
			if decl, ok := ast.As[ast.ClassDecl](n); ok {
				m.add(s.class(decl))
			}
			return true
		})
	})
	if err != nil {
		return fmt.Errorf(errParsing, path, err)
	}
	return nil
}

func (s *source) class(decl ast.ClassDecl) entity {
	var e entity
	if decl.Name().IsNil() {
		return e
	}
	r, ok := s.names.Lookup(decl.Name().ID())
	if !ok {
		return e
	}
	mapped := false
	namespace := s.names.Namespace(decl.Span().Start)
	s.mappings(decl.Attrs(), decl.Doc(), func(ro role, args []arg) {
		if ro.kind != roleEntity && ro.kind != roleSuperclass {
			return
		}
		mapped = true
		e.manager, e.superclass = ro.manager, ro.kind == roleSuperclass
		for _, a := range args {
			if a.key == argRepositoryClass {
				e.repository = a.v.className(namespace)
			}
		}
	})
	if !mapped {
		return entity{}
	}
	e.class = strings.Clone(r.Name)
	for _, m := range decl.Members().All() {
		if p, ok := ast.As[ast.Property](m); ok {
			for _, item := range p.Items().All() {
				e.fields = s.field(e.fields, namespace, item.Var(), p.Attrs(), p.Doc())
			}
			continue
		}
		if method, ok := ast.As[ast.Method](m); ok && strings.EqualFold(method.Name().Span().Text(s.src), token.TextConstructor) {
			for _, p := range method.Params().All() {
				if p.Modifiers().Len() > 0 {
					e.fields = s.field(e.fields, namespace, p.Var(), p.Attrs(), p.Doc())
				}
			}
		}
	}
	return e
}

func (s *source) field(fields []field, namespace string, v ast.Variable, attrs ast.Nodes[ast.AttributeGroup], doc ast.Span) []field {
	f := field{name: strings.TrimPrefix(v.Span().Text(s.src), variablePrefix)}
	mapped := false
	s.mappings(attrs, doc, func(ro role, args []arg) {
		switch ro.kind {
		case roleColumn:
		case roleID:
			if f.typ.name == token.TextNone {
				f.typ.name = idType
			}
		case roleToOne:
			f.link = toOne
		case roleToMany:
			f.link = toMany
		default:
			return
		}
		mapped = true
		for _, a := range args {
			f.apply(namespace, a)
		}
	})
	if !mapped {
		return fields
	}
	f.name = strings.Clone(f.name)
	return append(fields, f)
}

func (f *field) apply(namespace string, a arg) {
	switch a.key {
	case argType:
		switch a.v.kind {
		case textValue:
			f.typ = constRef{name: strings.Clone(a.v.text)}
		case constValue:
			f.typ = constRef{class: a.v.class, name: strings.Clone(a.v.text)}
		}
	case argNullable:
		f.nullable = a.v.kind == boolValue && a.v.truth
	case argEnumType:
		f.enum = a.v.className(namespace)
	}
}

func (v value) className(namespace string) string {
	switch v.kind {
	case classValue:
		return v.class
	case textValue:
		return strings.Clone(qualifyClass(namespace, v.text))
	}
	return token.TextNone
}

func (s *source) mappings(attrs ast.Nodes[ast.AttributeGroup], doc ast.Span, visit func(role, []arg)) {
	for _, g := range attrs.All() {
		for _, a := range g.Attrs().All() {
			r, ok := s.names.Lookup(a.Name().ID())
			if !ok {
				continue
			}
			ro, known := s.role(r.Name)
			if !known {
				continue
			}
			s.args = s.args[:0]
			for _, x := range a.Args().Args().All() {
				if !x.Name().IsNil() {
					s.args = append(s.args, arg{key: x.Name().Span().Text(s.src), v: s.value(x.Value())})
				}
			}
			visit(ro, s.args)
		}
	}
	if doc.End > doc.Start {
		s.annotations(doc, visit)
	}
}

func (s *source) role(class string) (role, bool) {
	s.lower = token.AppendLowerASCII(s.lower[:0], strings.TrimPrefix(class, namespaceSeparator))
	ro, ok := roles[string(s.lower)]
	return ro, ok
}

func (s *source) value(x ast.Expr) value {
	if fetch, ok := ast.As[ast.ClassConstFetch](x); ok {
		name, named := ast.As[ast.IdentifierExpr](fetch.Name())
		class, isClass := ast.As[ast.ConstFetch](fetch.Class())
		if !named || !isClass {
			return value{}
		}
		r, ok := s.names.Lookup(class.Name().ID())
		if !ok {
			return value{}
		}
		return classMember(strings.Clone(r.Name), name.Span().Text(s.src))
	}
	v, ok := s.eval.Eval(x)
	if !ok {
		return value{}
	}
	if text, ok := v.Text(); ok {
		return value{kind: textValue, text: text}
	}
	if truth, ok := v.Bool(); ok {
		return value{kind: boolValue, truth: truth}
	}
	return value{}
}

func classMember(class, member string) value {
	if strings.EqualFold(member, token.TextClass) {
		return value{kind: classValue, class: class}
	}
	return value{kind: constValue, class: class, text: member}
}
