package symfony

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	configureMethod        = "configure"
	configureOptionsMethod = "configureOptions"
	defaultDefinition      = "getDefaultInputDefinition"
	addArgumentMethod      = "addArgument"
	addOptionMethod        = "addOption"
	dataClassKey           = "data_class"
	invokeMethod           = "__invoke"
	paramName              = "name"
	paramMode              = "mode"
	paramDefault           = "default"
	paramHandles           = "handles"
	paramMethod            = "method"
	optionPrefix           = "--"
	argumentModeAt         = 1
	argumentDefaultAt      = 3
	optionModeAt           = 2
	optionDefaultAt        = 4
	handlerHandlesAt       = 2
	handlerMethodAt        = 3
	attributeNameAt        = 1
	argumentWord           = "Argument"
	optionWord             = "Option"
	handlerWord            = "MessageHandler"
	wordSeparator          = '-'
	snakeSeparator         = '_'
)

var needles = [...]string{argumentWord, optionWord, dataClassKey, handlerWord}

type inputKind uint8

const (
	argumentInput inputKind = iota
	optionInput
)

type inputShape struct {
	class     string
	modeAt    int
	defaultAt int
}

var inputShapes = [...]inputShape{
	argumentInput: {classInputArgument, argumentModeAt, argumentDefaultAt},
	optionInput:   {classInputOption, optionModeAt, optionDefaultAt},
}

type input struct {
	kind  inputKind
	name  string
	mode  mode
	value types.Type
}

type mode struct {
	given bool
	bits  int64
	flags []string
}

type command struct {
	class      string
	inputs     []input
	attributed bool
}

type source struct {
	src   string
	names *names.Table
	eval  consteval.Evaluator
}

func inspect(path, src string, use func(*ast.File, source)) error {
	err := parser.Inspect(src, token.Latest, func(tree *ast.File) {
		table := names.Resolve(tree, src)
		use(tree, source{src: src, names: table, eval: consteval.New(src, table)})
	})
	if err != nil {
		return fmt.Errorf(errParsing, path, err)
	}
	return nil
}

func (app *App) scanSource(fsys fs.FS, path string) error {
	src, err := hostfs.ReadString(fsys, path)
	if err != nil {
		return fmt.Errorf(errReading, path, err)
	}
	if !interesting(src) {
		return nil
	}
	return inspect(path, src, app.scan)
}

func interesting(src string) bool {
	for _, needle := range needles {
		if strings.Contains(src, needle) {
			return true
		}
	}
	return false
}

func (app *App) readApplication(fsys fs.FS, autoload *composer.Autoload) error {
	for candidate := range autoload.Candidates(classApplication) {
		src, err := hostfs.ReadString(fsys, candidate)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf(errReading, candidate, err)
		}
		return inspect(candidate, src, func(tree *ast.File, s source) {
			ast.Walk(tree.Program().Node(), func(n ast.Node) bool {
				m, ok := ast.As[ast.Method](n)
				if !ok {
					return true
				}
				if s.is(m.Name().Span(), defaultDefinition) {
					app.defaults = s.inputs(app.arena, m.Body().Node(), app.defaults)
				}
				return false
			})
		})
	}
	return nil
}

func (app *App) scan(tree *ast.File, s source) {
	ast.Walk(tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok || decl.Name.IsNil() {
			return true
		}
		r, ok := s.names.Lookup(decl.Name.ID())
		if !ok {
			return true
		}
		app.classDecl(s, strings.Clone(r.Name), n, decl)
		return true
	})
}

func (app *App) classDecl(s source, class string, n ast.Node, decl symbols.ClassDecl) {
	if c, ok := ast.As[ast.ClassDecl](n); ok {
		app.handlerAttrs(s, class, c.Attrs(), token.TextNone)
	}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok {
			continue
		}
		name := m.Name().Span().Text(s.src)
		app.handlerAttrs(s, class, m.Attrs(), name)
		if m.Body().IsNil() {
			continue
		}
		switch {
		case strings.EqualFold(name, configureMethod):
			if inputs := s.inputs(app.arena, m.Body().Node(), nil); len(inputs) > 0 {
				app.commands = append(app.commands, command{class: class, inputs: inputs})
			}
		case strings.EqualFold(name, invokeMethod):
			if inputs := s.attributedInputs(app.arena, m.Params()); len(inputs) > 0 {
				app.commands = append(app.commands, command{class: class, inputs: inputs, attributed: true})
			}
		case strings.EqualFold(name, configureOptionsMethod):
			if data, ok := s.dataClass(m.Body().Node()); ok {
				app.forms[lowerKey(class)] = strings.Clone(data)
			}
		}
	}
}

func (s source) is(span ast.Span, name string) bool { return strings.EqualFold(span.Text(s.src), name) }

func (s source) className(x ast.Expr) string {
	fetch, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone
	}
	r, ok := s.names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return r.Name
}

func (s source) text(x ast.Expr) (string, bool) {
	v, ok := s.eval.Eval(x)
	if !ok {
		return token.TextNone, false
	}
	return v.Text()
}

func (s source) inputs(dst *types.Arena, body ast.Node, out []input) []input {
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			id, ok := ast.As[ast.IdentifierExpr](call.Name())
			if !ok {
				return true
			}
			switch {
			case s.is(id.Span(), addArgumentMethod):
				out = s.appendInput(dst, out, argumentInput, call.Args())
			case s.is(id.Span(), addOptionMethod):
				out = s.appendInput(dst, out, optionInput, call.Args())
			}
		case ast.KindNew:
			created := ast.Narrow[ast.New](n)
			class := s.className(created.Class())
			for kind, shape := range inputShapes {
				if strings.EqualFold(class, shape.class) {
					out = s.appendInput(dst, out, inputKind(kind), created.Args())
				}
			}
		}
		return true
	})
	return out
}

func (s source) appendInput(dst *types.Arena, out []input, kind inputKind, list ast.ArgList) []input {
	shape := inputShapes[kind]
	nameArg, ok := s.arg(list, 0, paramName)
	if !ok {
		return out
	}
	name, ok := s.text(nameArg)
	if !ok {
		return out
	}
	in := input{kind: kind, name: strings.Clone(strings.TrimPrefix(name, optionPrefix))}
	if x, ok := s.arg(list, shape.modeAt, paramMode); ok {
		in.mode = s.mode(x, shape.class)
	}
	in.value = dst.Null()
	if x, ok := s.arg(list, shape.defaultAt, paramDefault); ok {
		v, known := s.eval.Eval(x)
		if !known {
			in.value = types.Type{}
			return append(out, in)
		}
		in.value = constant(dst, v)
	}
	return append(out, in)
}

func (s source) arg(list ast.ArgList, at int, name string) (ast.Expr, bool) {
	args := list.Args()
	for i, a := range args.All() {
		if a.Unpack() {
			return ast.Expr{}, false
		}
		if a.Name().IsNil() {
			if i == at {
				return a.Value(), true
			}
			continue
		}
		if a.Name().Span().Text(s.src) == name {
			return a.Value(), true
		}
	}
	return ast.Expr{}, false
}

func (s source) mode(x ast.Expr, class string) mode {
	m := mode{given: true}
	if v, ok := s.eval.Eval(x); ok && v.Kind() == consteval.Null {
		return mode{}
	}
	if !s.collectMode(x, class, &m) {
		return mode{}
	}
	return m
}

func (s source) collectMode(x ast.Expr, class string, m *mode) bool {
	switch x.Kind() {
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](x)
		return b.Op() == token.BitwiseOr && s.collectMode(b.Left(), class, m) && s.collectMode(b.Right(), class, m)
	case ast.KindClassConstFetch:
		fetch := ast.Narrow[ast.ClassConstFetch](x)
		id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
		owner := s.className(fetch.Class())
		if !ok || !strings.EqualFold(owner, class) && !strings.EqualFold(owner, token.TextSelf) && !strings.EqualFold(owner, token.TextStatic) {
			return false
		}
		m.flags = append(m.flags, strings.Clone(id.Span().Text(s.src)))
		return true
	}
	v, ok := s.eval.Eval(x)
	n, isInt := v.Int()
	if !ok || !isInt {
		return false
	}
	m.bits |= n
	return true
}

func (s source) dataClass(body ast.Node) (string, bool) {
	found, ok := token.TextNone, false
	ast.Walk(body, func(n ast.Node) bool {
		item, isItem := ast.As[ast.ArrayItem](n)
		if !isItem || ok {
			return !ok
		}
		if key, keyed := s.text(item.Key()); keyed && key == dataClassKey {
			found, ok = s.text(item.Value())
		}
		return !ok
	})
	return found, ok
}

func (app *App) handlerAttrs(s source, class string, groups ast.Nodes[ast.AttributeGroup], method string) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			r, ok := s.names.Lookup(a.Name().ID())
			if !ok || !strings.EqualFold(r.Name, classAsMessageHandler) {
				continue
			}
			h := handler{class: class, method: strings.Clone(method)}
			if x, ok := s.arg(a.Args(), handlerHandlesAt, paramHandles); ok {
				handles, _ := s.text(x)
				h.message = strings.Clone(handles)
			}
			if x, ok := s.arg(a.Args(), handlerMethodAt, paramMethod); ok && method == token.TextNone {
				name, _ := s.text(x)
				h.method = strings.Clone(name)
			}
			app.handlers = append(app.handlers, h)
		}
	}
}

func (s source) attributedInputs(dst *types.Arena, params ast.Nodes[ast.Param]) []input {
	var out []input
	for _, p := range params.All() {
		for _, g := range p.Attrs().All() {
			for _, a := range g.Attrs().All() {
				r, ok := s.names.Lookup(a.Name().ID())
				if !ok {
					continue
				}
				var kind inputKind
				switch {
				case strings.EqualFold(r.Name, classArgument):
					kind = argumentInput
				case strings.EqualFold(r.Name, classOption):
					kind = optionInput
				default:
					continue
				}
				out = append(out, s.attributedInput(dst, kind, p, a))
			}
		}
	}
	return out
}

func (s source) attributedInput(dst *types.Arena, kind inputKind, p ast.Param, a ast.Attribute) input {
	in := input{kind: kind, mode: mode{given: true}, value: dst.Null()}
	if x, ok := s.arg(a.Args(), attributeNameAt, paramName); ok {
		name, _ := s.text(x)
		in.name = strings.Clone(name)
	}
	if in.name == token.TextNone {
		in.name = kebab(strings.TrimPrefix(p.Var().Span().Text(s.src), string(rune(token.CharDollar))))
	}
	if !p.Default().IsNil() {
		v, ok := s.eval.Eval(p.Default())
		in.value = types.Type{}
		if ok {
			in.value = constant(dst, v)
		}
	}
	typeName, nullable := s.paramType(p.Type())
	array := p.Variadic() || strings.EqualFold(typeName, token.TextArray)
	if kind == argumentInput {
		in.mode.flags = append(in.mode.flags, flagRequired)
		if !p.Default().IsNil() || nullable || p.Variadic() {
			in.mode.flags[0] = flagOptional
		}
		if array {
			in.mode.flags = append(in.mode.flags, flagIsArray)
		}
		return in
	}
	switch {
	case strings.EqualFold(typeName, token.TextBool):
		in.mode.flags = append(in.mode.flags, flagValueNone)
		if !in.value.IsNil() && in.value.Kind() != types.KindFalse {
			in.mode.flags = append(in.mode.flags, flagNegatable)
		}
	case array:
		in.mode.flags = append(in.mode.flags, flagValueRequired, flagValueIsArray)
	default:
		in.mode.flags = append(in.mode.flags, flagValueRequired)
	}
	return in
}

func (s source) paramType(t ast.Type) (string, bool) {
	nullable := false
	if n, ok := ast.As[ast.NullableType](t); ok {
		t, nullable = n.Inner(), true
	}
	named, ok := ast.As[ast.NamedType](t)
	if !ok {
		return token.TextNone, nullable
	}
	return named.Name().Span().Text(s.src), nullable
}

func kebab(name string) string {
	b := make([]byte, 0, len(name)+len(name)/2)
	for i := range len(name) {
		c := name[i]
		switch {
		case c == snakeSeparator:
			c = wordSeparator
		case upper(c):
			if i > 0 && (lower(name[i-1]) || upper(name[i-1]) && i+1 < len(name) && lower(name[i+1])) {
				b = append(b, wordSeparator)
			}
			c += token.CharLowerA - token.CharUpperA
		}
		b = append(b, c)
	}
	return string(b)
}

func upper(c byte) bool { return c >= token.CharUpperA && c <= token.CharUpperZ }

func lower(c byte) bool { return c >= token.CharLowerA && c <= token.CharLowerZ }
