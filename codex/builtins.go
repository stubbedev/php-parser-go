package codex

import (
	"embed"
	"fmt"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	stubFile    = "stubs/core.php"
	errBuiltins = "scanning the embedded PHP %s %s: %v"
)

//go:embed stubs
var stubs embed.FS

var builtinFiles = func() (files [token.Latest + 1]func() *File) {
	for v := range files {
		files[v] = sync.OnceValue(func() *File { return scanBuiltins(token.Version(v)) })
	}
	return files
}()

func Builtins(v token.Version) *File { return builtinFiles[v]() }

func scanBuiltins(v token.Version) *File {
	stub, err := stubs.ReadFile(stubFile)
	if err != nil {
		panic(fmt.Sprintf(errBuiltins, v, stubFile, err))
	}
	s := scanners.Get().(*scanner)
	defer s.release()
	var mode lexer.Mode
	for i, src := range [...]string{builtins.Source(v), string(stub)} {
		err := parser.Inspect(src, v, func(t *ast.File) {
			s.src, s.names, mode = src, names.Resolve(t, src), t.Mode
			ast.Walk(t.Program(), s.visit)
		})
		if err != nil {
			panic(fmt.Sprintf(errBuiltins, v, builtins.Path, err))
		}
		if i == 0 {
			s.baseClasses, s.baseFunctions, s.baseConstants = len(s.f.classes), len(s.f.functions), len(s.f.constants)
		}
	}
	s.overlay()
	return s.finish(v, mode)
}

func (s *scanner) overlay() {
	for _, stub := range s.f.classes[s.baseClasses:] {
		for i := range s.f.classes[:s.baseClasses] {
			base := &s.f.classes[i]
			if !strings.EqualFold(s.str(base.name), s.str(stub.name)) {
				continue
			}
			base.templates, base.inherits = stub.templates, stub.inherits
			for _, m := range s.f.members[stub.members.first : stub.members.first+stub.members.count] {
				if into, ok := s.matching(s.f.members[base.members.first:base.members.first+base.members.count], m); ok {
					s.overlayMember(into, m)
				}
			}
		}
	}
	for _, stub := range s.f.functions[s.baseFunctions:] {
		if into, ok := s.matching(s.f.functions[:s.baseFunctions], stub); ok {
			s.overlayMember(into, stub)
		}
	}
	s.f.classes, s.f.functions, s.f.constants = s.f.classes[:s.baseClasses], s.f.functions[:s.baseFunctions], s.f.constants[:s.baseConstants]
}

func (s *scanner) matching(in []memberRecord, m memberRecord) (*memberRecord, bool) {
	for i := range in {
		if in[i].kind == m.kind && strings.EqualFold(s.str(in[i].name), s.str(m.name)) {
			return &in[i], true
		}
	}
	return nil, false
}

func (s *scanner) overlayMember(into *memberRecord, stub memberRecord) {
	into.docType, into.signature = stub.docType, stub.signature
	for i := range min(into.params.count, stub.params.count) {
		param, from := &s.f.params[into.params.first+i], s.f.params[stub.params.first+i]
		param.docType, param.out = from.docType, from.out
	}
}
