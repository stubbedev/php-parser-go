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
	Severities [numCodes]Severity
	Strict     Strictness
	Extensions Extensions
}

func Configure(level Level) Config {
	var c Config
	for code := range numCodes {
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

type codeSet uint64

func (s codeSet) has(c Code) bool { return s&(1<<c) != 0 }

func codes(cs ...Code) codeSet {
	var s codeSet
	for _, c := range cs {
		s |= 1 << c
	}
	return s
}

func (c *Config) enabled() codeSet {
	var s codeSet
	for code, severity := range c.Severities {
		if severity != Off {
			s |= 1 << code
		}
	}
	return s
}
