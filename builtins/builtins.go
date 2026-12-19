package builtins

import (
	_ "embed"
	"fmt"
	"slices"
	"sync"

	"github.com/stubbedev/php-parser-go/symbols"
	"github.com/stubbedev/php-parser-go/token"
)

//go:generate go run ./gen

const Path = "php://builtins.php"

//go:embed stubs.php
var Source string

var Table = sync.OnceValue(func() *symbols.Table {
	t, err := symbols.Parse(Source, token.Latest)
	if err != nil {
		panic(fmt.Sprintf("parsing the embedded %s: %v", Path, err))
	}
	return t
})

func Extensions() []string { return slices.Clone(extensions) }
