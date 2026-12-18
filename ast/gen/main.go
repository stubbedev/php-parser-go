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
	"reflect"
	"slices"
	"strconv"
	"strings"
)

const (
	schemaPath = "gen/schema.go"
	outputPath = "nodes_generated.go"
	mutableTag = "mutable"
	maxFlags   = 7
)

func main() {
	out, err := Generate(schemaPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(outputPath, out, 0o644); err != nil {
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
	name    string
	kind    fieldKind
	elem    string
	word    int
	bit     int
	mutable bool
}

type nodeKind struct {
	name     string
	category string
	fields   []field
	words    int
}

func (n nodeKind) inline() bool { return n.words == 1 }

var categories = map[string]string{"expr": "Expr", "stmt": "Stmt", "member": "Member", "typ": "Type"}

var categoryOrder = []string{"Expr", "Stmt", "Member", "Type"}

const anyNode = "Node"

func Generate(path string) ([]byte, error) {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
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
			return nil, fmt.Errorf("%s: node %s: %w", path, ts.Name.Name, err)
		}
		kinds = append(kinds, k)
	}
	var b bytes.Buffer
	writeFile(&b, kinds)
	out, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting the generated nodes: %w", err)
	}
	return out, nil
}

func readKind(ts *ast.TypeSpec, known map[string]bool) (nodeKind, error) {
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return nodeKind{}, errors.New("not a struct")
	}
	k := nodeKind{name: ts.Name.Name}
	flags, tokens := 0, 0
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			ident, ok := f.Type.(*ast.Ident)
			if !ok {
				return k, fmt.Errorf("embedded field of type %T", f.Type)
			}
			if ident.Name == "Span" {
				continue
			}
			category, ok := categories[ident.Name]
			if !ok {
				return k, fmt.Errorf("embeds %s, which is no category", ident.Name)
			}
			k.category = category
			continue
		}
		mutable := false
		if f.Tag != nil {
			tag, err := strconv.Unquote(f.Tag.Value)
			if err != nil {
				return k, fmt.Errorf("tag %s: %w", f.Tag.Value, err)
			}
			mutable = reflect.StructTag(tag).Get("ast") == mutableTag
		}
		for _, name := range f.Names {
			fd, err := readField(name.Name, f.Type, known)
			if err != nil {
				return k, fmt.Errorf("field %s: %w", name.Name, err)
			}
			fd.mutable = mutable
			switch fd.kind {
			case fieldFlag:
				fd.bit = flags
				flags++
			case fieldToken:
				tokens++
			case fieldSpan:
				fd.word = k.words
				k.words += 2
			default:
				fd.word = k.words
				k.words++
			}
			if fd.mutable && fd.kind != fieldChild {
				return k, fmt.Errorf("field %s: only a child can be mutable", name.Name)
			}
			k.fields = append(k.fields, fd)
		}
	}
	if flags > maxFlags {
		return k, fmt.Errorf("%d bool fields, at most %d fit", flags, maxFlags)
	}
	if tokens > 1 {
		return k, fmt.Errorf("%d token.Kind fields, at most one fits", tokens)
	}
	for i := range k.fields {
		if k.fields[i].mutable && k.inline() {
			return k, fmt.Errorf("field %s: a mutable child needs a node of two or more words", k.fields[i].name)
		}
	}
	return k, nil
}

func readField(name string, t ast.Expr, known map[string]bool) (field, error) {
	switch t := t.(type) {
	case *ast.Ident:
		switch {
		case t.Name == "bool":
			return field{name: name, kind: fieldFlag}, nil
		case t.Name == "Span":
			return field{name: name, kind: fieldSpan}, nil
		case t.Name == anyNode || isCategory(t.Name):
			return field{name: name, kind: fieldChild, elem: t.Name}, nil
		}
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok && pkg.Name == "token" && t.Sel.Name == "Kind" {
			return field{name: name, kind: fieldToken}, nil
		}
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok && known[ident.Name] {
			return field{name: name, kind: fieldChild, elem: ident.Name}, nil
		}
	case *ast.ArrayType:
		elem, err := readField(name, t.Elt, known)
		if err != nil || elem.kind != fieldChild {
			return field{}, fmt.Errorf("a list holds nodes, not %T", t.Elt)
		}
		return field{name: name, kind: fieldNodes, elem: elem.elem}, nil
	}
	return field{}, fmt.Errorf("unsupported type %T", t)
}

func isCategory(name string) bool {
	return slices.Contains(categoryOrder, name)
}

func kindConst(name string) string { return "Kind" + name }

func writeFile(b *bytes.Buffer, kinds []nodeKind) {
	b.WriteString("// Code generated by go generate; DO NOT EDIT.\n\npackage ast\n\nimport \"github.com/stubbedev/php-parser-go/token\"\n\n")
	b.WriteString("const (\n\tKindInvalid Kind = iota\n")
	for _, k := range kinds {
		fmt.Fprintf(b, "\t%s\n", kindConst(k.name))
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(b, "const NumKinds = %d\n\n", len(kinds)+1)

	b.WriteString("var kindNames = [NumKinds]string{\n\tKindInvalid: \"Invalid\",\n")
	for _, k := range kinds {
		fmt.Fprintf(b, "\t%s: %q,\n", kindConst(k.name), k.name)
	}
	b.WriteString("}\n\n")

	b.WriteString("var kindCategories = [NumKinds]category{\n")
	for _, k := range kinds {
		if k.category != "" {
			fmt.Fprintf(b, "\t%s: category%s,\n", kindConst(k.name), k.category)
		}
	}
	b.WriteString("}\n\n")

	b.WriteString("var kindLayouts = [NumKinds]layout{\n")
	for _, k := range kinds {
		var slots []string
		for _, f := range k.fields {
			switch f.kind {
			case fieldChild:
				slots = append(slots, "slotChild")
			case fieldNodes:
				slots = append(slots, "slotNodes")
			case fieldSpan:
				slots = append(slots, "slotSpan")
			}
		}
		if len(slots) == 0 {
			continue
		}
		fmt.Fprintf(b, "\t%s: {inline: %t, slots: []slot{%s}},\n", kindConst(k.name), k.inline(), strings.Join(slots, ", "))
	}
	b.WriteString("}\n\n")

	for _, c := range categoryOrder {
		writeViewType(b, c)
		fmt.Fprintf(b, "func (%s) is(k Kind) bool { return kindCategories[k] == category%s }\n\n", c, c)
	}
	for _, k := range kinds {
		writeKind(b, k)
	}
}

func writeViewType(b *bytes.Buffer, name string) {
	fmt.Fprintf(b, "type %s struct {\n\t_ [0]*%s\n\tnode\n}\n\n", name, name)
	fmt.Fprintf(b, "func (%s) wrap(n node) %s { return %s{node: n} }\n\n", name, name, name)
}

func viewType(f field) string {
	if f.kind == fieldNodes {
		return "Nodes[" + f.elem + "]"
	}
	return f.elem
}

func (n nodeKind) wordExpr(f field, offset int) string {
	if n.inline() {
		return "n.inline()"
	}
	return fmt.Sprintf("n.word(%d)", f.word+offset)
}

func writeKind(b *bytes.Buffer, k nodeKind) {
	writeViewType(b, k.name)
	fmt.Fprintf(b, "func (%s) is(k Kind) bool { return k == %s }\n\n", k.name, kindConst(k.name))
	if k.category != "" {
		fmt.Fprintf(b, "func (n %s) %s() %s { return %s{node: n.node} }\n\n", k.name, k.category, k.category, k.category)
	}
	if k.category == "Expr" {
		fmt.Fprintf(b, "func (n %s) Parenthesized() bool { return n.flag(parenthesizedBit) }\n\n", k.name)
	}
	for _, f := range k.fields {
		switch f.kind {
		case fieldChild:
			fmt.Fprintf(b, "func (n %s) %s() %s { return %s{node: n.at(%s)} }\n\n", k.name, f.name, f.elem, f.elem, k.wordExpr(f, 0))
			if f.mutable {
				fmt.Fprintf(b, "func (n %s) set%s(c %s) { n.setWord(%d, uint32(c.id)) }\n\n", k.name, f.name, f.elem, f.word)
			}
		case fieldNodes:
			fmt.Fprintf(b, "func (n %s) %s() Nodes[%s] { return Nodes[%s]{n.f, %s} }\n\n", k.name, f.name, f.elem, f.elem, k.wordExpr(f, 0))
		case fieldFlag:
			fmt.Fprintf(b, "func (n %s) %s() bool { return n.flag(%d) }\n\n", k.name, f.name, f.bit)
		case fieldToken:
			fmt.Fprintf(b, "func (n %s) %s() token.Kind { return n.token() }\n\n", k.name, f.name)
		case fieldSpan:
			fmt.Fprintf(b, "func (n %s) %s() Span { return Span{%s, %s} }\n\n", k.name, f.name, k.wordExpr(f, 0), k.wordExpr(f, 1))
		}
	}
	writeData(b, k)
}

func writeData(b *bytes.Buffer, k nodeKind) {
	fmt.Fprintf(b, "type %sData struct {\n\tSpan Span\n", k.name)
	for _, f := range k.fields {
		switch f.kind {
		case fieldChild, fieldNodes:
			fmt.Fprintf(b, "\t%s %s\n", f.name, viewType(f))
		case fieldFlag:
			fmt.Fprintf(b, "\t%s bool\n", f.name)
		case fieldToken:
			fmt.Fprintf(b, "\t%s token.Kind\n", f.name)
		case fieldSpan:
			fmt.Fprintf(b, "\t%s Span\n", f.name)
		}
	}
	b.WriteString("}\n\n")

	tok, flags := "token.Invalid", "0"
	var words, bits []string
	for _, f := range k.fields {
		switch f.kind {
		case fieldChild:
			words = append(words, fmt.Sprintf("uint32(d.%s.id)", f.name))
		case fieldNodes:
			words = append(words, fmt.Sprintf("d.%s.off", f.name))
		case fieldSpan:
			words = append(words, fmt.Sprintf("d.%s.Start", f.name), fmt.Sprintf("d.%s.End", f.name))
		case fieldFlag:
			bits = append(bits, fmt.Sprintf("bit(d.%s, %d)", f.name, f.bit))
		case fieldToken:
			tok = "d." + f.name
		}
	}
	if len(bits) > 0 {
		flags = strings.Join(bits, " | ")
	}
	fmt.Fprintf(b, "func (b *Builder) Add%s(d %sData) %s {\n", k.name, k.name, k.name)
	data := "0"
	switch {
	case k.inline():
		data = words[0]
	case len(words) > 0:
		slots := make([]string, len(words))
		for i := range words {
			slots[i] = fmt.Sprintf("w[%d]", i)
		}
		fmt.Fprintf(b, "\tw, at := b.reserve(%d)\n\t%s = %s\n", len(words), strings.Join(slots, ", "), strings.Join(words, ", "))
		data = "at"
	}
	fmt.Fprintf(b, "\treturn %s{node: b.add(%s, d.Span, %s, %s, %s)}\n}\n\n", k.name, kindConst(k.name), tok, flags, data)
}
