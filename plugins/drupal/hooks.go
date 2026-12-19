package drupal

import (
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	hookDeclaration     = "function hook_"
	hookAttribute       = "Drupal\\Core\\Hook\\Attribute\\Hook"
	hookMethodArg       = "method"
	invokeMethod        = "__invoke"
	templateImplementer = "template"
	hookSeparator       = token.CharUnderscore
	wildcard            = token.TextNone
)

type hookSet struct {
	implementers map[string]bool
	exact        map[string]bool
	patterns     [][]string
}

func readHooks(files reader, apis []string, exts []Extension) (hookSet, error) {
	h := hookSet{implementers: make(map[string]bool, len(exts)+1), exact: map[string]bool{}}
	h.implementers[templateImplementer] = true
	for _, e := range exts {
		h.implementers[e.Name] = true
	}
	for _, path := range apis {
		src, err := files.read(path)
		if err != nil {
			return hookSet{}, err
		}
		for rest := src; ; {
			at := strings.Index(rest, hookDeclaration)
			if at < 0 {
				break
			}
			rest = rest[at+len(hookDeclaration):]
			end := 0
			for end < len(rest) && isIdentByte(rest[end]) {
				end++
			}
			h.add(rest[:end])
		}
	}
	return h, nil
}

func (h *hookSet) add(name string) {
	if name == token.TextNone {
		return
	}
	var pattern []string
	wild := false
	for seg := range strings.SplitSeq(name, string(rune(hookSeparator))) {
		if placeholder(seg) {
			if len(pattern) == 0 || pattern[len(pattern)-1] != wildcard {
				pattern = append(pattern, wildcard)
			}
			wild = true
			continue
		}
		pattern = append(pattern, strings.Clone(seg))
	}
	if !wild {
		h.exact[strings.Clone(name)] = true
		return
	}
	h.patterns = append(h.patterns, pattern)
}

func placeholder(seg string) bool {
	upper := false
	for i := range len(seg) {
		switch c := seg[i]; {
		case c >= token.CharLowerA && c <= token.CharLowerZ:
			return false
		case c >= token.CharUpperA && c <= token.CharUpperZ:
			upper = true
		}
	}
	return upper
}

func (h *hookSet) implements(function string) bool {
	for i := range len(function) {
		if function[i] != hookSeparator || !h.implementers[function[:i]] {
			continue
		}
		if h.isHook(function[i+1:]) {
			return true
		}
	}
	return false
}

func (h *hookSet) isHook(name string) bool {
	if h.exact[name] {
		return true
	}
	for _, p := range h.patterns {
		if matchHook(p, name) {
			return true
		}
	}
	return false
}

func matchHook(pattern []string, name string) bool {
	if len(pattern) == 0 {
		return name == token.TextNone
	}
	seg, rest := pattern[0], pattern[1:]
	if seg != wildcard {
		if len(rest) == 0 {
			return name == seg
		}
		return len(name) > len(seg) && strings.HasPrefix(name, seg) && name[len(seg)] == hookSeparator && matchHook(rest, name[len(seg)+1:])
	}
	if len(rest) == 0 {
		return name != token.TextNone
	}
	for i := 1; i < len(name); i++ {
		if name[i] == hookSeparator && matchHook(rest, name[i+1:]) {
			return true
		}
	}
	return false
}

func (s *Site) Filter(in analyzer.Input, issues []analyzer.Issue) []analyzer.Issue {
	var hooks []ast.Span
	scanned := false
	var kept []analyzer.Issue
	for i, issue := range issues {
		drop := false
		if issue.Code == analyzer.UnusedParameter {
			if !scanned {
				hooks, scanned = s.hookSpans(in), true
			}
			drop = within(hooks, issue.Span)
		}
		switch {
		case drop && kept == nil:
			kept = append(make([]analyzer.Issue, 0, len(issues)-1), issues[:i]...)
		case !drop && kept != nil:
			kept = append(kept, issue)
		}
	}
	if kept == nil {
		return issues
	}
	return kept
}

func within(spans []ast.Span, x ast.Span) bool {
	for _, s := range spans {
		if s.Start <= x.Start && x.End <= s.End {
			return true
		}
	}
	return false
}

func (s *Site) hookSpans(in analyzer.Input) []ast.Span {
	var spans []ast.Span
	ast.Walk(in.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFunctionDecl:
			fn := ast.Narrow[ast.FunctionDecl](n)
			if s.hooks.implements(fn.Name().Span().Text(in.Src)) {
				spans = append(spans, n.Span())
			}
			return false
		case ast.KindClassDecl:
			spans = appendHookMethods(spans, in, ast.Narrow[ast.ClassDecl](n))
			return false
		}
		return true
	})
	return spans
}

func appendHookMethods(spans []ast.Span, in analyzer.Input, class ast.ClassDecl) []ast.Span {
	var invoked []string
	for attr := range hookAttributes(in, class.Attrs()) {
		invoked = append(invoked, invokedMethod(in, attr))
	}
	for _, m := range class.Members().All() {
		method, ok := ast.As[ast.Method](m)
		if !ok {
			continue
		}
		name := method.Name().Span().Text(in.Src)
		hooked := slices.ContainsFunc(invoked, func(m string) bool { return strings.EqualFold(m, name) })
		for range hookAttributes(in, method.Attrs()) {
			hooked = true
		}
		if hooked {
			spans = append(spans, method.Span())
		}
	}
	return spans
}

func invokedMethod(in analyzer.Input, attr ast.Attribute) string {
	eval := consteval.New(in.Src, in.Names)
	for _, arg := range attr.Args().Args().All() {
		if arg.Name().IsNil() || arg.Name().Span().Text(in.Src) != hookMethodArg {
			continue
		}
		if v, ok := eval.Eval(arg.Value()); ok {
			if name, ok := v.Text(); ok {
				return name
			}
		}
	}
	return invokeMethod
}

func hookAttributes(in analyzer.Input, groups ast.Nodes[ast.AttributeGroup]) func(func(ast.Attribute) bool) {
	return func(yield func(ast.Attribute) bool) {
		for _, group := range groups.All() {
			for _, attr := range group.Attrs().All() {
				r, ok := in.Names.Lookup(attr.Name().ID())
				if ok && r.Name == hookAttribute && !yield(attr) {
					return
				}
			}
		}
	}
}
