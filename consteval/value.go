package consteval

import (
	"path"
	"strconv"
)

type Kind uint8

const (
	Null Kind = iota
	Bool
	Int
	String
	Path
	ThisFile
	Composite
	Array
	numKinds
)

var kindNames = [numKinds]string{Null: "null", Bool: "bool", Int: "int", String: "string", Path: "path", ThisFile: "this file", Composite: "composite", Array: "array"}

func (k Kind) String() string { return kindNames[k] }

type Value struct {
	kind  Kind
	text  string
	num   int64
	items []Item
	parts []Part
}

type Item struct {
	Key   Value
	Value Value
}

func (v Value) Kind() Kind { return v.kind }

func (v Value) Text() (string, bool) { return v.text, v.kind == String }

func (v Value) Path() (string, bool) { return path.Clean(v.text), v.kind == Path }

func (v Value) Int() (int64, bool) { return v.num, v.kind == Int }

func (v Value) Bool() (bool, bool) { return v.num != 0, v.kind == Bool }

func (v Value) Items() []Item { return v.items }

func (v Value) Lookup(key string) (Value, bool) {
	k := arrayKey(stringValue(key))
	for _, item := range v.items {
		if item.Key.key() == k.key() {
			return item.Value, true
		}
	}
	return Value{}, false
}

type itemKey struct {
	kind Kind
	text string
	num  int64
}

func (v Value) key() itemKey { return itemKey{v.kind, v.text, v.num} }

func stringValue(s string) Value { return Value{kind: String, text: s} }

func intValue(n int64) Value { return Value{kind: Int, num: n} }

func boolValue(b bool) Value {
	if b {
		return Value{kind: Bool, num: 1}
	}
	return Value{kind: Bool}
}

func pathValue(p string) Value { return Value{kind: Path, text: p} }

func (v Value) concatText() (string, bool) {
	switch v.kind {
	case Null:
		return "", true
	case Bool:
		if v.num != 0 {
			return trueText, true
		}
		return "", true
	case Int:
		return strconv.FormatInt(v.num, decimal), true
	case String:
		return v.text, true
	}
	return "", false
}

func arrayKey(k Value) Value {
	switch k.kind {
	case Null:
		return stringValue("")
	case Bool:
		return intValue(k.num)
	case String:
		if n, ok := canonicalInt(k.text); ok {
			return intValue(n)
		}
	}
	return k
}

func canonicalInt(s string) (int64, bool) {
	n, err := strconv.ParseInt(s, decimal, 64)
	if err != nil || strconv.FormatInt(n, decimal) != s {
		return 0, false
	}
	return n, true
}
