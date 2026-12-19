package main

import (
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	attributeNamespace = `JetBrains\PhpStorm`
	attributeTypeAware = attributeNamespace + `\Internal\LanguageLevelTypeAware`
	attributeAvailable = attributeNamespace + `\Internal\PhpStormStubsElementAvailable`
	argFrom            = "from"
	argTo              = "to"
	argDefault         = "default"
	argTypeMap         = "languageLevelTypeMap"
	extendsClause      = space + token.TextExtends + space
	implementsClause   = space + token.TextImplements + space
	errSyntax          = "%s:%d: %s"
	errParseStub       = "parsing %s: %w"
)

var tagRoles = [...]role{
	phpdoc.TagParam: roleParam, phpdoc.TagParamOut: roleOut, phpdoc.TagReturn: roleReturn,
	phpdoc.TagThrows: roleTail, phpdoc.TagAssert: roleTail, phpdoc.TagAssertIfTrue: roleTail, phpdoc.TagAssertIfFalse: roleTail,
	phpdoc.TagSelfOut: roleTail, phpdoc.TagDeprecated: roleTail, phpdoc.TagInternal: roleTail, phpdoc.TagFinal: roleTail,
	phpdoc.TagImmutable: roleTail, phpdoc.TagReadonly: roleTail, phpdoc.TagPure: roleTail,
}

var (
	availableParams = [...]string{argFrom, argTo}
	typeAwareParams = [...]string{argTypeMap, argDefault}
)

type reader struct {
	src       string
	names     *names.Table
	eval      consteval.Evaluator
	doc       phpdoc.Doc
	namespace string
	uses      []string
	templates []string
	out       []*decl
}

func readStubs(path, src string) ([]*decl, error) {
	r := &reader{src: src}
	var syntax error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		if len(tree.Errors) > 0 {
			e := tree.Errors[0]
			syntax = fmt.Errorf(errSyntax, path, e.Start, e.Message)
			return
		}
		r.names = names.Resolve(tree, src)
		r.eval = consteval.New(src, r.names)
		for s := range tree.Program().TopLevel() {
			r.stmt(s)
		}
	})
	if err != nil {
		return nil, fmt.Errorf(errParseStub, path, err)
	}
	return r.out, syntax
}

func (r *reader) text(n interface{ Span() ast.Span }) string { return n.Span().Text(r.src) }

func (r *reader) stmt(s ast.Stmt) {
	if ns := r.names.Namespace(s.Span().Start); ns != r.namespace {
		r.namespace, r.uses = ns, nil
	}
	if decl, ok := symbols.ClassDeclOf(ast.Narrow[ast.Node](s)); ok {
		if !decl.Name.IsNil() {
			r.class(decl)
		}
		return
	}
	switch s.Kind() {
	case ast.KindUse:
		if text := r.text(s); !strings.Contains(text, attributeNamespace) {
			r.uses = append(r.uses, text)
		}
	case ast.KindFunctionDecl:
		f := ast.Narrow[ast.FunctionDecl](s)
		if !r.available(f.Attrs()) {
			return
		}
		r.templates = r.templates[:0]
		fn := r.callable(signature{name: f.Name(), doc: f.Doc(), attrs: f.Attrs(), byRef: f.ByRef(), params: f.Params(), returns: f.ReturnType(), body: f.Body()})
		r.add(r.declared(f.Name()), &decl{fn: &fn})
	case ast.KindConst:
		c := ast.Narrow[ast.Const](s)
		if !r.available(c.Attrs()) {
			return
		}
		for _, item := range c.Items().All() {
			text := token.TextConst + space + r.text(item) + statementEnd
			r.add(r.declared(item.Name()), &decl{other: &member{kind: symbols.Constant, text: text}})
		}
	case ast.KindExprStmt:
		r.define(ast.Narrow[ast.ExprStmt](s))
	}
}

func (r *reader) add(name string, d *decl) {
	d.namespace, d.uses, d.key = r.namespace, slices.Clone(r.uses), strings.ToLower(name)
	r.out = append(r.out, d)
}

func (r *reader) declared(id ast.Identifier) string {
	if res, ok := r.names.Lookup(id.ID()); ok {
		return res.Name
	}
	return r.text(id)
}

func (r *reader) define(s ast.ExprStmt) {
	call, ok := ast.As[ast.Call](s.Expr())
	if !ok || call.Args().Args().Len() < 2 {
		return
	}
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	if !ok || !strings.EqualFold(r.text(fetch.Name()), token.TextDefine) {
		return
	}
	name, ok := ast.StringValue(call.Args().Args().At(0).Value(), r.src)
	if !ok {
		return
	}
	r.add(strings.TrimPrefix(name, nsSep), &decl{other: &member{kind: symbols.Constant, text: r.text(s)}})
}

func (r *reader) class(d symbols.ClassDecl) {
	name := r.declared(d.Name)
	r.templates = r.templates[:0]
	c := &class{header: r.header(d)}
	c.tags = r.tags(d.Doc, nil)
	classTemplates := len(r.templates)
	seen := map[string]bool{}
	for _, m := range d.Members.All() {
		r.templates = r.templates[:classTemplates]
		r.classMember(c, m, seen)
	}
	r.add(name, &decl{class: c})
}

func (r *reader) header(d symbols.ClassDecl) string {
	var b strings.Builder
	for _, m := range d.Modifiers.All() {
		b.WriteString(r.text(m) + space)
	}
	b.WriteString(d.Kind.String() + space + r.text(d.Name))
	if !d.Backing.IsNil() {
		b.WriteString(typeSep + r.text(d.Backing))
	}
	if !d.Parent.IsNil() {
		b.WriteString(extendsClause + r.text(d.Parent))
	}
	r.nameList(&b, extendsClause, d.Extends)
	r.nameList(&b, implementsClause, d.Implements)
	return b.String()
}

func (r *reader) nameList(b *strings.Builder, clause string, ns ast.Nodes[ast.Name]) {
	for i, n := range ns.All() {
		if i == 0 {
			b.WriteString(clause)
		} else {
			b.WriteString(listSep)
		}
		b.WriteString(r.text(n))
	}
}

func (r *reader) classMember(c *class, m ast.Member, seen map[string]bool) {
	switch m.Kind() {
	case ast.KindMethod:
		method := ast.Narrow[ast.Method](m)
		key := strings.ToLower(r.text(method.Name()))
		if seen[key] || !r.available(method.Attrs()) {
			return
		}
		seen[key] = true
		c.methods = append(c.methods, r.callable(signature{
			name: method.Name(), doc: method.Doc(), attrs: method.Attrs(), mods: method.Modifiers(),
			byRef: method.ByRef(), params: method.Params(), returns: method.ReturnType(), body: method.Body(),
		}))
	case ast.KindProperty:
		p := ast.Narrow[ast.Property](m)
		if !r.available(p.Attrs()) {
			return
		}
		var b strings.Builder
		r.modifiers(&b, p.Modifiers())
		if typ := r.nativeType(p.Attrs(), p.Type()); typ != token.TextNone {
			b.WriteString(typ + space)
		}
		for i, item := range p.Items().All() {
			if i > 0 {
				b.WriteString(listSep)
			}
			b.WriteString(r.text(item))
		}
		b.WriteString(statementEnd)
		first := p.Items().At(0)
		c.members = append(c.members, member{kind: symbols.Property, name: strings.TrimPrefix(r.text(first.Var()), variable), text: b.String(), tags: r.tags(p.Doc(), nil)})
	case ast.KindClassConst:
		k := ast.Narrow[ast.ClassConst](m)
		if !r.available(k.Attrs()) {
			return
		}
		var b strings.Builder
		r.modifiers(&b, k.Modifiers())
		b.WriteString(token.TextConst + space)
		if typ := r.nativeType(k.Attrs(), k.Type()); typ != token.TextNone {
			b.WriteString(typ + space)
		}
		for i, item := range k.Items().All() {
			if i > 0 {
				b.WriteString(listSep)
			}
			b.WriteString(r.text(item))
		}
		b.WriteString(statementEnd)
		c.members = append(c.members, member{kind: symbols.Constant, name: r.text(k.Items().At(0).Name()), text: b.String(), tags: r.tags(k.Doc(), nil)})
	case ast.KindEnumCase:
		e := ast.Narrow[ast.EnumCase](m)
		text := token.TextCase + space + r.text(e.Name())
		if !e.Value().IsNil() {
			text += assign + r.text(e.Value())
		}
		c.members = append(c.members, member{kind: symbols.Case, name: r.text(e.Name()), text: text + statementEnd})
	case ast.KindTraitUse:
		c.members = append(c.members, member{text: r.text(m)})
	}
}

func (r *reader) modifiers(b *strings.Builder, ms ast.Nodes[ast.Modifier]) {
	for _, m := range ms.All() {
		b.WriteString(r.text(m) + space)
	}
}

type signature struct {
	name    ast.Identifier
	doc     ast.Span
	attrs   ast.Nodes[ast.AttributeGroup]
	mods    ast.Nodes[ast.Modifier]
	byRef   bool
	params  ast.Nodes[ast.Param]
	returns ast.Type
	body    ast.Block
}

func (r *reader) callable(sig signature) callable {
	var head strings.Builder
	r.modifiers(&head, sig.mods)
	head.WriteString(token.TextFunction + space)
	if sig.byRef {
		head.WriteString(ampersand)
	}
	head.WriteString(r.text(sig.name))
	c := callable{name: r.text(sig.name), head: head.String()}
	for _, p := range sig.params.All() {
		if r.available(p.Attrs()) {
			c.params = append(c.params, r.param(p))
		}
	}
	if typ := r.nativeType(sig.attrs, sig.returns); typ != token.TextNone {
		c.tail = typeSep + typ
	}
	if sig.body.IsNil() {
		c.tail += statementEnd
	} else {
		c.tail += emptyBody
	}
	c.tags = r.tags(sig.doc, c.params)
	return c
}

func (r *reader) param(p ast.Param) param {
	var b strings.Builder
	r.modifiers(&b, p.Modifiers())
	if typ := r.nativeType(p.Attrs(), p.Type()); typ != token.TextNone {
		b.WriteString(typ + space)
	}
	if p.ByRef() {
		b.WriteString(ampersand)
	}
	if p.Variadic() {
		b.WriteString(token.TextEllipsis)
	}
	b.WriteString(r.text(p.Var()))
	if !p.Default().IsNil() {
		b.WriteString(assign + r.text(p.Default()))
	}
	return param{name: strings.TrimPrefix(r.text(p.Var()), variable), text: b.String(), variadic: p.Variadic()}
}

func (r *reader) attributes(groups ast.Nodes[ast.AttributeGroup], name string) iter.Seq[ast.Attribute] {
	return func(yield func(ast.Attribute) bool) {
		for _, g := range groups.All() {
			for _, a := range g.Attrs().All() {
				if res, ok := r.names.Lookup(a.Name().ID()); ok && res.Name == name && !yield(a) {
					return
				}
			}
		}
	}
}

func (r *reader) args(a ast.Attribute, positional []string) map[string]consteval.Value {
	out := map[string]consteval.Value{}
	for i, arg := range a.Args().Args().All() {
		v, ok := r.eval.Eval(arg.Value())
		switch {
		case !ok:
		case !arg.Name().IsNil():
			out[r.text(arg.Name())] = v
		case i < len(positional):
			out[positional[i]] = v
		}
	}
	return out
}

func (r *reader) available(groups ast.Nodes[ast.AttributeGroup]) bool {
	for a := range r.attributes(groups, attributeAvailable) {
		args := r.args(a, availableParams[:])
		if from, ok := version(args[argFrom]); ok && from > target {
			return false
		}
		if to, ok := version(args[argTo]); ok && to < target {
			return false
		}
	}
	return true
}

func (r *reader) nativeType(groups ast.Nodes[ast.AttributeGroup], declared ast.Type) string {
	for a := range r.attributes(groups, attributeTypeAware) {
		args := r.args(a, typeAwareParams[:])
		best, found := token.TextNone, false
		var bestVersion token.Version
		for _, item := range args[argTypeMap].Items() {
			v, ok := version(item.Key)
			text, isText := item.Value.Text()
			if ok && isText && v <= target && (!found || v >= bestVersion) {
				best, bestVersion, found = text, v, true
			}
		}
		if found {
			return best
		}
		text, _ := args[argDefault].Text()
		return text
	}
	if declared.IsNil() {
		return token.TextNone
	}
	return r.text(declared)
}

func version(v consteval.Value) (token.Version, bool) {
	text, ok := v.Text()
	if !ok {
		return 0, false
	}
	parsed, err := token.ParseVersion(text)
	return parsed, err == nil
}
