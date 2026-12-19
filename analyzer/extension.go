package analyzer

import (
	"fmt"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type CallKind uint8

const (
	FunctionCall CallKind = iota
	MethodCall
	StaticCall
)

type Callee struct {
	Class string
	Name  string
}

type Call struct {
	Kind     CallKind
	Callee   Callee
	Receiver types.Type
	Args     []types.Type
	Names    []string
	Returns  types.Type
	Arena    *types.Arena
	Caller   Callee
	from     *Analyzer
	at       ast.Span
	args     []argument
}

const (
	Receiver  = -1
	WholeCall = -2
)

const errUnformatted = "analyzer: %s is not a registered code and cannot be reported by an extension"

func (c Call) Report(code Code, arg int, values ...any) {
	if codeTable[code].shape != shapeFormatted {
		panic(fmt.Sprintf(errUnformatted, code))
	}
	a := c.from
	if a.quiet > 0 || !a.enabled.has(code) {
		return
	}
	at := c.at
	if arg != WholeCall {
		at = c.args[arg].span
	}
	a.report(Issue{Code: code, Span: at, name: fmt.Sprintf(codeTable[code].format, values...)})
}

type Narrowing struct {
	Arg     int
	Type    types.Type
	Negated bool
}

type Targeted interface {
	Callees() []Callee
}

type ReturnTypeExtension interface {
	Targeted
	ReturnType(c Call) (types.Type, bool)
}

type TypeSpecifyingExtension interface {
	Targeted
	Specify(c Call, when codex.AssertKind) []Narrowing
}

type ClosureThisExtension interface {
	Targeted
	ClosureThis(c Call, arg int) (types.Type, bool)
}

type MemberAccess struct {
	Class    codex.Class
	Receiver types.Type
	Name     string
}

type MethodsExtension interface {
	Method(dst *types.Arena, x MemberAccess) (types.Type, bool)
}

type PropertiesExtension interface {
	Property(dst *types.Arena, x MemberAccess) (types.Type, bool)
}

type PropertyTypeExtension interface {
	PropertyType(dst *types.Arena, x MemberAccess, declared types.Type) (types.Type, bool)
}

type GlobalsExtension interface {
	Global(dst *types.Arena, name string) (types.Type, bool)
}

type ContractExtension interface {
	Contracted(fn Callee) bool
}

type SelfOutExtension interface {
	Targeted
	SelfOut(c Call) (types.Type, bool)
}

type Extensions struct {
	ReturnTypes   []ReturnTypeExtension
	Specifiers    []TypeSpecifyingExtension
	ClosureThis   []ClosureThisExtension
	SelfOuts      []SelfOutExtension
	Methods       []MethodsExtension
	Properties    []PropertiesExtension
	PropertyTypes []PropertyTypeExtension
	Globals       []GlobalsExtension
	Contracts     []ContractExtension
}

type hooked[E any] struct {
	class string
	ext   E
}

type targets[E any] struct {
	functions map[string][]E
	methods   map[string][]hooked[E]
}

func prepare[E Targeted](exts []E) targets[E] {
	var t targets[E]
	for _, e := range exts {
		for _, c := range e.Callees() {
			key := string(token.AppendLowerASCII(nil, c.Name))
			if c.Class == token.TextNone {
				if t.functions == nil {
					t.functions = map[string][]E{}
				}
				t.functions[key] = append(t.functions[key], e)
				continue
			}
			if t.methods == nil {
				t.methods = map[string][]hooked[E]{}
			}
			t.methods[key] = append(t.methods[key], hooked[E]{c.Class, e})
		}
	}
	return t
}

func (t *targets[E]) appendMatching(out []E, k codex.Class, lower []byte) []E {
	if t.methods == nil {
		return out
	}
	return appendExtending(appendExtending(out, t.methods[string(lower)], k), t.methods[token.TextNone], k)
}

func appendExtending[E any](out []E, hooked []hooked[E], k codex.Class) []E {
	for _, h := range hooked {
		if k.Extends(h.class) {
			out = append(out, h.ext)
		}
	}
	return out
}

func (t *targets[E]) hooked(kind CallKind) bool {
	if kind == FunctionCall {
		return t.functions != nil
	}
	return t.methods != nil
}

func (t *targets[E]) appendCalled(out []E, kind CallKind, k codex.Class, lower []byte) []E {
	if kind == FunctionCall {
		return append(out, t.functions[string(lower)]...)
	}
	return t.appendMatching(out, k, lower)
}

type hooks struct {
	returns       targets[ReturnTypeExtension]
	specifiers    targets[TypeSpecifyingExtension]
	closures      targets[ClosureThisExtension]
	selfOuts      targets[SelfOutExtension]
	methods       []MethodsExtension
	properties    []PropertiesExtension
	propertyTypes []PropertyTypeExtension
	globals       []GlobalsExtension
	contracts     []ContractExtension
	lower         []byte
	matched       []ReturnTypeExtension
	noted         []TypeSpecifyingExtension
	bound         []ClosureThisExtension
	outs          []SelfOutExtension
	names         []string
}

func newHooks(e Extensions) hooks {
	return hooks{
		returns: prepare(e.ReturnTypes), specifiers: prepare(e.Specifiers), closures: prepare(e.ClosureThis), selfOuts: prepare(e.SelfOuts),
		methods: e.Methods, properties: e.Properties, propertyTypes: e.PropertyTypes, globals: e.Globals, contracts: e.Contracts,
	}
}

func (h *hooks) lowered(name string) []byte {
	h.lower = token.AppendLowerASCII(h.lower[:0], name)
	return h.lower
}

func (a *Analyzer) hookCall(c Call, args []argument, at ast.Span) Call {
	h := &a.hooks
	typed, named := len(a.typeBuf), len(h.names)
	for _, arg := range args {
		a.typeBuf = append(a.typeBuf, arg.typ)
		h.names = append(h.names, arg.name)
	}
	c.Args, c.Names = a.typeBuf[typed:len(a.typeBuf):len(a.typeBuf)], h.names[named:len(h.names):len(h.names)]
	c.Arena, c.Caller, c.from, c.at, c.args = a.arena, a.caller(), a, at, args
	return c
}

func (a *Analyzer) dropCall(c Call) {
	a.typeBuf = a.typeBuf[:len(a.typeBuf)-len(c.Args)]
	a.hooks.names = a.hooks.names[:len(a.hooks.names)-len(c.Names)]
}

func (a *Analyzer) caller() Callee {
	var c Callee
	if a.fn.inClass {
		c.Class = a.fn.class.Name()
	}
	if a.fn.member != (codex.Member{}) {
		c.Name = a.fn.member.Name()
	}
	return c
}
