package types

import "slices"

func (a *Arena) Generalize(t Type) Type { return a.Map(t, a.generalized) }

func (a *Arena) generalized(atom Type) (Type, bool) {
	switch atom.Kind() {
	case KindIntLit:
		return a.Int(), true
	case KindFloatLit:
		return a.Float(), true
	case KindStringLit:
		return a.String(0), true
	case KindTrue, KindFalse:
		return a.Bool(), true
	case KindShape:
		key, value := a.shapeParams(atom)
		s := size(atom.NonEmpty())
		if atom.IsList() {
			return a.List(a.Generalize(value), s), true
		}
		return a.Array(a.Generalize(key), a.Generalize(value), s), true
	}
	return Type{}, false
}

func (a *Arena) Concat(l, r Type) Type {
	if x, ok := l.StringValue(); ok {
		if y, ok := r.StringValue(); ok {
			n := node{kind: KindStringLit}
			n.a, n.b = a.internJoined(x, y)
			return a.add(n)
		}
	}
	if Truthiness(l) == AlwaysTruthy || Truthiness(r) == AlwaysTruthy {
		return a.String(NonEmpty)
	}
	return a.String(0)
}

func (a *Arena) Evaluate(t Type) Type { return a.Map(t, a.evaluated) }

func (a *Arena) evaluated(atom Type) (Type, bool) {
	if atom.Kind() != KindOperator {
		return Type{}, false
	}
	mark := len(a.parts)
	defer a.drop(mark)
	for arg := range atom.Elems() {
		t := a.Evaluate(arg)
		a.parts = append(a.parts, t)
	}
	args := a.parts[mark:]
	if t, ok := a.operate(atom.Operator(), args); ok {
		return t, true
	}
	return a.Operator(atom.Operator(), args...), true
}

func (a *Arena) operate(op Operator, args []Type) (Type, bool) {
	switch {
	case (op == KeyOf || op == ValueOf) && len(args) == 1:
		return a.project(op, args[0])
	case op == IntMask:
		return a.intMask(args)
	case op == IntMaskOf && len(args) == 1:
		return a.intMask(args)
	case op == OffsetOf && len(args) == offsetArgs:
		return a.offset(args[0], args[1])
	}
	return Type{}, false
}

const offsetArgs = 2

func (a *Arena) project(op Operator, of Type) (Type, bool) {
	mark := len(a.parts)
	defer a.drop(mark)
	for at := range of.NumAtoms() {
		atom := of.Atom(at)
		if !arrayKinds.has(atom.Kind()) {
			return Type{}, false
		}
		key, value := a.arrayParams(atom)
		if op == KeyOf {
			a.parts = append(a.parts, key)
		} else {
			a.parts = append(a.parts, value)
		}
	}
	return a.Union(a.parts[mark:]...), len(a.parts) > mark
}

func (a *Arena) intMask(args []Type) (Type, bool) {
	var masks [maxLiterals + 1]int64
	n, all := 1, int64(0)
	for _, arg := range args {
		for at := range arg.NumAtoms() {
			bit := arg.Atom(at)
			if bit.Kind() != KindIntLit || bit.IntValue() < 0 {
				return Type{}, false
			}
			v := bit.IntValue()
			all |= v
			for i := range n {
				if m := masks[i] | v; n < len(masks) && !slices.Contains(masks[:n], m) {
					masks[n] = m
					n++
				}
			}
		}
	}
	if n == len(masks) {
		return a.IntRange(Range{Min: 0, HasMin: true, Max: all, HasMax: true}), true
	}
	mark := len(a.parts)
	defer a.drop(mark)
	for _, m := range masks[:n] {
		a.parts = append(a.parts, a.IntLit(m))
	}
	return a.Union(a.parts[mark:]...), true
}

func (a *Arena) offset(container, key Type) (Type, bool) {
	mark := len(a.parts)
	defer a.drop(mark)
	for at := range container.NumAtoms() {
		atom := container.Atom(at)
		for j := range key.NumAtoms() {
			k := key.Atom(j)
			t, ok := a.offsetAtom(atom, k)
			if !ok {
				return Type{}, false
			}
			a.parts = append(a.parts, t)
		}
	}
	return a.Union(a.parts[mark:]...), len(a.parts) > mark
}

func (a *Arena) offsetAtom(container, key Type) (Type, bool) {
	switch container.Kind() {
	case KindArray, KindList:
		return container.Value(), true
	case KindShape:
		k := a.CastKey(key)
		if k.Kind() != KindIntLit && k.Kind() != KindStringLit {
			return Type{}, false
		}
		if item, ok := findItem(container, k); ok {
			return item.Value(), true
		}
		_, rest := a.restParams(container)
		return rest, !rest.IsNil()
	}
	return Type{}, false
}
