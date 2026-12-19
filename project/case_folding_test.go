//go:build windows || darwin

package project_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

func TestPathsIgnoreCase(t *testing.T) {
	x, _ := index(t, token.Latest, app, nil)
	user := abs("src/User.php")[0]
	table, ok := x.Table(strings.ToUpper(user))
	if !ok {
		t.Fatalf("no table for %q", strings.ToUpper(user))
	}
	if got := x.IncludedBy(strings.ToLower(abs("lib/inc.php")[0])); !slices.Equal(got, abs("helpers.php")) {
		t.Errorf("included by %q", got)
	}
	n := x.Len()
	x.Set(strings.ToLower(user), table)
	if x.Len() != n || len(x.Classes(`App\User`)) != 1 {
		t.Errorf("setting %q again made %d files and %d declarations of App\\User", strings.ToLower(user), x.Len(), len(x.Classes(`App\User`)))
	}
	x.Remove(strings.ToUpper(abs("lib/two.php")[0]))
	if got := pathOf(x.Class("Dup")); got != "lib/one.php" {
		t.Errorf("Dup in %s after removing lib/two.php", got)
	}
}
