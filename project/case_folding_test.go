//go:build windows || darwin

package project_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	errNoTable     = "no table for %q"
	errIncludedBy  = "included by %q"
	errSetAgain    = "setting %q again made %d files and %d declarations of App\\User"
	errAfterRemove = "Dup in %s after removing lib/two.php"
)

func TestPathsIgnoreCase(t *testing.T) {
	x, _ := index(t, token.Latest, appDir, nil)
	user := abs(userFile)[0]
	table, ok := x.Table(strings.ToUpper(user))
	if !ok {
		t.Fatalf(errNoTable, strings.ToUpper(user))
	}
	if got := x.IncludedBy(strings.ToLower(abs(incFile)[0])); !slices.Equal(got, abs(helpersFile)) {
		t.Errorf(errIncludedBy, got)
	}
	n := x.Len()
	x.Set(strings.ToLower(user), table)
	if x.Len() != n || len(x.Classes(userClass)) != 1 {
		t.Errorf(errSetAgain, strings.ToLower(user), x.Len(), len(x.Classes(userClass)))
	}
	x.Remove(strings.ToUpper(abs(twoFile)[0]))
	if got := pathOf(class(x, dupClass)); got != oneFile {
		t.Errorf(errAfterRemove, got)
	}
}
