package codex

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/builtins"
	"github.com/stubbedev/php-parser-go/internal/genfile"
	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	coreStubs     = "stubs/core.php"
	functionStubs = "stubs/functions/*.php.gz"
	errBuiltins   = "scanning the embedded PHP %s %s: %v"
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

type base struct {
	classes, functions, constants, members, params, issues int
	classOrder, functionOrder                              []byName
}

type byName struct {
	name text
	at   uint32
}

func scanBuiltins(v token.Version) *File {
	s := scanners.Get().(*scanner)
	defer s.release()
	var mode lexer.Mode
	builtins.Inspect(v, func(t *ast.File, src string, resolved *names.Table) {
		s.src, s.names, mode = src, resolved, t.Mode
		ast.Walk(t.Program(), s.visit)
	})
	s.markBase()
	functions, err := fs.Glob(stubs, functionStubs)
	if err != nil {
		panic(fmt.Sprintf(errBuiltins, v, functionStubs, err))
	}
	overlay, err := genfile.PHP(stubs, functions...)
	if err != nil {
		panic(fmt.Sprintf(errBuiltins, v, functionStubs, err))
	}
	s.scanSource(v, functionStubs, overlay)
	s.overlay()
	core, err := stubs.ReadFile(coreStubs)
	if err != nil {
		panic(fmt.Sprintf(errBuiltins, v, coreStubs, err))
	}
	s.scanSource(v, coreStubs, string(core))
	s.overlay()
	return s.finish(v, mode)
}

func (s *scanner) scanSource(v token.Version, name, src string) {
	err := parser.Inspect(src, builtins.Syntax, func(t *ast.File) {
		s.src, s.names = src, names.Resolve(t, src)
		ast.Walk(t.Program(), s.visit)
	})
	if err != nil {
		panic(fmt.Sprintf(errBuiltins, v, name, err))
	}
}

func (s *scanner) markBase() {
	s.base = base{
		classes: len(s.f.classes), functions: len(s.f.functions), constants: len(s.f.constants),
		members: len(s.f.members), params: len(s.f.params), issues: len(s.f.issues),
		classOrder:    order(s, s.base.classOrder[:0], s.f.classes, func(r *classRecord) text { return r.name }),
		functionOrder: order(s, s.base.functionOrder[:0], s.f.functions, func(r *memberRecord) text { return r.name }),
	}
}

func order[R any](s *scanner, dst []byName, records []R, name func(*R) text) []byName {
	for i := range records {
		dst = append(dst, byName{name: name(&records[i]), at: uint32(i)})
	}
	slices.SortStableFunc(dst, func(a, b byName) int { return token.CompareFoldASCII(s.bytes(a.name), s.bytes(b.name)) })
	return dst
}

func (s *scanner) find(in []byName, name text) (uint32, bool) {
	i, ok := slices.BinarySearchFunc(in, s.bytes(name), func(e byName, name []byte) int { return token.CompareFoldASCII(s.bytes(e.name), name) })
	if !ok {
		return 0, false
	}
	return in[i].at, true
}

func (s *scanner) bytes(t text) []byte { return s.text[t.at : t.at+t.length] }

func (s *scanner) overlay() {
	b := &s.base
	for _, stub := range s.f.classes[b.classes:] {
		at, ok := s.find(b.classOrder, stub.name)
		if !ok {
			continue
		}
		into := &s.f.classes[at]
		if stub.templates.count > 0 {
			into.templates = stub.templates
		}
		if stub.inherits.count > 0 {
			into.inherits = stub.inherits
		}
		if stub.mixins.count > 0 {
			into.mixins = stub.mixins
		}
		into.docFlags |= stub.docFlags
		for _, m := range cut(s.f.members, stub.members) {
			if member, ok := s.matching(cut(s.f.members, into.members), m); ok {
				s.overlayMember(member, m)
			}
		}
	}
	for _, stub := range s.f.functions[b.functions:] {
		if at, ok := s.find(b.functionOrder, stub.name); ok {
			s.overlayMember(&s.f.functions[at], stub)
		}
	}
	s.f.classes, s.f.functions, s.f.constants = s.f.classes[:b.classes], s.f.functions[:b.functions], s.f.constants[:b.constants]
	s.f.members, s.f.params, s.f.issues = s.f.members[:b.members], s.f.params[:b.params], s.f.issues[:b.issues]
}

func (s *scanner) matching(in []memberRecord, m memberRecord) (*memberRecord, bool) {
	for i := range in {
		if in[i].kind == m.kind && token.CompareFoldASCII(s.bytes(in[i].name), s.bytes(m.name)) == 0 {
			return &in[i], true
		}
	}
	return nil, false
}

func (s *scanner) overlayMember(into *memberRecord, stub memberRecord) {
	if stub.docType != 0 {
		into.docType = stub.docType
	}
	into.docFlags |= stub.docFlags
	into.signature = s.mergeSignature(into.signature, stub.signature)
	for i := range min(into.params.count, stub.params.count) {
		param, from := &s.f.params[into.params.first+i], s.f.params[stub.params.first+i]
		if from.docType != 0 {
			param.docType = from.docType
		}
		if from.out != 0 {
			param.out = from.out
		}
	}
}

func (s *scanner) mergeSignature(into, from uint32) uint32 {
	if from == 0 {
		return into
	}
	if into == 0 {
		return from
	}
	merged, stub := &s.f.signatures[into-1], s.f.signatures[from-1]
	if stub.templates.count > 0 {
		merged.templates = stub.templates
	}
	if stub.throws.count > 0 {
		merged.throws = stub.throws
	}
	if stub.asserts.count > 0 {
		merged.asserts = stub.asserts
	}
	if stub.selfOut != 0 {
		merged.selfOut = stub.selfOut
	}
	return into
}
