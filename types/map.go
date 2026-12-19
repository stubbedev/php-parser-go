package types

type Mapping func(atom Type) (Type, bool)

func (a *Arena) Map(t Type, replace Mapping) Type {
	if t.IsNil() {
		return t
	}
	if !t.IsUnion() {
		if replaced, ok := replace(t); ok {
			return a.Import(replaced)
		}
	}
	if t.IsUnion() {
		mark := len(a.parts)
		changed := t.a != a
		for at := range t.Len() {
			atom := t.At(at)
			sub := a.Map(atom, replace)
			changed = changed || sub.a != atom.a || sub.id != atom.id
			a.parts = append(a.parts, sub)
		}
		out := t
		if changed {
			out = a.Union(a.parts[mark:]...)
		}
		a.drop(mark)
		return out
	}
	src := *t.n()
	n := src
	f := layouts[n.kind]
	changed := t.a != a
	for _, field := range [...]struct {
		has fields
		at  *uint32
	}{{typeA, &n.a}, {typeB, &n.b}, {typeE, &n.e}} {
		if !f.has(field.has) || *field.at == 0 {
			continue
		}
		child := t.child(*field.at)
		sub := a.Map(child, replace)
		changed = changed || sub.a != child.a || sub.id != child.id
		*field.at = uint32(sub.id)
	}
	if !f.has(listCD) {
		if !changed {
			return t
		}
		return a.rebuilt(t, n)
	}
	mark := len(a.parts)
	for at := range t.Len() {
		child := t.At(at)
		sub := a.Map(child, replace)
		changed = changed || sub.a != child.a || sub.id != child.id
		a.parts = append(a.parts, sub)
	}
	out := t
	if changed {
		if f.has(textAB) {
			n.a, n.b = a.intern(t.text())
		}
		if f.has(textCD) {
			n.c, n.d = a.intern(t.second())
		}
		out = a.withList(n, a.parts[mark:])
	}
	a.drop(mark)
	return out
}

func (a *Arena) drop(mark int) { a.parts = a.parts[:mark] }

func (a *Arena) rebuilt(from Type, n node) Type {
	f := layouts[n.kind]
	if f.has(textAB) {
		n.a, n.b = a.intern(from.text())
	}
	if f.has(textCD) {
		n.c, n.d = a.intern(from.second())
	}
	return a.add(n)
}
