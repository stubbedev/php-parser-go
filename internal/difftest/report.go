package difftest

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

type Finding struct {
	Path       string
	Line       int
	Identifier string
	Message    string
}

type report struct {
	Files map[string]struct {
		Messages []struct {
			Message    string `json:"message"`
			Line       int    `json:"line"`
			Identifier string `json:"identifier"`
		} `json:"messages"`
	} `json:"files"`
	Errors []string `json:"errors"`
}

const (
	traitContext   = " (in context of "
	errorSeparator = "; "
	errDecode      = "decoding the PHPStan report: %w"
	errGeneral     = "the PHPStan report has errors outside files: %s"
)

func ParseReport(r io.Reader) ([]Finding, error) {
	var rep report
	if err := json.NewDecoder(r).Decode(&rep); err != nil {
		return nil, fmt.Errorf(errDecode, err)
	}
	if len(rep.Errors) > 0 {
		return nil, fmt.Errorf(errGeneral, strings.Join(rep.Errors, errorSeparator))
	}
	var findings []Finding
	for file, f := range rep.Files {
		path, _, _ := strings.Cut(file, traitContext)
		for _, m := range f.Messages {
			findings = append(findings, Finding{Path: path, Line: m.Line, Identifier: m.Identifier, Message: m.Message})
		}
	}
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Identifier, b.Identifier), cmp.Compare(a.Message, b.Message))
	})
	return slices.Compact(findings), nil
}
