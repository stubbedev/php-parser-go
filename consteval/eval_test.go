package consteval_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/consteval"
	"github.com/stubbedev/php-parser-go/internal/treetest"
	"github.com/stubbedev/php-parser-go/names"
	"github.com/stubbedev/php-parser-go/parser"
	"github.com/stubbedev/php-parser-go/token"
)

const unknown = "unknown"

func show(v consteval.Value) string {
	switch v.Kind() {
	case consteval.String:
		s, _ := v.Text()
		return fmt.Sprintf("%q", s)
	case consteval.Path:
		p, _ := v.Path()
		return "path " + p
	case consteval.Int:
		n, _ := v.Int()
		return strconv.FormatInt(n, 10)
	case consteval.Bool:
		b, _ := v.Bool()
		return strconv.FormatBool(b)
	case consteval.Composite:
		parts, _ := v.Parts()
		out := make([]string, len(parts))
		for i, p := range parts {
			out[i] = fmt.Sprintf("%s %q", p.Kind, p.Text)
		}
		return "parts " + strings.Join(out, ", ")
	case consteval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			parts = append(parts, show(item.Key)+" => "+show(item.Value))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return v.Kind().String()
}

func returned(t *testing.T, src string) string {
	t.Helper()
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Returned(tree, src, names.Resolve(tree, src))
	if !ok {
		return unknown
	}
	return show(v)
}

func TestReturned(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`return 'a' . "b\n";`, `"ab\n"`},
		{`return __DIR__ . '/x.php';`, "path x.php"},
		{`return dirname(__DIR__) . '/vendor/autoload.php';`, "path ../vendor/autoload.php"},
		{`return \dirname(__DIR__, 2);`, "path ../.."},
		{`return dirname(__FILE__) . '/a.php';`, "path a.php"},
		{`return dirname(__FILE__, 2);`, "path .."},
		{`return __DIR__ . DIRECTORY_SEPARATOR . 'a';`, "path a"},
		{`return __DIR__ . '/lib' . '.php';`, "path lib.php"},
		{`return __DIR__ . '/a/../b/./c.php';`, "path b/c.php"},
		{`return __DIR__ . '/' . 'a.php';`, "path a.php"},
		{`return dirname(__DIR__) . '/sub/' . 'a.php';`, "path ../sub/a.php"},
		{`return dirname(__DIR__ . '/a/');`, "path ."},
		{`return __DIR__ . 'a';`, `parts dir ".", text "a"`},
		{`return dirname(__DIR__) . 'a';`, `parts dir "..", text "a"`},
		{`return 'x' . __DIR__;`, `parts text "x", dir "."`},
		{`return __FILE__ . '.bak';`, `parts file "", text ".bak"`},
		{`return ABSPATH . WPINC . '/load.php';`, `parts constant "ABSPATH", constant "WPINC", text "/load.php"`},
		{`return __DIR__ . '/' . ROOT . 1;`, `parts dir "./", constant "ROOT", text "1"`},
		{`namespace N; return X . '/a';`, `parts constant or global "N\\X", text "/a"`},
		{`namespace N; return \Y\X;`, `parts constant "Y\\X"`},
		{`return dirname(ABSPATH);`, unknown},
		{`return [ABSPATH => 1];`, unknown},
		{`return dirname(__DIR__, 0);`, unknown},
		{`return dirname(path: __DIR__);`, unknown},
		{`return dirname('/a/b/');`, `"/a"`},
		{`return dirname('a');`, `"."`},
		{`return dirname('/');`, `"/"`},
		{`return dirname('');`, `""`},
		{`return dirname('/a/b/c', 2);`, `"/a"`},
		{`namespace N; return \Foo\Bar::class;`, `"Foo\\Bar"`},
		{`namespace N; use A\B; return B::class;`, `"A\\B"`},
		{`namespace N; return Bar::class;`, `"N\\Bar"`},
		{`return static::class;`, unknown},
		{`namespace N\M; return __NAMESPACE__ . '\X';`, `"N\\M\\X"`},
		{`namespace N { return __NAMESPACE__; }`, `"N"`},
		{`return 0x1F;`, "31"},
		{`return 1_000;`, "1000"},
		{`return 017;`, "15"},
		{`return 0x1F + 1;`, unknown},
		{`return true;`, "true"},
		{`return \FALSE;`, "false"},
		{`return null;`, "null"},
		{`return 'a' . 1 . true . false . null;`, `"a11"`},
		{`return PHP_EOL;`, `parts constant "PHP_EOL"`},
		{`return f();`, unknown},
		{
			`return ['a' => 1, 'b', 5 => 'c', 'd', '7' => 'e', 'a' => 2, '07' => 'f', true => 'g', null => 'h'];`,
			`["a" => 2, 0 => "b", 5 => "c", 6 => "d", 7 => "e", "07" => "f", 1 => "g", "" => "h"]`,
		},
		{`return array(array());`, `[0 => []]`},
		{`return [...$x];`, unknown},
		{`return [&$x];`, unknown},
		{`return [[] => 1];`, unknown},
		{`$a = __DIR__; $b = dirname($a); return $b . '/x';`, "path ../x"},
		{`$a = 'x'; echo 'hi'; return $a;`, `"x"`},
		{`$a = 'x'; if (true) { $a = 'y'; } return $a;`, unknown},
		{`$a = 'x'; require 'f.php'; return $a;`, unknown},
		{`$a = 'x'; extract([]); return $a;`, unknown},
		{`$a = 'x'; $$b = 1; return $a;`, unknown},
		{`$a = 'x'; $a .= 'y'; return $a;`, unknown},
		{`$a = f(); return $a;`, unknown},
		{`return $undefined;`, unknown},
		{`return;`, unknown},
		{`$vendorDir = dirname(__DIR__);
$baseDir = dirname($vendorDir);
return array(
    'A\\' => array($vendorDir . '/a/src'),
    'B\\' => array($baseDir . '/app'),
);`, `["A\\" => [0 => path ../a/src], "B\\" => [0 => path ../../app]]`},
	} {
		if got := returned(t, "<?php "+c.src); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.src, got, c.want)
		}
	}
}

func TestLookup(t *testing.T) {
	const src = `<?php return ['a' => 'x', 3 => 'y'];`
	tree, err := parser.Parse(src, token.Latest)
	tree = treetest.Keep(t, tree, err)
	v, ok := consteval.Returned(tree, src, names.Resolve(tree, src))
	if !ok {
		t.Fatal("not evaluated")
	}
	for _, c := range []struct{ key, want string }{{"a", `"x"`}, {"3", `"y"`}, {"b", unknown}} {
		got := unknown
		if item, ok := v.Lookup(c.key); ok {
			got = show(item)
		}
		if got != c.want {
			t.Errorf("Lookup(%q) = %s, want %s", c.key, got, c.want)
		}
	}
}
