package phpdoc_test

import (
	"fmt"
	"strings"

	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/phpdoc"
	"github.com/stubbedev/php-parser-go/token"
)

const resolvesTo = "is"

func Example() {
	const src = `<?php
namespace App;
use Illuminate\Support\Collection;
/**
 * Loads the users.
 *
 * @template T of Model
 * @param class-string<T> $model
 * @return Collection<int, T>
 */
function load(string $model) {}
`
	file, err := parser.Parse(src, token.Latest)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	table := names.Resolve(file, src)
	for comment := range file.Docs() {
		var doc phpdoc.Doc
		doc.Parse(src, comment.Doc)
		fmt.Println(doc.Prose(doc.Summary))
		templates := map[string]bool{}
		for tag := range doc.TagsOf(phpdoc.TagTemplate) {
			templates[tag.Ident.Text(src)] = true
		}
		for _, tag := range doc.Tags {
			line := []string{string(rune(token.CharAt)) + tag.Kind.String()}
			for _, field := range []string{tag.Ident.Text(src), tag.Type.String(), tag.Variable.Text(src)} {
				if field != token.TextNone {
					line = append(line, field)
				}
			}
			fmt.Println(strings.Join(line, string(rune(token.CharSpace))))
		}
		for name := range doc.Names() {
			if !templates[name.Text()] {
				fmt.Println(name.Text(), resolvesTo, table.Class(name.Text(), name.Span().Start))
			}
		}
	}
	// Output:
	// Loads the users.
	// @template T
	// @param class-string<T> $model
	// @return Collection<int, T>
	// Model is App\Model
	// Collection is Illuminate\Support\Collection
}
