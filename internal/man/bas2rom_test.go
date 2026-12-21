package man

import (
	"strings"
	"testing"
)

func pageText(p Page) string {
	var b strings.Builder
	for _, l := range p.Lines {
		b.WriteString(l.Text)
		b.WriteString("\n")
	}
	return b.String()
}

func TestFindBas2RomEntriesMatchesNamesAliasesAndCMDPrefix(t *testing.T) {
	if got := FindBas2RomEntries("cmd wrtvram"); len(got) != 1 || got[0].Name != "WRTVRAM" || got[0].Kind != "specialCommand" {
		t.Errorf("cmd wrtvram = %+v", got)
	}
	if got := FindBas2RomEntries("_"); len(got) == 0 || got[0].Name != "CALL" {
		t.Errorf("the _ alias must resolve to CALL, got %+v", got)
	}
	if got := FindBas2RomEntries("BASE"); len(got) != 2 {
		t.Errorf("BASE is both a statement and a function, got %d entries", len(got))
	}
	if got := FindBas2RomEntries("nosuchword"); got != nil {
		t.Errorf("unknown word = %+v, want nil", got)
	}
}

func TestBas2RomEntriesPageShowsSyntaxAndFlagsUnsupportedForms(t *testing.T) {
	text := pageText(Bas2RomEntriesPage(FindBas2RomEntries("BASE")))
	for _, want := range []string{"MSXBAS2ROM - BASE", "NOT SUPPORTED", "SYNTAX", "BASE(register)"} {
		if !strings.Contains(text, want) {
			t.Errorf("BASE page lacks %q:\n%s", want, text)
		}
	}
}

func TestLookupResolvesTheBas2RomReference(t *testing.T) {
	index, err := Lookup("bas2rom")
	if err != nil || !strings.Contains(pageText(index), "Special commands (CMD)") {
		t.Fatalf("Lookup(bas2rom) = %v", err)
	}
	if len(index.TOC) < 150 {
		t.Errorf("index links %d words, want the whole reference", len(index.TOC))
	}
	// Every link in the index must resolve, or the viewer's Enter dead-ends.
	for _, entry := range index.TOC {
		if _, err := Lookup(entry.Title); err != nil {
			t.Errorf("index link %q does not resolve: %v", entry.Title, err)
		}
	}
	for _, topic := range []string{"bas2rom:plyplay", "bas2rom wrtvram"} {
		page, err := Lookup(topic)
		if err != nil || !strings.Contains(pageText(page), "SYNTAX") {
			t.Errorf("Lookup(%q) = %v", topic, err)
		}
	}
}
