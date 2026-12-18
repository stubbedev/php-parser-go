package parser

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/ast"
	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/token"
)

const shapeScript = `    $span = fn($n) => $n === null ? '_' : $n->getStartFilePos() . '-' . ($n->getEndFilePos() + 1);
    $visitor = new class($lines, $span) extends PhpParser\NodeVisitorAbstract {
        public function __construct(private array &$lines, private $span) {}
        public function enterNode(PhpParser\Node $n) {
            $s = $this->span;
            $op = null; $kids = [];
            if ($n instanceof PhpParser\Node\Expr\BinaryOp) { $op = $n->getOperatorSigil(); $kids = [$n->left, $n->right]; }
            elseif ($n instanceof PhpParser\Node\Expr\AssignRef) { $op = '=&'; $kids = [$n->var, $n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\Assign) { $op = '='; $kids = [$n->var, $n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\AssignOp) { $op = (new ReflectionClass($n))->getShortName(); $kids = [$n->var, $n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\Ternary) { $op = '?:'; $kids = [$n->cond, $n->if, $n->else]; }
            elseif ($n instanceof PhpParser\Node\Expr\BooleanNot) { $op = '!'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\UnaryMinus) { $op = 'u-'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\UnaryPlus) { $op = 'u+'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\BitwiseNot) { $op = '~'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\ErrorSuppress) { $op = '@'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\PreInc) { $op = '++x'; $kids = [$n->var]; }
            elseif ($n instanceof PhpParser\Node\Expr\PreDec) { $op = '--x'; $kids = [$n->var]; }
            elseif ($n instanceof PhpParser\Node\Expr\PostInc) { $op = 'x++'; $kids = [$n->var]; }
            elseif ($n instanceof PhpParser\Node\Expr\PostDec) { $op = 'x--'; $kids = [$n->var]; }
            elseif ($n instanceof PhpParser\Node\Expr\Cast) { $op = 'cast'; $kids = [$n->expr]; }
            elseif ($n instanceof PhpParser\Node\Expr\Instanceof_) { $op = 'instanceof'; $kids = [$n->expr, $n->class]; }
            if ($op !== null) { $this->lines[] = $s($n) . ' ' . $op . ' ' . implode(' ', array_map($s, $kids)); }
            return null;
        }
    };
    $t = new PhpParser\NodeTraverser($visitor);
    $t->traverse($stmts);`

var assignOpNames = map[token.Kind]string{
	token.PlusEqual: "Plus", token.MinusEqual: "Minus", token.MulEqual: "Mul", token.DivEqual: "Div",
	token.ConcatEqual: "Concat", token.ModEqual: "Mod", token.AndEqual: "BitwiseAnd", token.OrEqual: "BitwiseOr",
	token.XorEqual: "BitwiseXor", token.ShiftLeftEqual: "ShiftLeft", token.ShiftRightEqual: "ShiftRight",
	token.CoalesceEqual: "Coalesce", token.PowEqual: "Pow",
}

var unaryNames = map[token.Kind]string{
	token.Bang: "!", token.Minus: "u-", token.Plus: "u+", token.Tilde: "~", token.At: "@", token.Increment: "++x", token.Decrement: "--x",
}

func spanOf(n ast.Expr) string {
	if n.IsNil() {
		return "_"
	}
	b := n.Span()
	return fmt.Sprintf("%d-%d", b.Start, b.End)
}

func shapes(file *ast.File) string {
	var lines []string
	add := func(n ast.Expr, op string, kids ...ast.Expr) {
		parts := []string{spanOf(n), op}
		for _, k := range kids {
			parts = append(parts, spanOf(k))
		}
		lines = append(lines, strings.Join(parts, " "))
	}
	ast.Walk(file.Program(), func(n ast.Node) bool {
		if b, ok := ast.As[ast.Binary](n); ok {
			op := b.Op().Text()
			if isAmpersand(b.Op()) {
				op = "&"
			}
			add(b.Expr(), op, b.Left(), b.Right())
		}
		if a, ok := ast.As[ast.Assign](n); ok {
			switch {
			case a.ByRef():
				add(a.Expr(), "=&", a.Target(), a.Value())
			case a.Op() == token.Equals:
				add(a.Expr(), "=", a.Target(), a.Value())
			default:
				add(a.Expr(), assignOpNames[a.Op()], a.Target(), a.Value())
			}
		}
		if t, ok := ast.As[ast.Ternary](n); ok {
			add(t.Expr(), "?:", t.Cond(), t.Then(), t.Else())
		}
		if u, ok := ast.As[ast.Unary](n); ok {
			add(u.Expr(), unaryNames[u.Op()], u.Operand())
		}
		if p, ok := ast.As[ast.Postfix](n); ok {
			op := "x++"
			if p.Op() == token.Decrement {
				op = "x--"
			}
			add(p.Expr(), op, p.Operand())
		}
		if c, ok := ast.As[ast.Cast](n); ok {
			add(c.Expr(), "cast", c.Operand())
		}
		if i, ok := ast.As[ast.InstanceOf](n); ok {
			add(i.Expr(), "instanceof", i.Operand(), i.Class())
		}
		return true
	})
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

func TestOperatorTreesMatchPHPParser(t *testing.T) {
	t.Parallel()
	php := phpref.NikicPHP(t)
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	for i, src := range programs {
		sources["program "+strconv.Itoa(i)] = src
	}
	for version := token.PHP74; version <= token.Latest; version++ {
		t.Run(version.String(), func(t *testing.T) {
			t.Parallel()
			compareShapes(t, php, version, sources)
		})
	}
}

func compareShapes(t *testing.T, php phpref.PHP, version token.Version, sources map[string]string) {
	want := php.RunNikic(t, shapeScript, sources, version)
	compared, mismatched := 0, 0
	for path, src := range sources {
		expected := want[path]
		file := mustParse(t, src, version)
		if expected == phpref.Skipped || len(file.Errors) > 0 || phpref.NikicMisreads(src, version) {
			continue
		}
		compared++
		if got := shapes(file); got != expected {
			mismatched++
			if mismatched <= 5 {
				t.Errorf("%s:\n%s", path, phpref.LineDiff(src, got, expected))
			}
		}
	}
	if compared < 100 {
		t.Skip("nikic/php-parser isn't installed in the corpus")
	}
	if mismatched > 0 {
		t.Errorf("%d of %d files have operator trees that differ from nikic/php-parser on PHP %s", mismatched, compared, version)
	}
}
