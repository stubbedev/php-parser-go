package phpref

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/stubbedev/php-parser-go/token"
)

const (
	Skipped          = "skip"
	nikicMinVersion  = token.PHP84
	containerCommand = "docker"
	nikicPrologue    = `    static $parser;
    if (!$parser) {
        if (!@include $argv[1]) { echo $path, "\t` + Skipped + `\n"; continue; }
        $parser = (new PhpParser\ParserFactory)->createForVersion(PhpParser\PhpVersion::fromString($argv[2]));
    }
    try { $stmts = $parser->parse($source); } catch (PhpParser\Error $e) { echo $path, "\t` + Skipped + `\n"; continue; }
    $lines = [];
`
	nikicEpilogue = `
    sort($lines);
    echo $path, "\t", base64_encode(implode("\n", $lines)), "\n";`
	msgNoLocalPHP    = "needs a local PHP %s or later to load the corpus"
	msgDecoding      = "decoding the result for %s: %v"
	lineSeparator    = "\n"
	spanFormat       = "%d-%d"
	nikicOnly        = "  nikic only: "
	oursOnly         = "  ours only:  "
	excerptSeparator = "  "
	shownPerSide     = 3
	excerptLength    = 70
	excerptEllipsis  = "…"
	excerptFormat    = "%q"
)

func NikicPHP(t testing.TB) PHP {
	t.Helper()
	return LocalPHP(t, nikicMinVersion)
}

func LocalPHP(t testing.TB, minimum token.Version) PHP {
	t.Helper()
	var found *PHP
	for _, ref := range Versions(t) {
		if ref.Version >= minimum && !strings.Contains(ref.Command[0], containerCommand) {
			found = &ref
		}
	}
	if found == nil {
		t.Skipf(msgNoLocalPHP, minimum)
	}
	return *found
}

func (php PHP) RunNikic(t testing.TB, visit string, sources map[string]string, version token.Version) map[string]string {
	t.Helper()
	results := php.Run(t, nikicPrologue+visit+nikicEpilogue, sources, Autoload(), version.String())
	for path, encoded := range results {
		if encoded == Skipped {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			t.Fatalf(msgDecoding, path, err)
		}
		results[path] = string(data)
	}
	return results
}

func NikicMisreads(src string, version token.Version) bool {
	return !token.Attribute.In(version) && strings.Contains(src, token.TextAttribute)
}

func LineDiff(src, got, want string) string {
	g, w := strings.Split(got, lineSeparator), strings.Split(want, lineSeparator)
	gs, ws := map[string]bool{}, map[string]bool{}
	for _, l := range g {
		gs[l] = true
	}
	for _, l := range w {
		ws[l] = true
	}
	var out []string
	for _, l := range w {
		if !gs[l] && len(out) < shownPerSide {
			out = append(out, nikicOnly+l+excerptSeparator+excerpt(src, l))
		}
	}
	for _, l := range g {
		if !ws[l] && len(out) < 2*shownPerSide {
			out = append(out, oursOnly+l+excerptSeparator+excerpt(src, l))
		}
	}
	return strings.Join(out, lineSeparator)
}

func excerpt(src, line string) string {
	var start, end int
	if _, err := fmt.Sscanf(line, spanFormat, &start, &end); err != nil || end > len(src) || start > end {
		return token.TextNone
	}
	text := src[start:end]
	if len(text) > excerptLength {
		text = text[:excerptLength] + excerptEllipsis
	}
	return fmt.Sprintf(excerptFormat, text)
}
