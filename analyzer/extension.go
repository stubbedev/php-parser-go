package analyzer

import (
	"iter"
	"strings"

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
	Returns  types.Type
	Arena    *types.Arena
}

const Receiver = -1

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

type Extensions struct {
	ReturnTypes []ReturnTypeExtension
	Specifiers  []TypeSpecifyingExtension
	Methods     []MethodsExtension
	Properties  []PropertiesExtension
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
			key := strings.ToLower(c.Name)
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

func (t *targets[E]) method(k codex.Class, lower []byte) iter.Seq[E] {
	return func(yield func(E) bool) {
		if t.methods == nil {
			return
		}
		for _, h := range t.methods[string(lower)] {
			if k.Extends(h.class) && !yield(h.ext) {
				return
			}
		}
		for _, h := range t.methods[token.TextNone] {
			if k.Extends(h.class) && !yield(h.ext) {
				return
			}
		}
	}
}

type hooks struct {
	returns    targets[ReturnTypeExtension]
	specifiers targets[TypeSpecifyingExtension]
	methods    []MethodsExtension
	properties []PropertiesExtension
	lower      []byte
	matched    []ReturnTypeExtension
}

func newHooks(e Extensions) hooks {
	return hooks{returns: prepare(e.ReturnTypes), specifiers: prepare(e.Specifiers), methods: e.Methods, properties: e.Properties}
}

func (h *hooks) lowered(name string) []byte {
	h.lower = append(h.lower[:0], name...)
	for i, c := range h.lower {
		h.lower[i] = token.LowerASCII(c)
	}
	return h.lower
}
