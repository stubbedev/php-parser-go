package consteval

import (
	"slices"

	"github.com/stubbedev/php-parser-go/token"
)

type PartKind uint8

const (
	PartText PartKind = iota
	PartDir
	PartFile
	PartConstant
	PartConstantOrGlobal
	numPartKinds
)

const (
	textPartName             = "text"
	dirPartName              = "dir"
	filePartName             = "file"
	constantPartName         = "constant"
	constantOrGlobalPartName = constantPartName + " or global"
)

var partKindNames = [numPartKinds]string{
	PartText: textPartName, PartDir: dirPartName, PartFile: filePartName, PartConstant: constantPartName, PartConstantOrGlobal: constantOrGlobalPartName,
}

func (k PartKind) String() string { return partKindNames[k] }

type Part struct {
	Kind PartKind
	Text string
}

func (v Value) Parts() ([]Part, bool) {
	if v.kind == Composite {
		return v.parts, true
	}
	return v.AppendParts(nil)
}

func (v Value) AppendParts(dst []Part) ([]Part, bool) {
	switch v.kind {
	case Composite:
		return append(dst, v.parts...), true
	case Path:
		return append(dst, Part{PartDir, v.text}), true
	case ThisFile:
		return append(dst, Part{Kind: PartFile}), true
	}
	s, ok := v.concatText()
	if !ok {
		return dst, false
	}
	return append(dst, Part{PartText, s}), true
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
		if p.Kind != PartText || p.Text != token.TextNone {
			parts = append(parts, p)
		}
	}
	return Value{kind: Composite, parts: parts}, true
}
