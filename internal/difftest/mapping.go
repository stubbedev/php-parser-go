package difftest

import (
	"slices"

	"github.com/stubbedev/php-parser-go/analyzer"
)

var identifiers, codesByIdentifier, mappedCodes = func() ([]string, map[string][]analyzer.Code, []analyzer.Code) {
	var ids []string
	byID := map[string][]analyzer.Code{}
	var codes []analyzer.Code
	for id, cs := range analyzer.PHPStanIdentifiers() {
		ids = append(ids, id)
		byID[id] = cs
		codes = append(codes, cs...)
	}
	slices.Sort(codes)
	return ids, byID, slices.Compact(codes)
}()
