package names_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/phpref"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const (
	resolveScript = `    $visitor = new class($lines) extends PhpParser\NodeVisitorAbstract {
        public function __construct(private array &$lines) {}
        private function add($n, $name, $mark) {
            $this->lines[] = $n->getStartFilePos() . '-' . ($n->getEndFilePos() + 1) . ' ' . $name . $mark;
        }
        public function enterNode(PhpParser\Node $n) {
            if ($n instanceof PhpParser\Node\Name) {
                if ($n->isUnqualified() && in_array($n->toLowerString(), ['self', 'parent', 'static', 'true', 'false', 'null'], true)) { return null; }
                if ($r = $n->getAttribute('resolvedName')) { $this->add($n, $r->toString(), ''); }
                elseif ($r = $n->getAttribute('namespacedName')) { $this->add($n, $r->toString(), '?'); }
            }
            if (($n instanceof PhpParser\Node\Stmt\ClassLike || $n instanceof PhpParser\Node\Stmt\Function_ || $n instanceof PhpParser\Node\Const_) && isset($n->namespacedName)) {
                $this->add($n->name, $n->namespacedName->toString(), '');
            }
            return null;
        }
    };
    $t = new PhpParser\NodeTraverser(new PhpParser\NodeVisitor\NameResolver(null, ['replaceNodes' => false]), $visitor);
    $t->traverse($stmts);`
	fallbackMark    = "?"
	minComparedFile = 100
	maxShownDiffs   = 5
	lineSeparator   = "\n"
	lineFormat      = "%d-%d %s"
	errMismatch     = "%s on PHP %s:\n%s"
	skipNoNikic     = "nikic/php-parser isn't installed in the corpus"
	errMismatches   = "%d of %d files resolve names differently from nikic/php-parser on PHP %s"
)

func resolvedLines(src string, version token.Version) (string, bool) {
	tree, err := parser.Parse(src, version)
	if err != nil || len(tree.Errors) > 0 {
		return token.TextNone, false
	}
	defer tree.Close()
	var lines []string
	for id, r := range names.Resolve(tree, src).All() {
		if r.Role == names.Import {
			continue
		}
		span := tree.Node(id).Span()
		line := fmt.Sprintf(lineFormat, span.Start, span.End, r.Name)
		if r.Fallback {
			line += fallbackMark
		}
		lines = append(lines, line)
	}
	sort.Strings(lines)
	return strings.Join(lines, lineSeparator), true
}

func TestResolvedNamesMatchPHPParser(t *testing.T) {
	php := phpref.NikicPHP(t)
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	for _, version := range []token.Version{token.PHP74, token.Latest} {
		want := php.RunNikic(t, resolveScript, sources, version)
		compared, mismatched := 0, 0
		for path, src := range sources {
			if want[path] == phpref.Skipped || phpref.NikicMisreads(src, version) {
				continue
			}
			got, ok := resolvedLines(src, version)
			if !ok {
				continue
			}
			compared++
			if got != want[path] {
				mismatched++
				if mismatched <= maxShownDiffs {
					t.Errorf(errMismatch, path, version, phpref.LineDiff(src, got, want[path]))
				}
			}
		}
		if compared < minComparedFile {
			t.Skip(skipNoNikic)
		}
		if mismatched > 0 {
			t.Errorf(errMismatches, mismatched, compared, version)
		}
	}
}
