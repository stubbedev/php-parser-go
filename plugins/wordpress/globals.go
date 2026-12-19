package wordpress

import (
	"fmt"
	"strings"
	"sync"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/plugins/wordpress/internal/stubfile"
	"github.com/stubbedev/php-parser-go/token"
	"github.com/stubbedev/php-parser-go/types"
)

type globalTypes struct {
	arena  *types.Arena
	byName map[string]types.Type
}

var globals = sync.OnceValue(func() globalTypes {
	src := mustEmbedded(stubfile.Globals)
	g := globalTypes{arena: types.NewArena(), byName: map[string]types.Type{}}
	var doc phpdoc.Doc
	doc.Parse(src, ast.Span{Start: uint32(strings.Index(src, token.TextDocCommentStart)), End: uint32(len(src))})
	for tag := range doc.TagsOf(phpdoc.TagVar) {
		t, err := g.arena.FromDoc(tag.Type, globalScope{})
		if err != nil {
			panic(fmt.Errorf(errGlobal, tag.Variable.Text(src), err))
		}
		g.byName[strings.TrimPrefix(tag.Variable.Text(src), token.TextVariablePrefix)] = t
	}
	g.arena.Freeze()
	return g
})

func Global(dst *types.Arena, name string) (types.Type, bool) {
	t, ok := globals().byName[name]
	if !ok {
		return types.Type{}, false
	}
	return dst.Import(t), true
}
