package types

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/stubbedev/php-parser-go/lexer"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

type Scope interface {
	Class(name string, at uint32) string
	Template(name string) (Type, bool)
	Alias(name string) (Type, bool)
	Self() string
	Parent() string
}

const (
	errUnknownKeyword = "unknown type keyword %q"
	errArguments      = "%s takes %d to %d type arguments, got %d"
	errNotInClass     = "%s outside a class"
	errVariable       = "variable %s is not a type"
	errLiteral        = "reading the literal %s: %w"
	errRangeBound     = "int range bound %s is neither an integer, min nor max"
	errGenericBase    = "%s takes no type arguments"
	errShapeBase      = "%s has no shape"
	errCallableBase   = "%s has no signature"
	errParamType      = "parameter %s has no type"
	errType           = "%s: %w"
	errEmptyType      = "empty type"

	textThis     = wordThis
	intBase      = 0
	intBits      = 64
	maxArguments = 2
)

var errNoType = errors.New(errEmptyType)

type docReader struct {
	a     *Arena
	scope Scope
}

func (a *Arena) FromDoc(t phpdoc.Type, scope Scope) (Type, error) {
	r := docReader{a: a, scope: scope}
	out, err := r.read(t)
	if err != nil {
		return Type{}, fmt.Errorf(errType, t.String(), err)
	}
	return out, nil
}

func (r *docReader) word(text string) string {
	for i := range len(text) {
		if token.LowerASCII(text[i]) == text[i] {
			continue
		}
		lower := []byte(text)
		for j := i; j < len(lower); j++ {
			lower[j] = token.LowerASCII(lower[j])
		}
		return string(lower)
	}
	return text
}

func (r *docReader) read(t phpdoc.Type) (Type, error) {
	a := r.a
	switch t.Kind() {
	case phpdoc.KindNone:
		return Type{}, errNoType
	case phpdoc.KindKeyword:
		return r.keyword(t)
	case phpdoc.KindName:
		return r.name(t)
	case phpdoc.KindVariable:
		if t.Text() != textThis {
			return Type{}, fmt.Errorf(errVariable, t.Text())
		}
		return r.self(t.Text(), This)
	case phpdoc.KindInt, phpdoc.KindFloat, phpdoc.KindString:
		return r.literal(t)
	case phpdoc.KindNullable:
		inner, err := r.read(t.Inner())
		if err != nil {
			return Type{}, err
		}
		return a.Union(inner, a.Null()), nil
	case phpdoc.KindUnion:
		return r.joined(t, a.Union)
	case phpdoc.KindIntersection:
		return r.joined(t, a.Intersection)
	case phpdoc.KindArray:
		inner, err := r.read(t.Inner())
		if err != nil {
			return Type{}, err
		}
		return a.Array(a.ArrayKey(), inner, MaybeEmpty), nil
	case phpdoc.KindOffset:
		inner, err := r.read(t.Inner())
		if err != nil {
			return Type{}, err
		}
		key, err := r.read(t.Key())
		if err != nil {
			return Type{}, err
		}
		return a.Operator(OffsetOf, inner, key), nil
	case phpdoc.KindGeneric:
		return r.generic(t)
	case phpdoc.KindShape:
		return r.shape(t)
	case phpdoc.KindCallable:
		return r.callable(t)
	case phpdoc.KindConditional:
		return r.conditional(t)
	case phpdoc.KindConstFetch:
		return r.constFetch(t)
	case phpdoc.KindVariance:
		return r.read(t.Inner())
	case phpdoc.KindWildcard:
		return a.Mixed(MixedAny), nil
	}
	return Type{}, fmt.Errorf(errUnknownKeyword, t.Text())
}

func (r *docReader) all(t phpdoc.Type) ([]Type, error) {
	a := r.a
	mark := len(a.parts)
	for e := range t.Elems() {
		t, err := r.read(e)
		if err != nil {
			return nil, err
		}
		a.parts = append(a.parts, t)
	}
	return a.parts[mark:], nil
}

func (r *docReader) self(text string, late Late) (Type, error) {
	class := r.scope.Self()
	if class == token.TextNone {
		return Type{}, fmt.Errorf(errNotInClass, text)
	}
	return r.a.Named(class, late), nil
}

func (r *docReader) keyword(t phpdoc.Type) (Type, error) {
	word := r.word(t.Text())
	switch word {
	case token.TextSelf:
		return r.self(word, Exact)
	case token.TextStatic:
		return r.self(word, Static)
	case token.TextParent:
		parent := r.scope.Parent()
		if parent == token.TextNone {
			return Type{}, fmt.Errorf(errNotInClass, word)
		}
		return r.a.Named(parent, Exact), nil
	}
	out, ok := r.a.Keyword(word)
	if !ok {
		return Type{}, fmt.Errorf(errUnknownKeyword, t.Text())
	}
	return out, nil
}

func (r *docReader) joined(t phpdoc.Type, join func(...Type) Type) (Type, error) {
	defer r.a.drop(len(r.a.parts))
	parts, err := r.all(t)
	if err != nil {
		return Type{}, err
	}
	return join(parts...), nil
}

func (r *docReader) name(t phpdoc.Type) (Type, error) {
	text := t.Text()
	if !strings.ContainsRune(text, token.CharBackslash) {
		if tpl, ok := r.scope.Template(text); ok {
			return r.a.Import(tpl), nil
		}
		if alias, ok := r.scope.Alias(text); ok {
			return r.a.Import(alias), nil
		}
	}
	return r.a.Class(r.scope.Class(text, t.Span().Start)), nil
}

func (r *docReader) literal(t phpdoc.Type) (Type, error) {
	text := t.Text()
	switch t.Kind() {
	case phpdoc.KindInt:
		v, err := strconv.ParseInt(text, intBase, intBits)
		if err != nil {
			return Type{}, fmt.Errorf(errLiteral, text, err)
		}
		return r.a.IntLit(v), nil
	case phpdoc.KindFloat:
		v, err := strconv.ParseFloat(text, intBits)
		if err != nil {
			return Type{}, fmt.Errorf(errLiteral, text, err)
		}
		return r.a.FloatLit(v), nil
	}
	v, ok := lexer.Unquote(text)
	if !ok {
		return Type{}, fmt.Errorf(errLiteral, text, errNoType)
	}
	return r.a.StringLit(v), nil
}

type generic struct {
	min, max int
	build    func(a *Arena, args []Type) Type
}

func (r *docReader) generic(t phpdoc.Type) (Type, error) {
	base := t.Base()
	defer r.a.drop(len(r.a.parts))
	if base.Kind() == phpdoc.KindName {
		args, err := r.all(t)
		if err != nil {
			return Type{}, err
		}
		named, err := r.name(base)
		if err != nil || named.Kind() != KindNamed {
			return Type{}, fmt.Errorf(errGenericBase, base.Text())
		}
		return r.a.Named(named.Class(), Exact, args...), nil
	}
	word := r.word(base.Text())
	switch word {
	case token.TextInt:
		return r.intRange(t)
	case token.TextSelf, token.TextStatic, token.TextParent:
		return r.genericClass(t, base)
	}
	spec, ok := generics[word]
	if !ok {
		return Type{}, fmt.Errorf(errGenericBase, base.Text())
	}
	args, err := r.all(t)
	if err != nil {
		return Type{}, err
	}
	if len(args) < spec.min || len(args) > spec.max {
		return Type{}, fmt.Errorf(errArguments, word, spec.min, spec.max, len(args))
	}
	return spec.build(r.a, args), nil
}

func (r *docReader) genericClass(t, base phpdoc.Type) (Type, error) {
	class, err := r.keyword(base)
	if err != nil {
		return Type{}, err
	}
	defer r.a.drop(len(r.a.parts))
	args, err := r.all(t)
	if err != nil {
		return Type{}, err
	}
	return r.a.Named(class.Class(), class.Late(), args...), nil
}

func (r *docReader) intRange(t phpdoc.Type) (Type, error) {
	if t.Len() != maxArguments {
		return Type{}, fmt.Errorf(errArguments, token.TextInt, maxArguments, maxArguments, t.Len())
	}
	var rng Range
	i := 0
	for bound := range t.Elems() {
		v, has, err := r.bound(bound)
		if err != nil {
			return Type{}, err
		}
		if i == 0 {
			rng.Min, rng.HasMin = v, has
		} else {
			rng.Max, rng.HasMax = v, has
		}
		i++
	}
	return r.a.IntRange(rng), nil
}

func (r *docReader) bound(t phpdoc.Type) (int64, bool, error) {
	if t.Kind() == phpdoc.KindInt {
		v, err := strconv.ParseInt(t.Text(), intBase, intBits)
		if err != nil {
			return 0, false, fmt.Errorf(errLiteral, t.Text(), err)
		}
		return v, true, nil
	}
	switch r.word(t.Text()) {
	case phpdoc.KeywordMin, phpdoc.KeywordMax:
		return 0, false, nil
	}
	return 0, false, fmt.Errorf(errRangeBound, t.Text())
}

func (r *docReader) shape(t phpdoc.Type) (Type, error) {
	word := r.word(t.Base().Text())
	spec := ShapeSpec{Unsealed: t.Unsealed()}
	switch word {
	case token.TextArray, phpdoc.KeywordNonEmptyArray:
	case phpdoc.KeywordList, phpdoc.KeywordNonEmptyList:
		spec.List = true
	case token.TextObject:
	default:
		return Type{}, fmt.Errorf(errShapeBase, t.Base().Text())
	}
	mark := len(r.a.parts)
	defer r.a.drop(mark)
	next := int64(0)
	for e := range t.Elems() {
		if e.Kind() == phpdoc.KindShapeRest {
			if err := r.rest(e, &spec); err != nil {
				return Type{}, err
			}
			continue
		}
		key, err := r.shapeKey(e.Key(), next)
		if err != nil {
			return Type{}, err
		}
		if key.Kind() == KindIntLit {
			next = max(next, key.IntValue()+1)
		}
		value, err := r.read(e.Value())
		if err != nil {
			return Type{}, err
		}
		r.a.parts = append(r.a.parts, r.a.ShapeItem(key, value, e.Optional()))
	}
	spec.Items = r.a.parts[mark:]
	if word == token.TextObject {
		return r.a.ObjectShape(spec.Items, spec.Unsealed), nil
	}
	return r.a.Shape(spec), nil
}

func (r *docReader) shapeKey(key phpdoc.Type, next int64) (Type, error) {
	var text string
	switch key.Kind() {
	case phpdoc.KindNone:
		return r.a.IntLit(next), nil
	case phpdoc.KindInt:
		return r.literal(key)
	case phpdoc.KindString:
		v, ok := lexer.Unquote(key.Text())
		if !ok {
			return Type{}, fmt.Errorf(errLiteral, key.Text(), errNoType)
		}
		text = v
	default:
		text = key.Text()
	}
	return r.a.ArrayKeyLit(text), nil
}

func (r *docReader) rest(e phpdoc.Type, spec *ShapeSpec) error {
	defer r.a.drop(len(r.a.parts))
	args, err := r.all(e)
	if err != nil {
		return err
	}
	switch len(args) {
	case 1:
		spec.RestValue = args[0]
	case maxArguments:
		spec.RestKey, spec.RestValue = args[0], args[1]
	}
	return nil
}

func (r *docReader) callable(t phpdoc.Type) (Type, error) {
	base := t.Base().Text()
	var spec CallableSpec
	switch r.word(base) {
	case token.TextCallable:
	case phpdoc.KeywordPureCallable:
		spec.Pure = true
	case phpdoc.KeywordClosure, phpdoc.KeywordQualifiedClosure:
		spec.Form = Closure
	case phpdoc.KeywordPureClosure:
		spec.Form, spec.Pure = Closure, true
	default:
		return Type{}, fmt.Errorf(errCallableBase, base)
	}
	spec.Signature = true
	mark := len(r.a.parts)
	defer r.a.drop(mark)
	for p := range t.Elems() {
		param, err := r.param(p)
		if err != nil {
			return Type{}, err
		}
		r.a.parts = append(r.a.parts, param)
	}
	spec.Params = r.a.parts[mark:]
	if ret := t.Return(); !ret.IsNil() {
		out, err := r.read(ret)
		if err != nil {
			return Type{}, err
		}
		spec.Return = out
	}
	return r.a.Callable(spec), nil
}

func (r *docReader) param(p phpdoc.Type) (Type, error) {
	spec := ParamSpec{ByRef: p.ByRef(), Variadic: p.Variadic(), Optional: p.Optional()}
	if name := p.Name(); !name.IsNil() {
		spec.Name = strings.TrimPrefix(name.Text(), string(rune(token.CharDollar)))
	}
	if inner := p.Inner(); !inner.IsNil() {
		t, err := r.read(inner)
		if err != nil {
			return Type{}, err
		}
		spec.Type = t
	} else {
		spec.Type = r.a.Mixed(MixedAny)
	}
	return r.a.Param(spec), nil
}

func (r *docReader) conditional(t phpdoc.Type) (Type, error) {
	var out [conditionParts]Type
	subject := t.Subject()
	if subject.Kind() == phpdoc.KindVariable {
		out[conditionSubject] = r.a.ParamRef(strings.TrimPrefix(subject.Text(), string(rune(token.CharDollar))))
	} else {
		s, err := r.read(subject)
		if err != nil {
			return Type{}, err
		}
		out[conditionSubject] = s
	}
	from := [conditionParts]phpdoc.Type{conditionTarget: t.Target(), conditionThen: t.Then(), conditionElse: t.Else()}
	for i := conditionTarget; i < conditionParts; i++ {
		part, err := r.read(from[i])
		if err != nil {
			return Type{}, err
		}
		out[i] = part
	}
	return r.a.Conditional(ConditionalSpec{
		Subject: out[conditionSubject], Target: out[conditionTarget], Then: out[conditionThen], Else: out[conditionElse],
		Negated: t.Negated(),
	}), nil
}

func (r *docReader) constFetch(t phpdoc.Type) (Type, error) {
	name := t.Name().Text()
	class := t.Class()
	if class.IsNil() {
		return r.a.ClassConst(token.TextNone, name), nil
	}
	owner, err := r.read(class)
	if err != nil {
		return Type{}, err
	}
	if owner.Kind() != KindNamed {
		return Type{}, fmt.Errorf(errGenericBase, class.Text())
	}
	if strings.EqualFold(name, token.TextClass) {
		return r.a.ClassStringLit(owner.Class()), nil
	}
	return r.a.ClassConst(owner.Class(), name), nil
}
