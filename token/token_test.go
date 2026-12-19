package token

import (
	"testing"

	"github.com/stubbedev/php-parser-go/internal/casefile"
)

const (
	versionCases      = "versions.txt"
	closestCases      = "closest_versions.txt"
	badVersionCases   = "bad_versions.txt"
	notKeywordCases   = "not_keywords.txt"
	punctuatorCases   = "punctuators.txt"
	mixedCaseFunction = "FuNcTiOn"
	versionPrefixLen  = 3
	errNoPHPName      = "kind %d has no PHP name"
	errNamesBoth      = "%s names both %d and %d"
	errVersionGot     = "%s: got %v, %v"
	errVersionPrints  = "%v prints as %s"
	errClosestGrammar = "%s lexes with the closest grammar %v, got %v, %v"
	errMustNotParse   = "%q must not parse"
	errIntroduced     = "kinds exist from the version that introduced them"
	errArrivedIn80    = "%s arrived in PHP 8.0"
	errNullsafeOn74   = "?-> on PHP 7.4: got %v %d, want ? alone"
	errKeyword        = "%s: %v %v"
	errNotKeyword     = "%s is not looked up as a keyword"
	errNotModifierSet = "private alone is not an asymmetric modifier"
	errPunctuator     = "%q: got %v %d, want %v %d"
	errNoKindNamed    = "no kind is named %s"
	errFixedTexts     = "fixed texts"
	errKindClasses    = "kind classes"
	errIsSemiReserved = "%s: IsSemiReserved() = %v, want %v"
	errIsAssignment   = "%s: IsAssignment() = %v, want %v"
)

func kindNamed(t *testing.T, name string) Kind {
	t.Helper()
	for k := range NumKinds {
		if k.String() == name {
			return k
		}
	}
	t.Fatalf(errNoKindNamed, name)
	return Invalid
}

func TestEveryKindHasAPHPName(t *testing.T) {
	seen := map[string]Kind{}
	for k := range NumKinds {
		name := k.String()
		if name == TextNone {
			t.Errorf(errNoPHPName, k)
		}
		if other, dup := seen[name]; dup {
			t.Errorf(errNamesBoth, name, other, k)
		}
		seen[name] = k
	}
}

func TestParseVersion(t *testing.T) {
	for _, c := range casefile.Fixed(t, versionCases, 2) {
		in, want := c[0], Version(casefile.Int(t, c[1]))
		if got, err := ParseVersion(in); err != nil || got != want {
			t.Errorf(errVersionGot, in, got, err)
		}
		if want.String() != in[:versionPrefixLen] {
			t.Errorf(errVersionPrints, want, want.String())
		}
	}
	for _, c := range casefile.Fixed(t, closestCases, 2) {
		in, want := c[0], Version(casefile.Int(t, c[1]))
		if got, err := ParseVersion(in); err != nil || got != want {
			t.Errorf(errClosestGrammar, in, want, got, err)
		}
	}
	for _, bad := range casefile.Strings(t, badVersionCases) {
		if _, err := ParseVersion(bad); err == nil {
			t.Errorf(errMustNotParse, bad)
		}
	}
	if !Enum.In(PHP81) || Enum.In(PHP80) || !Pipe.In(Latest) || Pipe.In(PHP84) || !Variable.In(PHP74) {
		t.Error(errIntroduced)
	}
	for _, k := range []Kind{NameQualified, NameFullyQualified, NameRelative, Match, Attribute, NullsafeObjectOperator} {
		if k.In(PHP74) || !k.In(PHP80) {
			t.Errorf(errArrivedIn80, k)
		}
	}
	if k, n := Punctuator(TextNullsafeObjectOperator, PHP74); k != Question || n != 1 {
		t.Errorf(errNullsafeOn74, k, n)
	}
}

func TestLookups(t *testing.T) {
	if k, ok := Keyword(TextFunction); !ok || k != Function {
		t.Errorf(errKeyword, TextFunction, k, ok)
	}
	if k, ok := Keyword(mixedCaseFunction); !ok || k != Function {
		t.Errorf(errKeyword, mixedCaseFunction, k, ok)
	}
	if k, ok := Keyword(TextDie); !ok || k != Exit {
		t.Errorf(errKeyword, TextDie, k, ok)
	}
	for k := Abstract; k <= TraitConst; k++ {
		if text, ok := keywordText(k); ok {
			if got, ok := Keyword(text); !ok || got != k {
				t.Errorf(errKeyword, text, got, ok)
			}
		}
	}
	for _, notKeyword := range casefile.Strings(t, notKeywordCases) {
		if _, ok := Keyword(notKeyword); ok {
			t.Errorf(errNotKeyword, notKeyword)
		}
	}
	if k, ok := ModifierSet(TextProtectedSet); !ok || k != ProtectedSet {
		t.Errorf(errKeyword, TextProtectedSet, k, ok)
	}
	if _, ok := ModifierSet(TextPrivate); ok {
		t.Error(errNotModifierSet)
	}
	for _, c := range casefile.Fixed(t, punctuatorCases, 3) {
		src, kind, n := c[0], kindNamed(t, c[1]), casefile.Int(t, c[2])
		if k, got := Punctuator(src, Latest); k != kind || got != n {
			t.Errorf(errPunctuator, src, k, got, kind, n)
		}
	}
	if PowEqual.Text() != TextPowEqual || Variable.Text() != TextNone {
		t.Error(errFixedTexts)
	}
	if !Semicolon.IsCharacter() || Coalesce.IsCharacter() || !Comment.IsTrivia() || Variable.IsTrivia() {
		t.Error(errKindClasses)
	}
}

func TestIsSemiReserved(t *testing.T) {
	for k, want := range map[Kind]bool{
		Identifier: true, If: true, Class: true, Abstract: true, TraitConst: true, Enum: true,
		Variable: false, NameQualified: false, LeftParen: false, IntCast: false, InlineHTML: false,
	} {
		if got := k.IsSemiReserved(); got != want {
			t.Errorf(errIsSemiReserved, k, got, want)
		}
	}
}

func TestIsAssignment(t *testing.T) {
	for k, want := range map[Kind]bool{
		Equals: true, PlusEqual: true, CoalesceEqual: true, PowEqual: true, ConcatEqual: true,
		IsEqual: false, DoubleArrow: false, Attribute: false, BooleanOr: false, Increment: false,
	} {
		if got := k.IsAssignment(); got != want {
			t.Errorf(errIsAssignment, k, got, want)
		}
	}
}
