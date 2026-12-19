package difftest

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Kind uint8

const (
	Precision Kind = iota
	Recall
	numKinds
)

const (
	kindPrecision = "precision"
	kindRecall    = "recall"
	metricAll     = "all"
)

var kindNames = [numKinds]string{Precision: kindPrecision, Recall: kindRecall}

func (k Kind) String() string { return kindNames[k] }

func parseKind(s string) (Kind, bool) {
	i := slices.Index(kindNames[:], s)
	return Kind(i), i >= 0
}

type Key struct {
	Kind Kind
	Name string
}

type Metric struct {
	Key   Key
	Ratio Ratio
}

type Thresholds map[Key]float64

const (
	thresholdFields    = 3
	thresholdPrecision = 3
	thresholdScale     = 1000
	thresholdLine      = "%s %s %s\n"
	metricLine         = "%-9s %-34s %6d / %-6d %6.1f%%\n"
	unmappedLine       = "%-34s %6d\n"
	percent            = 100
	errThresholdLine   = "line %d of the thresholds: want %q, got %q"
	errThresholdKind   = "line %d of the thresholds: unknown kind %q"
	errThresholdValue  = "line %d of the thresholds: %w"
	errThresholdTwice  = "line %d of the thresholds: %s %s is listed twice"
	errBelow           = "%s %s is %.3f (%d of %d), below the threshold %.3f"
	errNoThreshold     = "%s %s has no threshold"
	errStaleThreshold  = "%s %s has a threshold but is not measured"
	thresholdLayout    = "kind name minimum"
	decimalFormat      = 'f'
	floatBits          = 64
	issueLine          = "%s:%d %s %s\n"
)

func ParseThresholds(text string) (Thresholds, error) {
	t := Thresholds{}
	lines := bufio.NewScanner(strings.NewReader(text))
	for n := 1; lines.Scan(); n++ {
		fields := strings.Fields(lines.Text())
		if len(fields) != thresholdFields {
			return nil, fmt.Errorf(errThresholdLine, n, thresholdLayout, lines.Text())
		}
		kind, ok := parseKind(fields[0])
		if !ok {
			return nil, fmt.Errorf(errThresholdKind, n, fields[0])
		}
		value, err := strconv.ParseFloat(fields[2], floatBits)
		if err != nil {
			return nil, fmt.Errorf(errThresholdValue, n, err)
		}
		key := Key{kind, fields[1]}
		if _, ok := t[key]; ok {
			return nil, fmt.Errorf(errThresholdTwice, n, kind, key.Name)
		}
		t[key] = value
	}
	return t, lines.Err()
}

func (t Thresholds) Check(metrics []Metric) error {
	var errs []error
	measured := make(map[Key]bool, len(metrics))
	for _, m := range metrics {
		measured[m.Key] = true
		minimum, ok := t[m.Key]
		switch {
		case !ok:
			errs = append(errs, fmt.Errorf(errNoThreshold, m.Key.Kind, m.Key.Name))
		case m.Ratio.Value() < minimum:
			errs = append(errs, fmt.Errorf(errBelow, m.Key.Kind, m.Key.Name, m.Ratio.Value(), m.Ratio.Matched, m.Ratio.Total, minimum))
		}
	}
	for _, key := range slices.SortedFunc(maps.Keys(t), compareKeys) {
		if !measured[key] {
			errs = append(errs, fmt.Errorf(errStaleThreshold, key.Kind, key.Name))
		}
	}
	return errors.Join(errs...)
}

func compareKeys(a, b Key) int {
	return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name))
}

func FormatThresholds(metrics []Metric, margin float64) string {
	var b strings.Builder
	for _, m := range metrics {
		fmt.Fprintf(&b, thresholdLine, m.Key.Kind, m.Key.Name, strconv.FormatFloat(m.Ratio.threshold(margin), decimalFormat, thresholdPrecision, floatBits))
	}
	return b.String()
}

func (r Ratio) threshold(margin float64) float64 {
	if r.Total == 0 {
		return 0
	}
	slack := max(margin, 1/float64(r.Total))
	return max(0, math.Floor((r.Value()-slack)*thresholdScale)/thresholdScale)
}

func FormatMetrics(metrics []Metric) string {
	var b strings.Builder
	for _, m := range metrics {
		fmt.Fprintf(&b, metricLine, m.Key.Kind, m.Key.Name, m.Ratio.Matched, m.Ratio.Total, m.Ratio.Value()*percent)
	}
	return b.String()
}

func FormatUnmapped(unmapped map[string]int) string {
	ids := slices.SortedFunc(maps.Keys(unmapped), func(a, b string) int {
		return cmp.Or(cmp.Compare(unmapped[b], unmapped[a]), cmp.Compare(a, b))
	})
	var b strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&b, unmappedLine, id, unmapped[id])
	}
	return b.String()
}

func FormatIssues(issues []Issue, limit int) string {
	var b strings.Builder
	for _, issue := range issues[:min(limit, len(issues))] {
		fmt.Fprintf(&b, issueLine, issue.Path, issue.Lines.First, issue.Code, issue.Message)
	}
	return b.String()
}
