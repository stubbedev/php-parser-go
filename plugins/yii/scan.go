package yii

import (
	"bytes"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/hostfs"
	discovery "github.com/stubbedev/php-parser-go/laravel"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	behaviorsMethod = "behaviors"
	findMethod      = "find"
	getterPrefix    = "get"
	hasOneMethod    = "hasOne"
	hasManyMethod   = "hasMany"
)

const (
	callOpen        = token.CharLeftParen
	functionKeyword = token.TextFunction + string(rune(token.CharSpace))
)

var scanWords = [...][]byte{
	[]byte(hasOneMethod), []byte(hasManyMethod), []byte(functionKeyword + behaviorsMethod), []byte(functionKeyword + findMethod),
}

func (app *App) scanSources(r *reader, paths []string) {
	hits := make([]string, len(paths))
	errs := make([]error, len(paths))
	var next atomic.Int64
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), len(paths)) {
		workers.Go(func() {
			files := hostfs.NewReader(r.fsys)
			for i := next.Add(1) - 1; i < int64(len(paths)); i = next.Add(1) - 1 {
				data, err := files.Read(paths[i])
				if err != nil {
					errs[i] = fmt.Errorf(errReading, paths[i], err)
					continue
				}
				if interesting(data) {
					hits[i] = string(data)
				}
			}
		})
	}
	workers.Wait()
	for i, src := range hits {
		if src == token.TextNone {
			continue
		}
		if err := discovery.Inspect(paths[i], src, func(f *discovery.File) { app.scan(r, &source{f: f}) }); err != nil {
			r.fail(err)
		}
	}
	if err := errors.Join(errs...); err != nil {
		r.fail(err)
	}
}

func interesting(src []byte) bool {
	for i := 0; ; i++ {
		at := bytes.IndexByte(src[i:], callOpen)
		if at < 0 {
			return false
		}
		i += at
		for _, word := range scanWords {
			if bytes.HasSuffix(src[:i], word) {
				return true
			}
		}
	}
}

func (app *App) scan(r *reader, src *source) {
	ast.Walk(src.f.Tree.Program().Node(), func(n ast.Node) bool {
		decl, ok := symbols.ClassDeclOf(n)
		if !ok || decl.Name.IsNil() {
			return true
		}
		if ref, ok := src.f.Names.Lookup(decl.Name.ID()); ok {
			app.classDecl(r, src, ref.Name, decl)
		}
		return true
	})
}

func (app *App) classDecl(r *reader, src *source, class string, decl symbols.ClassDecl) {
	for _, m := range decl.Members.All() {
		method, ok := ast.As[ast.Method](m)
		if !ok || method.Body().IsNil() {
			continue
		}
		name := method.Name().Span().Text(src.f.Src)
		for _, s := range method.Body().Stmts().All() {
			ret, ok := ast.As[ast.Return](s)
			if !ok {
				continue
			}
			returned := value{src: src, x: ret.Value()}
			switch {
			case strings.EqualFold(name, behaviorsMethod):
				r.entries(returned, func(e entry) {
					if behavior, ok := r.classOf(e.value); ok {
						app.behaviors[strings.Clone(class)] = appendNew(app.behaviors[class], behavior)
					}
				})
			case strings.EqualFold(name, findMethod):
				if query, ok := r.built(returned); ok {
					app.finders[strings.Clone(class)] = strings.Clone(query)
					app.queries[strings.Clone(query)] = strings.Clone(class)
				}
			case len(name) > len(getterPrefix) && strings.EqualFold(name[:len(getterPrefix)], getterPrefix):
				if rel, ok := r.relation(returned); ok {
					app.relations[member{strings.Clone(class), strings.ToLower(name)}] = rel
				}
			}
		}
	}
}

func (r *reader) relation(v value) (relation, bool) {
	f := v.src.f
	for x := v.x; ; {
		call, ok := ast.As[ast.MethodCall](x)
		if !ok {
			return relation{}, false
		}
		this, isVar := ast.As[ast.Variable](call.Object())
		if !isVar || variable(this, f.Src) != token.TextThis {
			x = call.Object()
			continue
		}
		many := is(f, call.Name(), hasManyMethod)
		args := call.Args().Args()
		if !many && !is(f, call.Name(), hasOneMethod) || args.Len() == 0 {
			return relation{}, false
		}
		model, ok := r.text(value{src: v.src, x: args.At(0).Value()})
		return relation{model: strings.Clone(model), many: many}, ok
	}
}
