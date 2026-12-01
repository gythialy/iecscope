package i18n

import (
	"strings"
	"testing"
)

// TestCatalogueIsComplete is the build gate: a key added without both languages
// fails here, which is cheaper than shipping a blank label.
func TestCatalogueIsComplete(t *testing.T) {
	if err := Check(); err != nil {
		t.Fatal(err)
	}
}

// TestEveryKeyResolvesInBothLanguages keeps T honest: the fallback must never be
// what the user sees in either language.
func TestEveryKeyResolvesInBothLanguages(t *testing.T) {
	for _, k := range Keys() {
		for _, l := range []Lang{ZH, EN} {
			got := T(l, k)
			if got == "" {
				t.Fatalf("%s in %s is empty", k, l)
			}
			if strings.HasPrefix(got, "!") {
				t.Fatalf("%s in %s fell back to the marker %q", k, l, got)
			}
		}
	}
}

// TestMissingKeyIsLoud: an unknown key must be visible on screen, not silent.
func TestMissingKeyIsLoud(t *testing.T) {
	if got := T(ZH, Key("nope.nope")); got != "!nope.nope!" {
		t.Fatalf("unknown key rendered as %q, want the loud marker", got)
	}
}

// TestLanguagesDiffer keeps a copy-paste from leaving English equal to Chinese,
// which would make the language switch look broken.
func TestLanguagesDiffer(t *testing.T) {
	// Keys whose message is the same in both languages by design: protocol
	// vocabulary an operator expects to see unchanged, and the name a language
	// calls itself in the switch that chooses it.
	same := map[Key]bool{ColCA: true, ColIOA: true, ColCause: true, LangEN: true}
	for k, byLang := range catalog {
		if same[k] {
			continue
		}
		if byLang[ZH] == byLang[EN] {
			t.Errorf("%s reads %q in both languages", k, byLang[ZH])
		}
	}
}
