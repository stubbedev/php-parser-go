package cursor_test

import (
	"testing"

	"github.com/stubbedev/php-parser-go/cursor"
	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	arrayKeyArgCases  = "array_key_args.txt"
	arrayKeyArgMethod = "add"
	errArrayKeyArgOK  = "%s: ok = %v"
	errArrayKeyArg    = "%s: got %+v"
)

func TestArrayKeyArgAt(t *testing.T) {
	for _, c := range casefile.Fixed(t, arrayKeyArgCases, 5) {
		code, wantOK, index, partial, value := c[0], casefile.Bool(t, c[1]), casefile.Int(t, c[2]), c[3], named(t, argValueField, argValues, c[4])
		tree, src, off := cursorTree(t, code)
		arg, ok := cursor.ArrayKeyArgAt(tree, src, off)
		if ok != wantOK {
			t.Errorf(errArrayKeyArgOK, code, ok)
			continue
		}
		if ok && (arg.Index != index || arg.Partial != partial || arg.Value != value || !arg.ArrayKey || arg.Method != arrayKeyArgMethod) {
			t.Errorf(errArrayKeyArg, code, arg)
		}
	}
}
