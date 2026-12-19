package laravel

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/composer"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/hostfs"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	envFunction  = "env"
	envDefaultAt = 1
)

type File struct {
	Name  string
	Src   string
	Tree  *ast.File
	Names *names.Table
	eval  consteval.Evaluator
}

func Open(fsys fs.FS, name string) (*File, error) {
	src, err := hostfs.ReadString(fsys, name)
	if err != nil {
		return nil, fmt.Errorf(errReading, name, err)
	}
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		return nil, fmt.Errorf(errParsing, name, err)
	}
	return newFile(name, src, tree), nil
}

func Inspect(name, src string, use func(*File)) error {
	if err := parser.Inspect(src, token.Latest, func(tree *ast.File) { use(newFile(name, src, tree)) }); err != nil {
		return fmt.Errorf(errParsing, name, err)
	}
	return nil
}

func newFile(name, src string, tree *ast.File) *File {
	table := names.Resolve(tree, src)
	return &File{Name: name, Src: src, Tree: tree, Names: table, eval: consteval.New(src, table)}
}

func ConfigPaths(autoload *composer.Autoload, frameworkDir, name string) [2]string {
	return [...]string{filepath.Join(autoload.Dir(), configDir, name), filepath.Join(frameworkDir, configDir, name)}
}

func (f *File) Close() error { return f.Tree.Close() }

func (f *File) Eval(x ast.Expr) (consteval.Value, bool) { return f.eval.Eval(x) }

func (f *File) Returned() (ast.Array, error) {
	for _, s := range f.Tree.Program().Stmts().All() {
		ret, ok := ast.As[ast.Return](s)
		if !ok {
			f.eval.Exec(s)
			continue
		}
		if array, ok := ast.As[ast.Array](ret.Value()); ok {
			return array, nil
		}
		return ast.Array{}, f.notStatic(ret.Value().Node())
	}
	return ast.Array{}, f.notStatic(f.Tree.Program().Node())
}

func (f *File) Item(a ast.Array, key string) (ast.Expr, bool) {
	for _, item := range a.Items().All() {
		if text, ok := f.Text(item.Key()); ok && text == key {
			return item.Value(), true
		}
	}
	return ast.Expr{}, false
}

func (f *File) Text(x ast.Expr) (string, bool) {
	if v, ok := f.eval.Eval(x); ok {
		return v.Text()
	}
	call, ok := ast.As[ast.Call](x)
	if !ok {
		return token.TextNone, false
	}
	fetch, ok := ast.As[ast.ConstFetch](call.Callee())
	args := call.Args().Args()
	if !ok || f.function(fetch) != envFunction || args.Len() <= envDefaultAt {
		return token.TextNone, false
	}
	return f.Text(args.At(envDefaultAt).Value())
}

func (f *File) Method(name string) (ast.Method, bool) {
	var found ast.Method
	ast.Walk(f.Tree.Program().Node(), func(n ast.Node) bool {
		m, ok := ast.As[ast.Method](n)
		if ok && strings.EqualFold(m.Name().Span().Text(f.Src), name) {
			found = m
		}
		return found.IsNil()
	})
	return found, !found.IsNil()
}

func (f *File) ClassName(x ast.Expr) string {
	fetch, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone
	}
	r, ok := f.Names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return r.Name
}

func (f *File) notStatic(n ast.Node) error {
	return fmt.Errorf(errAt, f.Name, n.Span().Text(f.Src), ErrNotStatic)
}

func (f *File) function(fetch ast.ConstFetch) string {
	r, ok := f.Names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return strings.ToLower(r.Effective())
}

func (f *File) is(name ast.Expr, method string) bool {
	id, ok := ast.As[ast.IdentifierExpr](name)
	return ok && strings.EqualFold(id.Span().Text(f.Src), method)
}
