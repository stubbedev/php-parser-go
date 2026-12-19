package analyzer

import (
	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/types"
)

func lastArm(m ast.Match) ast.NodeID {
	n := m.Arms().Len()
	if n == 0 {
		return 0
	}
	conds := m.Arms().At(n - 1).Conds()
	if conds.Len() == 0 {
		return 0
	}
	return conds.At(conds.Len() - 1).ID()
}

func (a *Analyzer) exhaustive(m ast.Match, mark int) {
	if !a.reports(codes(MatchNotExhaustive)) {
		return
	}
	remaining, ok := a.evaluatedType(m.Subject(), mark)
	if !ok || !settled(remaining) {
		return
	}
	for _, arm := range m.Arms().All() {
		if arm.Conds().Len() == 0 {
			return
		}
		for _, cond := range arm.Conds().All() {
			t, ok := a.evaluatedType(cond, mark)
			if !ok || !settled(t) {
				return
			}
			if literal(t) {
				remaining = a.check.Subtract(a.arena, remaining, t, &a.cases)
			}
		}
	}
	if remaining.Kind() == types.KindNever {
		return
	}
	a.report(typed(MatchNotExhaustive, m.Subject().Span(), m.Subject().Span().Text(a.src.Text), remaining))
}
