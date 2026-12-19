package laravel

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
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
	Path = "laravel://aliases.php"

	frameworkPackage = "laravel/framework"
	rootPackage      = "the root package"
	configDir        = "config"
	appConfig        = "app.php"
	aliasesKey       = "aliases"
	ignoreAll        = "*"
	facadeClass      = `Illuminate\Support\Facades\Facade`
	collectionClass  = `Illuminate\Support\Collection`
	collectFunction  = "collect"
	defaultAliases   = "defaultAliases"
	mergeMethod      = "merge"
	exceptMethod     = "except"
	toArrayMethod    = "toArray"
	allMethod        = "all"
	sourceHeader     = "<?php\n"
	sourceAlias      = "class_alias('%s', '%s');\n"
	classSeparator   = string(rune(token.CharBackslash))
	escapedBackslash = classSeparator + classSeparator
	quote            = string(rune(token.CharSingleQuote))
	escapedQuote     = classSeparator + quote
	emptyArrayJSON   = "[]"
)

var (
	ErrNotLaravel = errors.New(msgNotLaravel)
	ErrNotStatic  = errors.New(msgNotStatic)
	errNoAliases  = errors.New(msgNoAliases)

	emptyArray = []byte(emptyArrayJSON)
	quoter     = strings.NewReplacer(classSeparator, escapedBackslash, quote, escapedQuote)
)

type Aliases map[string]string

type discovery struct {
	Laravel laravelExtra `json:"laravel"`
}

func (d *discovery) UnmarshalJSON(data []byte) error {
	type plain discovery
	return unmarshalObject(data, (*plain)(d))
}

type laravelExtra struct {
	Aliases      map[string]string `json:"aliases"`
	DontDiscover []string          `json:"dont-discover"`
}

func (l *laravelExtra) UnmarshalJSON(data []byte) error {
	type plain laravelExtra
	return unmarshalObject(data, (*plain)(l))
}

func unmarshalObject(data []byte, into any) error {
	if bytes.Equal(bytes.TrimSpace(data), emptyArray) {
		return nil
	}
	return json.Unmarshal(data, into)
}

func Discover(fsys fs.FS, autoload *composer.Autoload) (Aliases, error) {
	packages, err := composer.Installed(fsys, autoload.VendorDir())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(packages, func(p composer.Package) bool { return p.Name == frameworkPackage })
	if i < 0 {
		return nil, ErrNotLaravel
	}
	r := reader{fsys: fsys, autoload: autoload}
	aliases, err := r.configured(packages[i].Dir)
	if err != nil {
		return nil, err
	}
	discovered, err := packageAliases(autoload.Extra(), packages)
	if err != nil {
		return nil, err
	}
	maps.Copy(aliases, discovered)
	return aliases, nil
}

func packageAliases(rootExtra json.RawMessage, packages []composer.Package) (Aliases, error) {
	var root discovery
	if err := unmarshalExtra(rootExtra, &root); err != nil {
		return nil, fmt.Errorf(errExtra, rootPackage, err)
	}
	ignored := root.Laravel.DontDiscover
	extras := make([]discovery, len(packages))
	for i, p := range packages {
		if err := unmarshalExtra(p.Extra, &extras[i]); err != nil {
			return nil, fmt.Errorf(errExtra, p.Name, err)
		}
		ignored = append(ignored, extras[i].Laravel.DontDiscover...)
	}
	aliases := Aliases{}
	if slices.Contains(root.Laravel.DontDiscover, ignoreAll) {
		return aliases, nil
	}
	for i, p := range packages {
		if !slices.Contains(ignored, p.Name) {
			maps.Copy(aliases, extras[i].Laravel.Aliases)
		}
	}
	return aliases, nil
}

func unmarshalExtra(extra json.RawMessage, into *discovery) error {
	if len(extra) == 0 {
		return nil
	}
	return into.UnmarshalJSON(extra)
}

func (a Aliases) Source() string {
	var b strings.Builder
	b.WriteString(sourceHeader)
	for _, alias := range slices.Sorted(maps.Keys(a)) {
		fmt.Fprintf(&b, sourceAlias, quoter.Replace(a[alias]), quoter.Replace(alias))
	}
	return b.String()
}

type reader struct {
	fsys     fs.FS
	autoload *composer.Autoload
}

type file struct {
	name  string
	src   string
	tree  *ast.File
	names *names.Table
	eval  consteval.Evaluator
}

func (r reader) open(name string) (*file, error) {
	src, err := hostfs.ReadString(r.fsys, name)
	if err != nil {
		return nil, fmt.Errorf(errReading, name, err)
	}
	tree, err := parser.Parse(src, token.Latest)
	if err != nil {
		return nil, fmt.Errorf(errParsing, name, err)
	}
	table := names.Resolve(tree, src)
	return &file{name: name, src: src, tree: tree, names: table, eval: consteval.New(src, table)}, nil
}

func (r reader) configured(frameworkDir string) (Aliases, error) {
	for _, dir := range [...]string{r.autoload.Dir(), frameworkDir} {
		f, err := r.open(filepath.Join(dir, configDir, appConfig))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		aliases, err := r.configAliases(f)
		if err = errors.Join(err, f.close()); !errors.Is(err, errNoAliases) {
			return aliases, err
		}
	}
	return Aliases{}, nil
}

func (r reader) configAliases(f *file) (Aliases, error) {
	config, err := f.returned(f.tree.Program().Stmts())
	if err != nil {
		return nil, err
	}
	for _, item := range config.Items().All() {
		if key, ok := f.eval.Eval(item.Key()); ok {
			if text, ok := key.Text(); ok && text == aliasesKey {
				return r.aliases(f, item.Value())
			}
		}
	}
	return nil, fmt.Errorf(errIn, f.name, errNoAliases)
}

func (f *file) close() error { return f.tree.Close() }

func (f *file) returned(stmts ast.Nodes[ast.Stmt]) (ast.Array, error) {
	for _, s := range stmts.All() {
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
	return ast.Array{}, f.notStatic(f.tree.Program().Node())
}

func (f *file) notStatic(n ast.Node) error {
	return fmt.Errorf(errAt, f.name, n.Span().Text(f.src), ErrNotStatic)
}

func (r reader) aliases(f *file, x ast.Expr) (Aliases, error) {
	switch x.Kind() {
	case ast.KindArray:
		return f.literal(x)
	case ast.KindMethodCall:
		return r.method(f, ast.Narrow[ast.MethodCall](x))
	case ast.KindStaticCall:
		call := ast.Narrow[ast.StaticCall](x)
		if f.className(call.Class()) == facadeClass && f.is(call.Name(), defaultAliases) {
			return r.defaults()
		}
	case ast.KindCall:
		call := ast.Narrow[ast.Call](x)
		if fetch, ok := ast.As[ast.ConstFetch](call.Callee()); ok && f.function(fetch) == collectFunction {
			return r.argument(f, call.Args(), x)
		}
	case ast.KindNew:
		n := ast.Narrow[ast.New](x)
		if f.className(n.Class()) == collectionClass {
			return r.argument(f, n.Args(), x)
		}
	}
	return nil, f.notStatic(x.Node())
}

func (r reader) method(f *file, call ast.MethodCall) (Aliases, error) {
	on, err := r.aliases(f, call.Object())
	if err != nil {
		return nil, err
	}
	switch {
	case f.is(call.Name(), toArrayMethod), f.is(call.Name(), allMethod):
		if call.Args().Args().Len() == 0 {
			return on, nil
		}
	case f.is(call.Name(), mergeMethod):
		added, err := r.argument(f, call.Args(), call.Expr())
		if err != nil {
			return nil, err
		}
		maps.Copy(on, added)
		return on, nil
	case f.is(call.Name(), exceptMethod):
		return f.except(on, call)
	}
	return nil, f.notStatic(call.Node())
}

func (r reader) argument(f *file, args ast.ArgList, x ast.Expr) (Aliases, error) {
	list := args.Args()
	if list.Len() != 1 || list.At(0).Unpack() || !list.At(0).Name().IsNil() {
		return nil, f.notStatic(x.Node())
	}
	return r.aliases(f, list.At(0).Value())
}

func (f *file) except(on Aliases, call ast.MethodCall) (Aliases, error) {
	list := call.Args().Args()
	if list.Len() != 1 {
		return nil, f.notStatic(call.Node())
	}
	v, ok := f.eval.Eval(list.At(0).Value())
	if !ok || v.Kind() != consteval.Array {
		return nil, f.notStatic(call.Node())
	}
	for _, item := range v.Items() {
		key, ok := item.Value.Text()
		if !ok {
			return nil, f.notStatic(call.Node())
		}
		delete(on, key)
	}
	return on, nil
}

func (f *file) literal(x ast.Expr) (Aliases, error) {
	v, ok := f.eval.Eval(x)
	if !ok || v.Kind() != consteval.Array {
		return nil, f.notStatic(x.Node())
	}
	aliases := make(Aliases, len(v.Items()))
	for _, item := range v.Items() {
		alias, isText := item.Key.Text()
		class, isClass := item.Value.Text()
		if !isText || !isClass {
			return nil, f.notStatic(x.Node())
		}
		aliases[alias] = strings.TrimPrefix(class, classSeparator)
	}
	return aliases, nil
}

func (r reader) defaults() (Aliases, error) {
	for candidate := range r.autoload.Candidates(facadeClass) {
		f, err := r.open(candidate)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		aliases, err := r.defaultsIn(f)
		return aliases, errors.Join(err, f.close())
	}
	return nil, fmt.Errorf(errNoClass, facadeClass, fs.ErrNotExist)
}

func (r reader) defaultsIn(f *file) (Aliases, error) {
	var body ast.Block
	ast.Walk(f.tree.Program().Node(), func(n ast.Node) bool {
		m, ok := ast.As[ast.Method](n)
		if ok && strings.EqualFold(m.Name().Span().Text(f.src), defaultAliases) {
			body = m.Body()
		}
		return body.IsNil()
	})
	if body.IsNil() {
		return nil, fmt.Errorf(errNoMethod, f.name, facadeClass, defaultAliases)
	}
	for _, s := range body.Stmts().All() {
		if ret, ok := ast.As[ast.Return](s); ok {
			return r.aliases(f, ret.Value())
		}
	}
	return nil, f.notStatic(body.Node())
}

func (f *file) className(x ast.Expr) string {
	fetch, ok := ast.As[ast.ConstFetch](x)
	if !ok {
		return token.TextNone
	}
	r, ok := f.names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return r.Name
}

func (f *file) function(fetch ast.ConstFetch) string {
	r, ok := f.names.Lookup(fetch.Name().ID())
	if !ok {
		return token.TextNone
	}
	return strings.ToLower(r.Effective())
}

func (f *file) is(name ast.Expr, method string) bool {
	id, ok := ast.As[ast.IdentifierExpr](name)
	return ok && strings.EqualFold(id.Span().Text(f.src), method)
}
