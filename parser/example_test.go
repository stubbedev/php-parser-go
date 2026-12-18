package parser_test

import (
	"fmt"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

func Example() {
	src := `<?php function greet(string $name): string { return "Hi $name"; }`
	file := parser.Parse(src, token.PHP84)
	for _, e := range file.Errors {
		fmt.Println("syntax error:", e.Message, e.Span)
	}
	ast.Walk(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FunctionDecl); ok {
			fmt.Println("function", fn.Name.Text(src))
		}
		return true
	})
	// Output: function greet
}
