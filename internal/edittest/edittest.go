package edittest

import (
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stubbedev/php-parser-go/internal/phpref"
)

const (
	PerFile  = 6
	maxBytes = 24
	seedLow  = 1
	seedHigh = 2
)

type Edit struct {
	At, Cut int
	Insert  string
}

func (e Edit) Apply(src string) string {
	return src[:e.At] + e.Insert + src[e.At+e.Cut:]
}

func Random(rng *rand.Rand, src string) Edit {
	at := rng.IntN(len(src) + 1)
	cut := min(rng.IntN(maxBytes), len(src)-at)
	from := rng.IntN(len(src) + 1)
	insert := src[from : from+min(rng.IntN(maxBytes), len(src)-from)]
	return Edit{At: at, Cut: cut, Insert: insert}
}

func Clamped(src string, at uint16, cut uint8, insert string) Edit {
	e := Edit{At: int(at) % (len(src) + 1), Insert: insert}
	e.Cut = min(int(cut), len(src)-e.At)
	return e
}

func Corpus(t testing.TB, visit func(path string, versions []string)) {
	t.Helper()
	sources := phpref.ReadAll(t, phpref.Corpus(t))
	rng := rand.New(rand.NewPCG(seedLow, seedHigh)) //nolint:gosec // the edits must repeat from run to run
	versions := make([]string, PerFile+1)
	for _, path := range slices.Sorted(maps.Keys(sources)) {
		versions[0] = sources[path]
		for i := range PerFile {
			versions[i+1] = Random(rng, versions[i]).Apply(versions[i])
		}
		visit(path, versions)
	}
}
