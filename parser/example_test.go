package parser_test

import (
	"fmt"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	exampleSource      = `<?php function greet(string $name): string { return "Hi $name"; }`
	exampleSyntaxError = "syntax error:"
	exampleFunction    = token.TextFunction
)

func Example() {
	src := exampleSource
	file, err := parser.Parse(src, token.PHP84)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	for _, e := range file.Errors {
		fmt.Println(exampleSyntaxError, e.Message, e.Span)
	}
	ast.Walk(file.Program(), func(n ast.Node) bool {
		if fn, ok := ast.As[ast.FunctionDecl](n); ok {
			fmt.Println(exampleFunction, fn.Name().Span().Text(src))
		}
		return true
	})
	// Output: function greet
}
