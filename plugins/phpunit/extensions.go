package phpunit

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
	"github.com/stubbedev/php-parser-go/types"
)

type resolver struct {
	cb    *codex.Codebase
	parts []types.Type
}

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb}
	return analyzer.Extensions{ReturnTypes: extension.ReturnTypes(r.mockReturns()), Specifiers: extension.Specifiers(r.assertRules())}
}
