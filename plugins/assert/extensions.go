package assert

import (
	"slices"

	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
	"github.com/stubbedev/php-parser-go/plugins/extension"
)

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb}
	return analyzer.Extensions{Specifiers: extension.Specifiers(slices.Concat(r.webmozart().rules(), r.beberlei().rules()))}
}
