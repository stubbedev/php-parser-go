package main

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	phpExtension    = ".php"
	stubExtension   = ".stub"
	phpstanStubsDir = "stubs/"
	stormMapFile    = "PhpStormStubsMap.php"
	stormClasses    = "CLASSES"
	stormFunctions  = "FUNCTIONS"
	listSeparator   = ","
	groupSpace      = "-"
	otherGroup      = "other"
	versionDot      = "."
	phpstanStubs    = "Memcached,Redis,ReflectionAttribute,ReflectionClassConstant,ReflectionFunctionAbstract," +
		"ReflectionMethod,ReflectionParameter,ReflectionProperty,ReflectionType,iterable,ArrayObject,WeakReference," +
		"SensitiveParameterValue,ImagickPixel,PDOStatement,date,ibm_db2,mysqli,zip,dom,spl,SplObjectStorage,Exception," +
		"arrayFunctions,core,typeCheckingFunctions,Countable,file,stream_socket_client,stream_socket_server,ctype," +
		"ReflectionClassWithLazyObjects,ReflectionObjectWithLazyObjects,ReflectionEnumWithLazyObjects," +
		"socket_select_php8,json_validate,bcmath,uri,uri_php86,ext-ds"
	extensionDirs = "amqp,apcu,brotli,bz2,dba,decimal,ds,enchant,Ev,event,excimer,FFI,gnupg,grpc,igbinary,imagick," +
		"imap,inotify,ldap,lzf,mailparse,maxminddb,memcache,memcached,mongodb,msgpack,newrelic,oci8,odbc," +
		"opentelemetry,parallel,pcov,PDO,pgsql,pspell,rdkafka,redis,simdjson,snmp,sqlsrv,ssh2,swoole,tidy," +
		"uploadprogress,uuid,xdebug,xhprof,xsl,yaml,zmq,zstd"
	errStormMap   = "%s %s: %s has no %s map"
	errStormEntry = "%s: entry %s => %s is not a symbol and a path"
)

func keepPHPStan(rel string) bool {
	return rel == genfile.LicenseFile || strings.HasPrefix(rel, functionMapPrefix) || strings.HasPrefix(rel, phpstanStubsDir)
}

func keepStorm(rel string) bool { return rel == genfile.LicenseFile || path.Ext(rel) == phpExtension }

func groupName(dir string) string { return strings.ToLower(strings.ReplaceAll(dir, space, groupSpace)) }

type groups struct {
	classes, functions map[string]string
}

func (g groups) class(key string) string    { return lookupGroup(g.classes, key) }
func (g groups) function(key string) string { return lookupGroup(g.functions, key) }

func lookupGroup(m map[string]string, key string) string {
	if g, ok := m[key]; ok {
		return g
	}
	return otherGroup
}

func readGroups(files genfile.Files) (groups, error) {
	src := string(files[stormMapFile])
	maps := map[string]map[string]string{stormClasses: {}, stormFunctions: {}}
	var bad error
	err := parser.Inspect(src, target, func(tree *ast.File) {
		eval := consteval.New(src, names.Resolve(tree, src))
		ast.Walk(tree.Program(), func(n ast.Node) bool {
			c, ok := ast.As[ast.ClassConst](n)
			if !ok {
				return true
			}
			for _, item := range c.Items().All() {
				into, wanted := maps[item.Name().Span().Text(src)]
				value, ok := eval.Eval(item.Value())
				if !wanted || !ok {
					continue
				}
				for _, entry := range value.Items() {
					key, okKey := entry.Key.Text()
					file, okFile := entry.Value.Text()
					if !okKey || !okFile {
						bad = fmt.Errorf(errStormEntry, stormMapFile, entry.Key.Kind(), entry.Value.Kind())
						continue
					}
					dir, _, _ := strings.Cut(file, token.TextPathSeparator)
					into[strings.ToLower(key)] = groupName(dir)
				}
			}
			return false
		})
	})
	if err := errors.Join(err, bad); err != nil {
		return groups{}, err
	}
	for name, m := range maps {
		if len(m) == 0 {
			return groups{}, fmt.Errorf(errStormMap, storm.Repo, storm.Version, stormMapFile, name)
		}
	}
	return groups{classes: maps[stormClasses], functions: maps[stormFunctions]}, nil
}

type presence struct {
	classes, functions, constants map[string]bool
}

func newPresence() presence {
	return presence{classes: map[string]bool{}, functions: map[string]bool{}, constants: map[string]bool{}}
}

func (p presence) of(d *decl) map[string]bool {
	switch {
	case d.class != nil:
		return p.classes
	case d.fn != nil:
		return p.functions
	}
	return p.constants
}

func builtinPresence() (presence, error) {
	p := newPresence()
	for v := token.PHP74; v <= target; v++ {
		t, err := symbols.Parse(builtins.Reflection(v), target)
		if err != nil {
			return presence{}, err
		}
		for c := range t.Classes() {
			p.classes[strings.ToLower(c.Name())] = true
		}
		for f := range t.Functions() {
			p.functions[strings.ToLower(f.Name())] = true
		}
		for c := range t.Constants() {
			p.constants[strings.ToLower(c.Name())] = true
		}
	}
	return p, nil
}

func readPHPStanStubs(files genfile.Files) ([]*decl, error) {
	var out []*decl
	for name := range strings.SplitSeq(phpstanStubs, listSeparator) {
		file := phpstanStubsDir + name + stubExtension
		src, ok := files[file]
		if !ok {
			return nil, phpstan.Missing(file)
		}
		decls, err := readStubs(file, string(src))
		if err != nil {
			return nil, err
		}
		out = append(out, decls...)
	}
	return out, nil
}

func readExtensions(files genfile.Files) ([]*decl, error) {
	present, err := builtinPresence()
	if err != nil {
		return nil, err
	}
	seen := newPresence()
	paths := slices.Sorted(func(yield func(string) bool) {
		for p := range files {
			if path.Ext(p) == phpExtension && !yield(p) {
				return
			}
		}
	})
	var out []*decl
	for dir := range strings.SplitSeq(extensionDirs, listSeparator) {
		prefix := dir + token.TextPathSeparator
		for _, p := range paths {
			if !strings.HasPrefix(p, prefix) {
				continue
			}
			decls, err := readStubs(p, string(files[p]))
			if err != nil {
				return nil, err
			}
			for _, d := range decls {
				if present.of(d)[d.key] || seen.of(d)[d.key] {
					continue
				}
				seen.of(d)[d.key] = true
				d.group = groupName(dir)
				out = append(out, d)
			}
		}
	}
	return out, nil
}
