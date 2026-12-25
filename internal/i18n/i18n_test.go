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
	same := map[Key]bool{
		ColCA: true, ColIOA: true, ColCause: true, LangEN: true,
		// A protocol's own name, and the direction pair an operator reads as
		// TX/RX: neither is translated, by design.
		WizardProto104: true, WizardProto101: true, InstancesColTxRx: true,
		// The file transfer page's subtitle names three ASDU types — F_SC, F_SR,
		// F_LS_NA_1 — which the standard spells in one alphabet.
		FilesHint: true,
		// The first-launch screen's title is the protocol's own name.
		BootstrapTitle: true,
		// The sidebar's instance line is a format — protocol, role, port — and
		// its words are filled in from localized role names; the shape itself is
		// the same in both languages.
		InstancesTreeDetail: true,
		// CA/IOA is the standard's own name for the pair of addresses. It is not
		// translated in the board, in the table headers or in the inspector, so a
		// "translated" version here would be a third name for the same two numbers.
		ParsedAddress: true,
		// The file columns' names 文件 / 大小 … are translated; 传输参数 and the
		// checksum word are not — the protocol names them.
		FilesParams: true,
	}
	for k, byLang := range catalog {
		if same[k] {
			continue
		}
		if byLang[ZH] == byLang[EN] {
			t.Errorf("%s reads %q in both languages", k, byLang[ZH])
		}
	}
}
