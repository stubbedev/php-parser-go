package difftest

import (
	"cmp"
	"slices"

	"github.com/stubbedev/php-parser-go/analyzer"
)

type Lines struct {
	First, Last int
}

type Issue struct {
	Path    string
	Lines   Lines
	Code    analyzer.Code
	Message string
}

type Ratio struct {
	Matched, Total int
}

func (r Ratio) Value() float64 {
	if r.Total == 0 {
		return 1
	}
	return float64(r.Matched) / float64(r.Total)
}

func (r Ratio) add(o Ratio) Ratio { return Ratio{r.Matched + o.Matched, r.Total + o.Total} }

type Result struct {
	precision  map[analyzer.Code]Ratio
	recall     map[string]Ratio
	Unexpected []Issue
	Unmapped   map[string]int
}

func Compare(ours []Issue, theirs []Finding) Result {
	r := Result{precision: map[analyzer.Code]Ratio{}, recall: map[string]Ratio{}, Unmapped: map[string]int{}}
	oursByPath := map[string][]Issue{}
	for _, issue := range ours {
		oursByPath[issue.Path] = append(oursByPath[issue.Path], issue)
	}
	theirsByPath := map[string][]Finding{}
	for _, f := range theirs {
		if _, ok := codesByIdentifier[f.Identifier]; !ok {
			r.Unmapped[f.Identifier]++
			continue
		}
		theirsByPath[f.Path] = append(theirsByPath[f.Path], f)
	}
	paths := make(map[string]bool, len(oursByPath)+len(theirsByPath))
	for path := range oursByPath {
		paths[path] = true
	}
	for path := range theirsByPath {
		paths[path] = true
	}
	for path := range paths {
		issues, findings := oursByPath[path], theirsByPath[path]
		matchOf := match(issues, findings)
		r.unexpected(issues, matchOf)
		r.found(findings, matchOf)
	}
	slices.SortFunc(r.Unexpected, func(a, b Issue) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Lines.First, b.Lines.First), cmp.Compare(a.Code, b.Code))
	})
	return r
}

func (r *Result) unexpected(issues []Issue, matchOf []int) {
	matched := make([]bool, len(issues))
	for _, i := range matchOf {
		if i >= 0 {
			matched[i] = true
		}
	}
	for i, issue := range issues {
		p := r.precision[issue.Code]
		p.Total++
		if matched[i] {
			p.Matched++
		} else {
			r.Unexpected = append(r.Unexpected, issue)
		}
		r.precision[issue.Code] = p
	}
}

func (r *Result) found(findings []Finding, matchOf []int) {
	for j, f := range findings {
		q := r.recall[f.Identifier]
		q.Total++
		if matchOf[j] >= 0 {
			q.Matched++
		}
		r.recall[f.Identifier] = q
	}
}

func compatible(issue Issue, f Finding) bool {
	return issue.Lines.First <= f.Line && f.Line <= issue.Lines.Last && slices.Contains(codesByIdentifier[f.Identifier], issue.Code)
}

func match(issues []Issue, findings []Finding) []int {
	matchOf := make([]int, len(findings))
	for j := range matchOf {
		matchOf[j] = -1
	}
	seen := make([]bool, len(findings))
	var augment func(i int) bool
	augment = func(i int) bool {
		for j, f := range findings {
			if seen[j] || !compatible(issues[i], f) {
				continue
			}
			seen[j] = true
			if matchOf[j] < 0 || augment(matchOf[j]) {
				matchOf[j] = i
				return true
			}
		}
		return false
	}
	for i := range issues {
		clear(seen)
		augment(i)
	}
	return matchOf
}

func (r Result) Metrics() []Metric {
	codes := slices.Clone(mappedCodes)
	for code := range r.precision {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	codes = slices.Compact(codes)
	metrics := make([]Metric, 0, len(codes)+len(mappings)+2)
	var all Ratio
	for _, code := range codes {
		all = all.add(r.precision[code])
		metrics = append(metrics, Metric{Key{Precision, code.String()}, r.precision[code]})
	}
	metrics = append(metrics, Metric{Key{Precision, metricAll}, all})
	all = Ratio{}
	for _, e := range mappings {
		all = all.add(r.recall[e.identifier])
		metrics = append(metrics, Metric{Key{Recall, e.identifier}, r.recall[e.identifier]})
	}
	return append(metrics, Metric{Key{Recall, metricAll}, all})
}
