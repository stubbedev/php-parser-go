package analyzer

import (
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

var usageCodes = codes(DeprecatedUsage, InternalUsage)

type usage struct {
	doc   codex.DocFlags
	owner string
	what  subject
}

func (a *Analyzer) used(u usage, at ast.Span) {
	if u.doc&(codex.Deprecated|codex.Internal) == 0 || !a.reports(usageCodes) {
		return
	}
	if u.doc&codex.Deprecated != 0 {
		a.report(named(DeprecatedUsage, at, u.what.String()))
	}
	if u.doc&codex.Internal != 0 && !strings.EqualFold(rootNamespace(u.owner), rootNamespace(a.scopeName())) {
		a.report(named(InternalUsage, at, u.what.String()))
	}
}

func (a *Analyzer) scopeName() string {
	if a.src.In.Self != token.TextNone {
		return a.src.In.Self
	}
	return a.fn.subject.name
}

func rootNamespace(name string) string {
	root, _, nested := strings.Cut(strings.TrimPrefix(name, namespaceSeparator), namespaceSeparator)
	if !nested {
		return token.TextNone
	}
	return root
}

func (a *Analyzer) memberUsed(k codex.Class, look codex.Lookup, at ast.Span) {
	a.used(usage{doc: look.Member().Doc(), owner: look.Declaring().Name(), what: subject{class: k.Name(), name: look.Name()}}, at)
}

func (a *Analyzer) impure(callee codex.Member, at ast.Span) {
	if !a.fn.pure || callee.Doc()&codex.Pure != 0 || !a.enabled.has(ImpureFunctionCall) {
		return
	}
	if returns := callee.Type(); returns.IsNil() || returns.Kind() != types.KindVoid {
		return
	}
	a.report(named(ImpureFunctionCall, at, a.fn.subject.String()))
}
