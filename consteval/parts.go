package consteval

import "slices"

type PartKind uint8

const (
	PartText PartKind = iota
	PartDir
	PartFile
	PartConstant
	PartConstantOrGlobal
	numPartKinds
)

var partKindNames = [numPartKinds]string{
	PartText: "text", PartDir: "dir", PartFile: "file", PartConstant: "constant", PartConstantOrGlobal: "constant or global",
}

func (k PartKind) String() string { return partKindNames[k] }

type Part struct {
	Kind PartKind
	Text string
}

func (v Value) Parts() ([]Part, bool) {
	switch v.kind {
	case Composite:
		return v.parts, true
	case Path:
		return []Part{{PartDir, v.text}}, true
	case ThisFile:
		return []Part{{Kind: PartFile}}, true
	}
	s, ok := v.concatText()
	if !ok {
		return nil, false
	}
	return []Part{{PartText, s}}, true
}

func composite(left, right Value) (Value, bool) {
	l, ok := left.Parts()
	if !ok {
		return Value{}, false
	}
	r, ok := right.Parts()
	if !ok {
		return Value{}, false
	}
	parts := make([]Part, 0, len(l)+len(r))
	for _, p := range slices.Concat(l, r) {
		if last := len(parts) - 1; p.Kind == PartText && last >= 0 && parts[last].Kind == PartText {
			parts[last].Text += p.Text
			continue
		}
		if p.Kind != PartText || p.Text != "" {
			parts = append(parts, p)
		}
	}
	return Value{kind: Composite, parts: parts}, true
}
