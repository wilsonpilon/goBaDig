package edit

import "testing"

func TestResolveDialectUpgradesMSXOnlyWithTheBas2RomRemtag(t *testing.T) {
	with := "##BB:BAS2ROM=true\n10 PLYPLAY 1\n"
	if got := resolveDialect(dialectMSX, with); got != dialectMSXBas2Rom {
		t.Errorf("MSX with the remtag = %v, want dialectMSXBas2Rom", got)
	}
	if got := resolveDialect(dialectMSX, "##BB:BAS2ROM=false\n"); got != dialectMSX {
		t.Errorf("BAS2ROM=false = %v, want dialectMSX", got)
	}
	if got := resolveDialect(dialectZX81, with); got != dialectZX81 {
		t.Errorf("another dialect must never be upgraded, got %v", got)
	}
}

func TestBas2RomKeywordsHighlightOnlyInTheBas2RomDialect(t *testing.T) {
	text := "PLYPLAY 1 : x = TILE(2)"

	for _, kind := range kindsOf(t, dialectMSX, text) {
		if kind == synKeyword || kind == synFunction {
			t.Errorf("plain MSX highlighted a BAS2ROM word: %v", textOf(tokenizeLine(dialectMSX, text), text))
		}
	}

	spans := tokenizeLine(dialectMSXBas2Rom, text)
	got := map[string]syntaxKind{}
	for i, word := range textOf(spans, text) {
		got[word] = spans[i].kind
	}
	if got["PLYPLAY"] != synKeyword {
		t.Errorf("PLYPLAY = %v, want synKeyword (spans %v)", got["PLYPLAY"], got)
	}
	if got["TILE"] != synFunction {
		t.Errorf("TILE = %v, want synFunction (spans %v)", got["TILE"], got)
	}
}

func TestCandidatesForIncludesBas2RomWordsOnlyInThatDialect(t *testing.T) {
	has := func(d syntaxDialect) bool {
		for _, c := range candidatesFor(d, "PLYP") {
			if c == "PLYPLAY" {
				return true
			}
		}
		return false
	}
	if has(dialectMSX) {
		t.Error("PLYPLAY must not autocomplete in plain MSX")
	}
	if !has(dialectMSXBas2Rom) {
		t.Error("PLYPLAY must autocomplete under ##BB:BAS2ROM=true")
	}
}
