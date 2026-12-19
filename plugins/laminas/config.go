package laminas

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/phpfile"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	maxDepth    = 16
	methodMerge = "merge"
)

type scope struct {
	f     *phpfile.File
	class string
	vars  map[string]ast.Expr
}

type visitor func(sc *scope, a ast.Array)

type reader struct {
	fsys     fs.FS
	autoload *composer.Autoload
	app      *App
	files    map[string]*phpfile.File
	depth    int
	err      error
}

func (r *reader) open(path string) (*phpfile.File, bool) {
	if f, ok := r.files[path]; ok {
		return f, f != nil
	}
	f, err := phpfile.Open(r.fsys, path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.err = errors.Join(r.err, err)
	}
	r.files[path] = f
	return f, f != nil
}

func (r *reader) close() error {
	err := r.err
	for _, f := range r.files {
		if f != nil {
			err = errors.Join(err, f.Close())
		}
	}
	return err
}

func (r *reader) classFile(class string) (*phpfile.File, bool) {
	for candidate := range r.autoload.Candidates(class) {
		if f, ok := r.open(candidate); ok {
			return f, true
		}
	}
	return nil, false
}

func (r *reader) returned(path string, visit visitor) {
	f, ok := r.open(path)
	if !ok {
		return
	}
	sc := &scope{f: f}
	for s := range f.Tree.Program().TopLevel() {
		if r.statement(sc, s, visit) {
			return
		}
	}
}

func (r *reader) method(class, name string, visit visitor) {
	f, ok := r.classFile(class)
	if !ok {
		return
	}
	m, ok := f.Method(name)
	if !ok || m.Body().IsNil() {
		return
	}
	sc := &scope{f: f, class: class}
	for _, s := range m.Body().Stmts().All() {
		if r.statement(sc, s, visit) {
			return
		}
	}
}

func (r *reader) statement(sc *scope, s ast.Stmt, visit visitor) bool {
	if ret, ok := ast.As[ast.Return](s); ok {
		r.arrays(sc, ret.Value(), visit)
		return true
	}
	stmt, ok := ast.As[ast.ExprStmt](s)
	if !ok {
		return false
	}
	assign, ok := ast.As[ast.Assign](stmt.Expr())
	if !ok || assign.Op() != token.Equals {
		return false
	}
	if v, ok := ast.As[ast.Variable](assign.Target()); ok {
		if sc.vars == nil {
			sc.vars = map[string]ast.Expr{}
		}
		sc.vars[sc.f.Variable(v)] = assign.Value()
	}
	return false
}

func (r *reader) arrays(sc *scope, x ast.Expr, visit visitor) {
	if x.IsNil() || r.depth >= maxDepth {
		return
	}
	r.depth++
	defer func() { r.depth-- }()
	switch x.Kind() {
	case ast.KindArray:
		visit(sc, ast.Narrow[ast.Array](x))
	case ast.KindVariable:
		if value, ok := sc.vars[sc.f.Variable(ast.Narrow[ast.Variable](x))]; ok {
			r.arrays(sc, value, visit)
		}
	case ast.KindInclude:
		r.include(sc, ast.Narrow[ast.Include](x), visit)
	case ast.KindMethodCall:
		call := ast.Narrow[ast.MethodCall](x)
		if class := r.classOf(sc, call.Object()); class != token.TextNone {
			r.method(class, sc.f.Identifier(call.Name()), visit)
		}
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		if sc.f.Merges(call) {
			r.each(sc, call.Args(), visit)
		}
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](x)
		if strings.EqualFold(sc.f.ClassName(call.Class()), classArrayUtils) && sc.f.Is(call.Name(), methodMerge) {
			r.each(sc, call.Args(), visit)
		}
	}
}

func (r *reader) each(sc *scope, args ast.ArgList, visit visitor) {
	for _, arg := range args.Args().All() {
		r.arrays(sc, arg.Value(), visit)
	}
}

func (r *reader) include(sc *scope, inc ast.Include, visit visitor) {
	v, ok := sc.f.Eval(inc.Operand())
	if !ok {
		return
	}
	path, ok := v.Path()
	if !ok {
		return
	}
	r.returned(filepath.Join(filepath.Dir(sc.f.Name), filepath.FromSlash(path)), visit)
}

func (r *reader) classOf(sc *scope, x ast.Expr) string {
	switch x.Kind() {
	case ast.KindVariable:
		name := sc.f.Variable(ast.Narrow[ast.Variable](x))
		if name == token.TextThis {
			return sc.class
		}
		if value, ok := sc.vars[name]; ok && r.depth < maxDepth {
			r.depth++
			defer func() { r.depth-- }()
			return r.classOf(sc, value)
		}
	case ast.KindNew:
		return sc.f.ClassName(ast.Narrow[ast.New](x).Class())
	}
	return token.TextNone
}

func (r *reader) properties(class string, s section, config string) {
	f, ok := r.classFile(class)
	if !ok {
		return
	}
	sc := &scope{f: f, class: class}
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		p, ok := ast.As[ast.Property](n)
		if !ok {
			return true
		}
		for _, item := range p.Items().All() {
			name := f.Variable(item.Var())
			if kind, ok := entryKeys[name]; ok {
				r.arrays(sc, item.Default(), func(sc *scope, a ast.Array) { r.entries(s, kind, sc, a) })
				continue
			}
			if name == config {
				r.arrays(sc, item.Default(), func(sc *scope, a ast.Array) { r.serviceConfig(s, sc, a) })
			}
		}
		return false
	})
}

func (r *reader) config(sc *scope, a ast.Array) {
	for _, item := range a.Items().All() {
		key, ok := sc.f.Text(item.Key())
		if !ok {
			continue
		}
		if s, ok := sectionKeys[key]; ok {
			r.arrays(sc, item.Value(), func(sc *scope, a ast.Array) { r.serviceConfig(s, sc, a) })
		}
	}
}

func (r *reader) serviceConfig(s section, sc *scope, a ast.Array) {
	for _, item := range a.Items().All() {
		key, ok := sc.f.Text(item.Key())
		if !ok {
			continue
		}
		if kind, ok := entryKeys[key]; ok {
			r.arrays(sc, item.Value(), func(sc *scope, a ast.Array) { r.entries(s, kind, sc, a) })
		}
	}
}

func (r *reader) entries(s section, kind entryKind, sc *scope, a ast.Array) {
	for _, item := range a.Items().All() {
		value, isText := sc.f.Text(item.Value())
		name, named := sc.f.Text(item.Key())
		if item.Key().IsNil() {
			name, named = value, isText
		}
		if !named {
			continue
		}
		if !isText {
			value = token.TextNone
		}
		r.app.registries[s].set(kind, strings.Clone(name), strings.Clone(value))
	}
}
