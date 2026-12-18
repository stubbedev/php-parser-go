package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"text/template"
)

const (
	generatorDir = "gen"
	schemaFile   = "schema.go"
	outputPath   = "nodes_generated.go"
	parentDir    = ".."
	outputMode   = 0o644
	maxFlags     = 7

	tagKey     = "ast"
	mutableTag = "mutable"

	schemaSpan        = "Span"
	schemaBool        = "bool"
	schemaTokenPkg    = "token"
	schemaTokenKind   = "Kind"
	schemaExpr        = "expr"
	schemaStmt        = "stmt"
	schemaMember      = "member"
	schemaType        = "typ"
	anyNode           = "Node"
	categoryExpr      = "Expr"
	categoryStmt      = "Stmt"
	categoryMember    = "Member"
	categoryType      = "Type"
	templateName      = "nodes"
	errParsingSchema  = "parsing %s: %w"
	errNode           = "%s: node %s: %w"
	errTemplate       = "writing the generated nodes: %w"
	errFormatting     = "formatting the generated nodes: %w"
	errNotStruct      = "not a struct"
	errEmbedded       = "embedded field of type %T"
	errNoCategory     = "embeds %s, which is no category"
	errTag            = "tag %s: %w"
	errField          = "field %s: %w"
	errMutableChild   = "field %s: only a child can be mutable"
	errTooManyFlags   = "%d bool fields, at most %d fit"
	errTooManyTokens  = "%d token.Kind fields, at most one fits"
	errMutableInline  = "field %s: a mutable child needs a node of two or more words"
	errListOfNonNodes = "a list holds nodes, not %T"
	errUnsupported    = "unsupported type %T"
	errOutOfDate      = outputPath + " is out of date: run go generate ./ast"
)

var schemaPath = filepath.Join(generatorDir, schemaFile)

func main() {
	out, err := Generate(schemaPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(outputPath, out, outputMode); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type fieldKind uint8

const (
	fieldChild fieldKind = iota
	fieldNodes
	fieldFlag
	fieldToken
	fieldSpan
)

type field struct {
	Name    string
	Elem    string
	Word    int
	Bit     int
	Mutable bool
	kind    fieldKind
	inline  bool
}

func (f field) IsChild() bool { return f.kind == fieldChild }
func (f field) IsNodes() bool { return f.kind == fieldNodes }
func (f field) IsFlag() bool  { return f.kind == fieldFlag }
func (f field) IsToken() bool { return f.kind == fieldToken }
func (f field) IsSpan() bool  { return f.kind == fieldSpan }

func (f field) Read(offset int) read { return read{Inline: f.inline, Word: f.Word + offset} }

type read struct {
	Inline bool
	Word   int
}

type wordPart uint8

const (
	partChild wordPart = iota
	partNodes
	partSpanStart
	partSpanEnd
)

type word struct {
	Name string
	part wordPart
}

func (w word) IsChild() bool     { return w.part == partChild }
func (w word) IsNodes() bool     { return w.part == partNodes }
func (w word) IsSpanStart() bool { return w.part == partSpanStart }

type nodeKind struct {
	Name     string
	Category string
	Fields   []field
	words    int
}

func (n nodeKind) Inline() bool { return n.words == 1 }

func (n nodeKind) IsExpr() bool { return n.Category == categoryExpr }

func (n nodeKind) Slots() []field {
	return slices.DeleteFunc(slices.Clone(n.Fields), func(f field) bool { return f.IsFlag() || f.IsToken() })
}

func (n nodeKind) Flags() []field {
	return slices.DeleteFunc(slices.Clone(n.Fields), func(f field) bool { return !f.IsFlag() })
}

func (n nodeKind) Token() *field {
	i := slices.IndexFunc(n.Fields, field.IsToken)
	if i < 0 {
		return nil
	}
	return &n.Fields[i]
}

func (n nodeKind) Words() []word {
	var ws []word
	for _, f := range n.Fields {
		switch f.kind {
		case fieldChild:
			ws = append(ws, word{f.Name, partChild})
		case fieldNodes:
			ws = append(ws, word{f.Name, partNodes})
		case fieldSpan:
			ws = append(ws, word{f.Name, partSpanStart}, word{f.Name, partSpanEnd})
		}
	}
	return ws
}

var categories = map[string]string{
	schemaExpr:   categoryExpr,
	schemaStmt:   categoryStmt,
	schemaMember: categoryMember,
	schemaType:   categoryType,
}

var categoryOrder = []string{categoryExpr, categoryStmt, categoryMember, categoryType}

var nodes = template.Must(template.New(templateName).Parse(nodesTemplate))

func Generate(path string) ([]byte, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf(errParsingSchema, path, err)
	}
	var specs []*ast.TypeSpec
	known := map[string]bool{}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok {
				specs = append(specs, ts)
				known[ts.Name.Name] = true
			}
		}
	}
	kinds := make([]nodeKind, 0, len(specs))
	for _, ts := range specs {
		k, err := readKind(ts, known)
		if err != nil {
			return nil, fmt.Errorf(errNode, path, ts.Name.Name, err)
		}
		kinds = append(kinds, k)
	}
	var b bytes.Buffer
	data := struct {
		Categories []string
		Kinds      []nodeKind
		NumKinds   int
	}{categoryOrder, kinds, len(kinds) + 1}
	if err := nodes.Execute(&b, data); err != nil {
		return nil, fmt.Errorf(errTemplate, err)
	}
	out, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf(errFormatting, err)
	}
	return out, nil
}

func readKind(ts *ast.TypeSpec, known map[string]bool) (nodeKind, error) {
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return nodeKind{}, errors.New(errNotStruct)
	}
	k := nodeKind{Name: ts.Name.Name}
	flags, tokens := 0, 0
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			ident, ok := f.Type.(*ast.Ident)
			if !ok {
				return k, fmt.Errorf(errEmbedded, f.Type)
			}
			if ident.Name == schemaSpan {
				continue
			}
			category, ok := categories[ident.Name]
			if !ok {
				return k, fmt.Errorf(errNoCategory, ident.Name)
			}
			k.Category = category
			continue
		}
		mutable := false
		if f.Tag != nil {
			tag, err := strconv.Unquote(f.Tag.Value)
			if err != nil {
				return k, fmt.Errorf(errTag, f.Tag.Value, err)
			}
			mutable = reflect.StructTag(tag).Get(tagKey) == mutableTag
		}
		for _, name := range f.Names {
			fd, err := readField(name.Name, f.Type, known)
			if err != nil {
				return k, fmt.Errorf(errField, name.Name, err)
			}
			fd.Mutable = mutable
			switch fd.kind {
			case fieldFlag:
				fd.Bit = flags
				flags++
			case fieldToken:
				tokens++
			case fieldSpan:
				fd.Word = k.words
				k.words += 2
			default:
				fd.Word = k.words
				k.words++
			}
			if fd.Mutable && fd.kind != fieldChild {
				return k, fmt.Errorf(errMutableChild, name.Name)
			}
			k.Fields = append(k.Fields, fd)
		}
	}
	if flags > maxFlags {
		return k, fmt.Errorf(errTooManyFlags, flags, maxFlags)
	}
	if tokens > 1 {
		return k, fmt.Errorf(errTooManyTokens, tokens)
	}
	for i := range k.Fields {
		if k.Fields[i].Mutable && k.Inline() {
			return k, fmt.Errorf(errMutableInline, k.Fields[i].Name)
		}
		k.Fields[i].inline = k.Inline()
	}
	return k, nil
}

func readField(name string, t ast.Expr, known map[string]bool) (field, error) {
	switch t := t.(type) {
	case *ast.Ident:
		switch {
		case t.Name == schemaBool:
			return field{Name: name, kind: fieldFlag}, nil
		case t.Name == schemaSpan:
			return field{Name: name, kind: fieldSpan}, nil
		case t.Name == anyNode || slices.Contains(categoryOrder, t.Name):
			return field{Name: name, kind: fieldChild, Elem: t.Name}, nil
		}
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok && pkg.Name == schemaTokenPkg && t.Sel.Name == schemaTokenKind {
			return field{Name: name, kind: fieldToken}, nil
		}
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok && known[ident.Name] {
			return field{Name: name, kind: fieldChild, Elem: ident.Name}, nil
		}
	case *ast.ArrayType:
		elem, err := readField(name, t.Elt, known)
		if err != nil || elem.kind != fieldChild {
			return field{}, fmt.Errorf(errListOfNonNodes, t.Elt)
		}
		return field{Name: name, kind: fieldNodes, Elem: elem.Elem}, nil
	}
	return field{}, fmt.Errorf(errUnsupported, t)
}
