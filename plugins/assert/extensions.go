package assert

import (
	"github.com/stubbedev/php-parser-go/analyzer"
	"github.com/stubbedev/php-parser-go/codex"
)

func Extensions(cb *codex.Codebase) analyzer.Extensions {
	r := &resolver{cb: cb}
	var out analyzer.Extensions
	for _, l := range []library{r.webmozart(), r.beberlei()} {
		for _, rule := range l.rules() {
			out.Specifiers = append(out.Specifiers, rule)
		}
	}
	return out
}
