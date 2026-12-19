package types_test

import (
	"strconv"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/casefile"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/types"
)

const benchLiterals = 48

func docTypes(tb testing.TB, name string, field int) []phpdoc.Type {
	tb.Helper()
	cases := casefile.Read(tb, name)
	out := make([]phpdoc.Type, 0, len(cases))
	for _, c := range cases {
		comment := returnStart + c[field] + returnEnd
		d := new(phpdoc.Doc)
		d.Parse(comment, ast.Span{End: uint32(len(comment))})
		if len(d.Errors) == 0 {
			out = append(out, d.Tags[0].Type)
		}
	}
	return out
}

func converted(tb testing.TB, a *types.Arena, name string, field int) []types.Type {
	tb.Helper()
	docs := docTypes(tb, name, field)
	out := make([]types.Type, len(docs))
	for i, d := range docs {
		t, err := a.FromDoc(d, scope{a})
		if err != nil {
			tb.Fatalf(errConvert, d, err)
		}
		out[i] = t
	}
	return out
}

func BenchmarkFromDoc(b *testing.B) {
	docs := docTypes(b, docCases, 0)
	a := types.NewArena()
	b.ReportAllocs()
	for b.Loop() {
		a.Reset()
		for _, d := range docs {
			_, _ = a.FromDoc(d, scope{a})
		}
	}
}

func BenchmarkUnionDoc(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, docCases, 0)
	b.ReportAllocs()
	for b.Loop() {
		a.Union(ts...)
	}
}

func BenchmarkUnionFold(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, docCases, 0)
	b.ReportAllocs()
	for b.Loop() {
		var acc types.Type
		for _, t := range ts {
			acc = a.Union(acc, t)
		}
	}
}

func BenchmarkUnionLiterals(b *testing.B) {
	a := types.NewArena()
	ts := make([]types.Type, 0, 2*benchLiterals)
	for i := range benchLiterals {
		ts = append(ts, a.IntLit(int64(i*2)), a.StringLit(strconv.Itoa(i)))
	}
	b.ReportAllocs()
	for b.Loop() {
		a.Union(ts...)
	}
}

func BenchmarkUnionNormalized(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, docCases, 1)
	u := a.Union(ts...)
	b.ReportAllocs()
	for b.Loop() {
		a.Union(u, u)
	}
}

func BenchmarkContains(b *testing.B) {
	h := loadHierarchy(b)
	a := types.NewArena()
	containers, inputs := converted(b, a, containsCases, 0), converted(b, a, containsCases, 1)
	checker := types.NewChecker(h)
	b.ReportAllocs()
	for b.Loop() {
		for i := range containers {
			checker.Contains(containers[i], inputs[i])
		}
	}
}

func BenchmarkContainsDoc(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, docCases, 1)
	checker := types.NewChecker(loadHierarchy(b))
	b.ReportAllocs()
	for b.Loop() {
		for _, x := range ts {
			for _, y := range ts {
				checker.Contains(x, y)
			}
		}
	}
}

func BenchmarkMap(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, substituteCases, 0)
	bounds := converted(b, a, substituteCases, 1)
	b.ReportAllocs()
	for b.Loop() {
		for i, t := range ts {
			bound := bounds[i]
			a.Map(t, func(atom types.Type) (types.Type, bool) {
				return bound, atom.Kind() == types.KindTemplate && atom.Name() == boundTemplate
			})
		}
	}
}

func BenchmarkHasTemplate(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, docCases, 1)
	b.ReportAllocs()
	for b.Loop() {
		for _, t := range ts {
			types.HasTemplate(t)
		}
	}
}

func BenchmarkIntersect(b *testing.B) {
	h := loadHierarchy(b)
	a, dst := types.NewArena(), types.NewArena()
	xs, ys := converted(b, a, intersectCases, 0), converted(b, a, intersectCases, 1)
	checker := types.NewChecker(h)
	b.ReportAllocs()
	for b.Loop() {
		for i := range xs {
			checker.Intersect(dst, xs[i], ys[i])
		}
	}
}

func BenchmarkSubtract(b *testing.B) {
	h := loadHierarchy(b)
	a, dst := types.NewArena(), types.NewArena()
	froms, removes := converted(b, a, subtractCases, 0), converted(b, a, subtractCases, 1)
	checker := types.NewChecker(h)
	b.ReportAllocs()
	for b.Loop() {
		for i := range froms {
			checker.Subtract(dst, froms[i], removes[i], h)
		}
	}
}

func BenchmarkEvaluate(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, evaluateCases, 0)
	b.ReportAllocs()
	for b.Loop() {
		for _, t := range ts {
			a.Evaluate(t)
		}
	}
}

func BenchmarkGeneralize(b *testing.B) {
	a := types.NewArena()
	ts := converted(b, a, generalizeCases, 0)
	b.ReportAllocs()
	for b.Loop() {
		for _, t := range ts {
			a.Generalize(t)
		}
	}
}
