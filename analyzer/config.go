package analyzer

type Level uint8

const (
	MaxLevel     Level = 9
	DefaultLevel Level = 8
	optional           = MaxLevel + 1
	nullsLevel   Level = 8
	mixedLevel   Level = 9
)

type Strictness uint8

const (
	StrictNulls Strictness = 1 << iota
	StrictMixed
	StrictFloats
)

type Config struct {
	Severities [MaxCodes]Severity
	Strict     Strictness
	Extensions Extensions
}

func Configure(level Level) Config {
	var c Config
	for code := range registeredCodes() {
		if codeTable[code].level <= level {
			c.Severities[code] = Error
		}
	}
	if level >= nullsLevel {
		c.Strict |= StrictNulls
	}
	if level >= mixedLevel {
		c.Strict |= StrictMixed
	}
	return c
}

const setWords = MaxCodes / wordBits

const wordBits = 64

type codeSet [setWords]uint64

func (s codeSet) has(c Code) bool { return s[c/wordBits]&(1<<(c%wordBits)) != 0 }

func (s *codeSet) add(c Code) { s[c/wordBits] |= 1 << (c % wordBits) }

func (s codeSet) union(o codeSet) codeSet {
	for i := range s {
		s[i] |= o[i]
	}
	return s
}

func (s codeSet) intersects(o codeSet) bool {
	for i := range s {
		if s[i]&o[i] != 0 {
			return true
		}
	}
	return false
}

func (s codeSet) empty() bool { return s == codeSet{} }

func codes(cs ...Code) codeSet {
	var s codeSet
	for _, c := range cs {
		s.add(c)
	}
	return s
}

func (c *Config) enabled() codeSet {
	var s codeSet
	for code, severity := range c.Severities {
		if severity != Off {
			s.add(Code(code))
		}
	}
	return s
}
