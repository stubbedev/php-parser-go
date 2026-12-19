package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

const (
	functionAssert          = "assert"
	functionFunctionExists  = "function_exists"
	functionDefined         = "defined"
	functionClassExists     = "class_exists"
	functionInterfaceExists = "interface_exists"
	functionTraitExists     = "trait_exists"
	functionEnumExists      = "enum_exists"
	guardFunctionKey        = "\\function\\"
	guardConstantKey        = "\\constant\\"
	guardClassKey           = "\\class\\"
)

type guard uint8

const (
	noGuard guard = iota
	functionGuard
	constantGuard
	classGuard
)

var guardKeys = [...]string{functionGuard: guardFunctionKey, constantGuard: guardConstantKey, classGuard: guardClassKey}

var guards = map[string]guard{
	functionFunctionExists: functionGuard, functionDefined: constantGuard, functionClassExists: classGuard,
	functionInterfaceExists: classGuard, functionTraitExists: classGuard, functionEnumExists: classGuard,
}

const foldBuffer = 64

func appendGuardKey(dst []byte, g guard, name string) []byte {
	dst = append(dst, guardKeys[g]...)
	name = strings.TrimPrefix(name, namespaceSeparator)
	if g == constantGuard {
		return append(dst, name...)
	}
	return token.AppendLowerASCII(dst, name)
}

func guardKey(g guard, name string) string { return string(appendGuardKey(nil, g, name)) }

func guarded(s *scope, g guard, name string) bool {
	var buf [foldBuffer]byte
	return s.has(appendGuardKey(buf[:0], g, name))
}

func (a *Analyzer) calledFunction(e ast.Expr) (string, ast.ArgList, bool) {
	c, ok := ast.As[ast.Call](e)
	if !ok {
		return token.TextNone, ast.ArgList{}, false
	}
	fetch, ok := ast.As[ast.ConstFetch](c.Callee())
	if !ok {
		return token.TextNone, ast.ArgList{}, false
	}
	fn, _, found := a.function(fetch.Name())
	if !found {
		return token.TextNone, ast.ArgList{}, false
	}
	return fn.Name(), c.Args(), true
}

func (a *Analyzer) narrowGuard(e ast.Expr, s *scope) {
	name, args, ok := a.calledFunction(e)
	if !ok || args.Args().Len() == 0 {
		return
	}
	g := guards[name]
	if g == noGuard {
		return
	}
	arg := args.Args().At(0).Value()
	if c, ok := ast.As[ast.ClassConstFetch](arg); ok {
		if ref, ok := codex.ClassOf(c.Class(), a.src); ok && strings.EqualFold(c.Name().Span().Text(a.src.Text), token.TextClass) {
			s.narrowPath(guardKey(g, ref.Name), types.Type{})
			return
		}
	}
	a.quiet++
	t := a.expr(arg, s)
	a.quiet--
	switch t.Kind() {
	case types.KindStringLit:
		s.narrowPath(guardKey(g, t.Literal()), types.Type{})
	case types.KindClassStringLit:
		s.narrowPath(guardKey(g, t.Class()), types.Type{})
	}
}

func (a *Analyzer) silencedArguments(name string) codeSet {
	if guards[name] == classGuard {
		return classCodes
	}
	return codeSet{}
}
