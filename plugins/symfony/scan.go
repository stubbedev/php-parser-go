package symfony

import (
	"bytes"
	"errors"
	"io/fs"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/phpfile"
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

func interesting(src []byte) bool {
	for _, needle := range needles {
		if bytes.Contains(src, []byte(needle)) {
			return true
		}
	}
	return false
}

func (app *App) readApplication(fsys fs.FS, autoload *composer.Autoload) error {
	f, err := phpfile.OpenClass(fsys, autoload, classApplication)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		m, ok := ast.As[ast.Method](n)
		if !ok {
			return true
		}
		if strings.EqualFold(m.Name().Span().Text(f.Src), defaultDefinition) {
			app.defaults = readInputs(f, app.arena, m.Body().Node(), app.defaults)
		}
		return false
	})
	return f.Close()
}

func (app *App) scan(f *phpfile.File) {
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok {
			return true
		}
		if class, ok := f.Declared(decl); ok {
			app.classDecl(f, strings.Clone(class), n, decl)
		}
		return true
	})
}

func (app *App) classDecl(f *phpfile.File, class string, n ast.Node, decl symbols.ClassDecl) {
	if c, ok := ast.As[ast.ClassDecl](n); ok {
		app.handlerAttrs(f, class, c.Attrs(), token.TextNone)
	}
	for _, member := range decl.Members.All() {
		m, ok := ast.As[ast.Method](member)
		if !ok {
			continue
		}
		name := m.Name().Span().Text(f.Src)
		app.handlerAttrs(f, class, m.Attrs(), name)
		if m.Body().IsNil() {
			continue
		}
		switch {
		case strings.EqualFold(name, configureMethod):
			if inputs := readInputs(f, app.arena, m.Body().Node(), nil); len(inputs) > 0 {
				app.commands = append(app.commands, command{class: class, inputs: inputs})
			}
		case strings.EqualFold(name, token.TextInvoke):
			if inputs := attributedInputs(f, app.arena, m.Params()); len(inputs) > 0 {
				app.commands = append(app.commands, command{class: class, inputs: inputs, attributed: true})
			}
		case strings.EqualFold(name, configureOptionsMethod):
			if data, ok := dataClass(f, m.Body().Node()); ok {
				app.forms[token.ToLowerASCII(class)] = strings.Clone(data)
			}
		}
	}
}

func readInputs(f *phpfile.File, dst *types.Arena, body ast.Node, out []input) []input {
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindMethodCall:
			call := ast.Narrow[ast.MethodCall](n)
			switch {
			case f.Is(call.Name(), addArgumentMethod):
				out = appendInput(f, dst, out, argumentInput, call.Args())
			case f.Is(call.Name(), addOptionMethod):
				out = appendInput(f, dst, out, optionInput, call.Args())
			}
		case ast.KindNew:
			created := ast.Narrow[ast.New](n)
			class := f.ClassName(created.Class())
			for kind, shape := range inputShapes {
				if strings.EqualFold(class, shape.class) {
					out = appendInput(f, dst, out, inputKind(kind), created.Args())
				}
			}
		}
		return true
	})
	return out
}

func appendInput(f *phpfile.File, dst *types.Arena, out []input, kind inputKind, list ast.ArgList) []input {
	shape := inputShapes[kind]
	nameArg, ok := argument(f, list, 0, paramName)
	if !ok {
		return out
	}
	name, ok := f.Literal(nameArg)
	if !ok {
		return out
	}
	in := input{kind: kind, name: strings.Clone(strings.TrimPrefix(name, optionPrefix))}
	if x, ok := argument(f, list, shape.modeAt, paramMode); ok {
		in.mode = parseMode(f, x, shape.class)
	}
	in.value = dst.Null()
	if x, ok := argument(f, list, shape.defaultAt, paramDefault); ok {
		v, known := f.Eval(x)
		if !known {
			in.value = types.Type{}
			return append(out, in)
		}
		in.value = constant(dst, v)
	}
	return append(out, in)
}

func argument(f *phpfile.File, list ast.ArgList, at int, name string) (ast.Expr, bool) {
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
		if a.Name().Span().Text(f.Src) == name {
			return a.Value(), true
		}
	}
	return ast.Expr{}, false
}

func parseMode(f *phpfile.File, x ast.Expr, class string) mode {
	m := mode{given: true}
	if v, ok := f.Eval(x); ok && v.Kind() == consteval.Null {
		return mode{}
	}
	if !collectMode(f, x, class, &m) {
		return mode{}
	}
	return m
}

func collectMode(f *phpfile.File, x ast.Expr, class string, m *mode) bool {
	switch x.Kind() {
	case ast.KindBinary:
		b := ast.Narrow[ast.Binary](x)
		return b.Op() == token.BitwiseOr && collectMode(f, b.Left(), class, m) && collectMode(f, b.Right(), class, m)
	case ast.KindClassConstFetch:
		fetch := ast.Narrow[ast.ClassConstFetch](x)
		id, ok := ast.As[ast.IdentifierExpr](fetch.Name())
		owner := f.ClassName(fetch.Class())
		if !ok || !strings.EqualFold(owner, class) && !strings.EqualFold(owner, token.TextSelf) && !strings.EqualFold(owner, token.TextStatic) {
			return false
		}
		m.flags = append(m.flags, strings.Clone(id.Span().Text(f.Src)))
		return true
	}
	v, ok := f.Eval(x)
	n, isInt := v.Int()
	if !ok || !isInt {
		return false
	}
	m.bits |= n
	return true
}

func dataClass(f *phpfile.File, body ast.Node) (string, bool) {
	found, ok := token.TextNone, false
	ast.Walk(body, func(n ast.Node) bool {
		item, isItem := ast.As[ast.ArrayItem](n)
		if !isItem || ok {
			return !ok
		}
		if key, keyed := f.Literal(item.Key()); keyed && key == dataClassKey {
			found, ok = f.Literal(item.Value())
		}
		return !ok
	})
	return found, ok
}

func (app *App) handlerAttrs(f *phpfile.File, class string, groups ast.Nodes[ast.AttributeGroup], method string) {
	for _, g := range groups.All() {
		for _, a := range g.Attrs().All() {
			r, ok := f.Names.Lookup(a.Name().ID())
			if !ok || !strings.EqualFold(r.Name, classAsMessageHandler) {
				continue
			}
			h := handler{class: class, method: strings.Clone(method)}
			if x, ok := argument(f, a.Args(), handlerHandlesAt, paramHandles); ok {
				handles, _ := f.Literal(x)
				h.message = strings.Clone(handles)
			}
			if x, ok := argument(f, a.Args(), handlerMethodAt, paramMethod); ok && method == token.TextNone {
				name, _ := f.Literal(x)
				h.method = strings.Clone(name)
			}
			app.handlers = append(app.handlers, h)
		}
	}
}

func attributedInputs(f *phpfile.File, dst *types.Arena, params ast.Nodes[ast.Param]) []input {
	var out []input
	for _, p := range params.All() {
		for _, g := range p.Attrs().All() {
			for _, a := range g.Attrs().All() {
				r, ok := f.Names.Lookup(a.Name().ID())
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
				out = append(out, attributedInput(f, dst, kind, p, a))
			}
		}
	}
	return out
}

func attributedInput(f *phpfile.File, dst *types.Arena, kind inputKind, p ast.Param, a ast.Attribute) input {
	in := input{kind: kind, mode: mode{given: true}, value: dst.Null()}
	if x, ok := argument(f, a.Args(), attributeNameAt, paramName); ok {
		name, _ := f.Literal(x)
		in.name = strings.Clone(name)
	}
	if in.name == token.TextNone {
		in.name = kebab(f.Variable(p.Var()))
	}
	if !p.Default().IsNil() {
		v, ok := f.Eval(p.Default())
		in.value = types.Type{}
		if ok {
			in.value = constant(dst, v)
		}
	}
	typeName, nullable := paramType(f, p.Type())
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

func paramType(f *phpfile.File, t ast.Type) (string, bool) {
	nullable := false
	if n, ok := ast.As[ast.NullableType](t); ok {
		t, nullable = n.Inner(), true
	}
	named, ok := ast.As[ast.NamedType](t)
	if !ok {
		return token.TextNone, nullable
	}
	return named.Name().Span().Text(f.Src), nullable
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
