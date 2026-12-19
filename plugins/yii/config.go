package yii

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	classKey       = "class"
	legacyClassKey = "__class"
	mergeMethod    = "merge"
	referenceTo    = "to"
	instanceOf     = "of"
	classNameCall  = "className"
	classSeparator = string(rune(token.CharBackslash))
	arrayMerge     = "array_merge"
	arrayReplace   = "array_replace"
	arrayMergeRec  = "array_merge_recursive"
	arrayReplRec   = "array_replace_recursive"
)

var mergeFunctions = map[string]bool{
	arrayMerge: true, arrayReplace: true, arrayMergeRec: true, arrayReplRec: true,
}

var referenceMethods = map[string]string{classReference: referenceTo, classInstance: instanceOf}

type source struct {
	f    *discovery.File
	vars map[string][]ast.Expr
	dims map[string][]dim
}

type dim struct {
	path  []string
	value ast.Expr
}

type value struct {
	src  *source
	x    ast.Expr
	path []string
}

type entry struct {
	key   string
	keyed bool
	value value
}

type reader struct {
	fsys  fs.FS
	files map[string]*source
	err   error
}

func newReader(fsys fs.FS) *reader { return &reader{fsys: fsys, files: map[string]*source{}} }

func (r *reader) open(path string) *source {
	key := hostfs.Key(path)
	if src, seen := r.files[key]; seen {
		return src
	}
	f, err := discovery.Open(r.fsys, path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			r.fail(err)
		}
		r.files[key] = nil
		return nil
	}
	src := assignments(f)
	r.files[key] = src
	return src
}

func (r *reader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *reader) close() error {
	errs := []error{r.err}
	for _, src := range r.files {
		if src != nil {
			errs = append(errs, src.f.Close())
		}
	}
	return errors.Join(errs...)
}

func (r *reader) glob(pattern string) []string {
	names, err := fs.Glob(r.fsys, hostfs.Name(pattern))
	if err != nil {
		r.fail(fmt.Errorf(errGlob, pattern, err))
		return nil
	}
	for i, name := range names {
		names[i] = hostfs.Abs(name)
	}
	return names
}

func assignments(f *discovery.File) *source {
	src := &source{f: f, vars: map[string][]ast.Expr{}, dims: map[string][]dim{}}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindFunctionDecl, ast.KindClosure, ast.KindArrowFunction:
			return false
		case ast.KindAssign:
			src.assign(ast.Narrow[ast.Assign](n))
		}
		if _, ok := ast.As[ast.ClassDecl](n); ok {
			return false
		}
		return true
	})
	return src
}

func (src *source) assign(a ast.Assign) {
	if a.Op() != token.Equals || a.ByRef() {
		return
	}
	var path []string
	for target := a.Target(); ; {
		switch target.Kind() {
		case ast.KindVariable:
			name := variable(ast.Narrow[ast.Variable](target), src.f.Src)
			if path == nil {
				src.vars[name] = append(src.vars[name], a.Value())
				return
			}
			src.dims[name] = append(src.dims[name], dim{path: path, value: a.Value()})
			return
		case ast.KindArrayDimFetch:
			fetch := ast.Narrow[ast.ArrayDimFetch](target)
			key, ok := src.f.Text(fetch.Dim())
			if !ok {
				return
			}
			path = append([]string{key}, path...)
			target = fetch.Array()
		default:
			return
		}
	}
}

func variable(v ast.Variable, src string) string {
	return strings.TrimPrefix(v.Span().Text(src), string(rune(token.CharDollar)))
}

func returned(src *source) value {
	if src == nil {
		return value{}
	}
	for s := range src.f.Tree.Program().TopLevel() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return value{src: src, x: ret.Value()}
		}
	}
	return value{}
}

func (r *reader) entries(v value, yield func(entry)) {
	if v.src == nil {
		return
	}
	if len(v.path) > 0 {
		yield(entry{key: v.path[0], keyed: true, value: value{src: v.src, x: v.x, path: v.path[1:]}})
		return
	}
	f := v.src.f
	switch v.x.Kind() {
	case ast.KindArray:
		for _, item := range ast.Narrow[ast.Array](v.x).Items().All() {
			if item.IsNil() {
				continue
			}
			val := value{src: v.src, x: item.Value()}
			if item.Unpack() {
				r.entries(val, yield)
				continue
			}
			e := entry{value: val}
			if !item.Key().IsNil() {
				e.key, e.keyed = f.Text(item.Key())
			}
			yield(e)
		}
	case ast.KindVariable:
		name := variable(ast.Narrow[ast.Variable](v.x), f.Src)
		for _, x := range v.src.vars[name] {
			r.entries(value{src: v.src, x: x}, yield)
		}
		for _, d := range v.src.dims[name] {
			yield(entry{key: d.path[0], keyed: true, value: value{src: v.src, x: d.value, path: d.path[1:]}})
		}
	case ast.KindInclude:
		r.entries(returned(r.included(v.src, ast.Narrow[ast.Include](v.x))), yield)
	case ast.KindCall:
		call := ast.Narrow[ast.Call](v.x)
		if fetch, ok := ast.As[ast.ConstFetch](call.Callee()); ok && mergeFunctions[function(f, fetch)] {
			r.arguments(v.src, call.Args(), yield)
		}
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](v.x)
		if is(f, call.Name(), mergeMethod) {
			r.arguments(v.src, call.Args(), yield)
		}
	}
}

func (r *reader) arguments(src *source, args ast.ArgList, yield func(entry)) {
	for _, arg := range args.Args().All() {
		r.entries(value{src: src, x: arg.Value()}, yield)
	}
}

func (r *reader) included(src *source, inc ast.Include) *source {
	v, ok := src.f.Eval(inc.Operand())
	if !ok {
		return nil
	}
	p, ok := v.Path()
	if !ok {
		return nil
	}
	return r.open(filepath.Join(filepath.Dir(src.f.Name), filepath.FromSlash(p)))
}

func function(f *discovery.File, fetch ast.ConstFetch) string {
	ref, ok := f.Names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return strings.ToLower(ref.Effective())
}

func is(f *discovery.File, name ast.Expr, method string) bool {
	id, ok := ast.As[ast.IdentifierExpr](name)
	return ok && strings.EqualFold(id.Span().Text(f.Src), method)
}

func (r *reader) lookup(v value, key string, yield func(value)) {
	r.entries(v, func(e entry) {
		if e.keyed && e.key == key {
			yield(e.value)
		}
	})
}

func (r *reader) text(v value) (string, bool) {
	if v.src == nil || len(v.path) > 0 {
		return token.TextNone, false
	}
	f := v.src.f
	if s, ok := f.Text(v.x); ok {
		return strings.TrimPrefix(s, classSeparator), true
	}
	call, ok := ast.As[ast.StaticCall](v.x)
	if !ok || !is(f, call.Name(), classNameCall) {
		return token.TextNone, false
	}
	class := f.ClassName(call.Class())
	return class, class != token.TextNone
}

func (r *reader) classOf(v value) (string, bool) {
	if class, ok := r.text(v); ok {
		return class, true
	}
	if v.src != nil && len(v.path) == 0 {
		if class, ok := r.built(v); ok {
			return class, true
		}
	}
	class, found := token.TextNone, false
	for _, key := range [...]string{classKey, legacyClassKey} {
		r.lookup(v, key, func(c value) {
			if text, ok := r.text(c); ok {
				class, found = text, true
			}
		})
	}
	return class, found
}

func (r *reader) built(v value) (string, bool) {
	f := v.src.f
	switch v.x.Kind() {
	case ast.KindNew:
		class := f.ClassName(ast.Narrow[ast.New](v.x).Class())
		return class, class != token.TextNone
	case ast.KindArrowFunction:
		fn := ast.Narrow[ast.ArrowFunction](v.x)
		if class, ok := named(f, fn.ReturnType()); ok {
			return class, true
		}
		return r.classOf(value{src: v.src, x: fn.Body()})
	case ast.KindClosure:
		fn := ast.Narrow[ast.Closure](v.x)
		if class, ok := named(f, fn.ReturnType()); ok {
			return class, true
		}
		return r.returnedNew(v.src, fn.Body().Node())
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](v.x)
		args := call.Args().Args()
		method, ok := referenceMethods[f.ClassName(call.Class())]
		if ok && is(f, call.Name(), method) && args.Len() == 1 {
			return r.text(value{src: v.src, x: args.At(0).Value()})
		}
	}
	return token.TextNone, false
}

func (r *reader) returnedNew(src *source, body ast.Node) (string, bool) {
	class := token.TextNone
	ast.Walk(body, func(n ast.Node) bool {
		switch n.Kind() {
		case ast.KindClosure, ast.KindArrowFunction, ast.KindFunctionDecl:
			return n.ID() == body.ID()
		case ast.KindReturn:
			if c, ok := r.built(value{src: src, x: ast.Narrow[ast.Return](n).Value()}); ok && class == token.TextNone {
				class = c
			}
		}
		return class == token.TextNone
	})
	return class, class != token.TextNone
}

func named(f *discovery.File, t ast.Type) (string, bool) {
	n, ok := ast.As[ast.NamedType](t)
	if !ok {
		return token.TextNone, false
	}
	ref, ok := f.Names.Lookup(n.Name().ID())
	return ref.Name, ok
}
