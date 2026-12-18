package cursor

import (
	"github.com/stubbedev/php-parser-go/ast"
)

func MemberAccessAt(root ast.Node, off uint32) ast.Expr {
	var best ast.Expr
	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		span := n.Span()
		if off < span.Start || off > span.End {
			return
		}
		if recv, name, _ := ast.MemberAccess(n); !recv.IsNil() && recv.Span().End < off && (off <= name.Span().End || ast.IsMissing(name)) {
			if best.IsNil() || span.End-span.Start <= best.Span().End-best.Span().Start {
				best = ast.Narrow[ast.Expr](n)
			}
		}
		ast.Children(n, visit)
	}
	visit(root)
	return best
}
