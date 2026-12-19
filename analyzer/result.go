package analyzer

import (
	"cmp"
	"slices"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/types"
)

type Result struct {
	issues     []Issue
	inspection *inspection
}

func (r Result) Issues() []Issue { return r.issues }

type Variable struct {
	Name     string
	Type     types.Type
	Possibly bool
}

type statementScope struct {
	stmt        ast.NodeID
	first, last uint32
}

type inspection struct {
	tree   *ast.File
	arena  *types.Arena
	types  []types.ID
	scopes []statementScope
	vars   []Variable
}

func (in *inspection) expr(e ast.Expr, t types.Type) {
	in.types[e.ID()] = in.arena.Import(t).ID()
}

func (in *inspection) stmt(st ast.Stmt, s *scope) {
	end := uint32(len(in.vars))
	first, shared := end, uint32(0)
	if n := len(in.scopes); n > 0 && in.scopes[n-1].last == end {
		first = in.scopes[n-1].first
	}
	for _, v := range s.vars {
		if v.path {
			continue
		}
		item := Variable{Name: v.name, Type: in.arena.Import(v.typ), Possibly: v.maybe}
		if first+shared < end {
			if in.vars[first+shared] == item {
				shared++
				continue
			}
			in.vars = append(in.vars, in.vars[first:first+shared]...)
			first, end = end, end+shared
		}
		in.vars = append(in.vars, item)
	}
	last := uint32(len(in.vars))
	if first+shared < end {
		last = first + shared
	}
	in.scopes = append(in.scopes, statementScope{stmt: st.ID(), first: first, last: last})
}

func (in *inspection) finish() {
	slices.SortStableFunc(in.scopes, func(x, y statementScope) int { return cmp.Compare(x.stmt, y.stmt) })
	kept := in.scopes[:0]
	for i, s := range in.scopes {
		if i+1 < len(in.scopes) && in.scopes[i+1].stmt == s.stmt {
			continue
		}
		kept = append(kept, s)
	}
	in.scopes = kept
}

func (r Result) TypeOf(n ast.NodeID) types.Type {
	if r.inspection == nil || int(n) >= len(r.inspection.types) || r.inspection.types[n] == 0 {
		return types.Type{}
	}
	return r.inspection.arena.Type(r.inspection.types[n])
}

func (r Result) TypeAt(offset uint32) (ast.Node, types.Type) {
	var found ast.Node
	var t types.Type
	r.innermost(offset, func(n ast.Node) {
		if typ := r.TypeOf(n.ID()); !typ.IsNil() {
			found, t = n, typ
		}
	})
	return found, t
}

func (r Result) Variables(stmt ast.NodeID) ([]Variable, bool) {
	if r.inspection == nil {
		return nil, false
	}
	scopes := r.inspection.scopes
	i, ok := slices.BinarySearchFunc(scopes, stmt, func(s statementScope, id ast.NodeID) int { return cmp.Compare(s.stmt, id) })
	if !ok {
		return nil, false
	}
	return r.inspection.vars[scopes[i].first:scopes[i].last:scopes[i].last], true
}

func (r Result) VariablesAt(offset uint32) []Variable {
	var vars []Variable
	r.innermost(offset, func(n ast.Node) {
		if v, ok := r.Variables(n.ID()); ok {
			vars = v
		}
	})
	return vars
}

func (r Result) innermost(offset uint32, visit func(ast.Node)) {
	if r.inspection == nil {
		return
	}
	ast.Walk(r.inspection.tree.Program(), func(n ast.Node) bool {
		span := n.Span()
		if offset < span.Start || offset >= span.End {
			return false
		}
		visit(n)
		return true
	})
}
