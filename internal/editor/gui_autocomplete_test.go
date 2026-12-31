package edit

import (
	"testing"

	"fyne.io/fyne/v2"
)

func TestGUIEditorViewAutocompleteOpensAfterTypingAKnownPrefix(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	if v.ac == nil {
		t.Fatalf("ac = nil after typing a known keyword prefix, want the popup open")
	}
	if got := v.ac.candidates; len(got) != 1 || got[0] != "PRINT" {
		t.Fatalf("candidates = %v, want [\"PRINT\"]", got)
	}
}

func TestGUIEditorViewAutocompleteStaysClosedWithoutADialect(t *testing.T) {
	v := NewGUIEditorView()
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	if v.ac != nil {
		t.Fatalf("ac = %+v with dialectNone, want nil (no dialect means nothing to complete against)", v.ac)
	}
}

func TestGUIEditorViewAutocompleteClosesAfterASpace(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	if v.ac == nil {
		t.Fatalf("ac = nil before the space, want the popup open")
	}
	v.TypedRune(' ')
	if v.ac != nil {
		t.Fatalf("ac = %+v after a space, want nil (no word prefix follows a space)", v.ac)
	}
}

func TestGUIEditorViewConfirmAutocompleteReplacesThePrefixWithTheCandidate(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	v.confirmAutocomplete()
	if v.ac != nil {
		t.Fatalf("ac = %+v after confirming, want nil", v.ac)
	}
	if got := v.Text(); got != "PRINT" {
		t.Fatalf("Text() = %q after confirming, want %q", got, "PRINT")
	}
	if col := v.CursorColumn(); col != 6 {
		t.Fatalf("CursorColumn() = %d after confirming, want 6 (right after PRINT)", col)
	}
}

// TestGUIEditorViewConfirmAutocompleteMatchesTypedCase mirrors
// TestAutocompleteMatchesTypedCase for the GUI editor view.
func TestGUIEditorViewConfirmAutocompleteMatchesTypedCase(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "prin" {
		v.TypedRune(r)
	}
	v.confirmAutocomplete()
	if got := v.Text(); got != "print" {
		t.Fatalf("Text() = %q after confirming a lower case prefix, want %q", got, "print")
	}
}

func TestGUIEditorViewTabConfirmsAutocomplete(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if v.ac != nil {
		t.Fatalf("ac = %+v after Tab, want nil (Tab confirms the popup instead of inserting a tab)", v.ac)
	}
	if got := v.Text(); got != "PRINT" {
		t.Fatalf("Text() = %q after Tab, want %q", got, "PRINT")
	}
}

func TestGUIEditorViewEnterConfirmsAutocomplete(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if got := v.Text(); got != "PRINT" {
		t.Fatalf("Text() = %q after Enter, want %q (Enter confirms instead of inserting a newline)", got, "PRINT")
	}
}

func TestGUIEditorViewEscapeClosesAutocompleteWithoutChangingText(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if v.ac != nil {
		t.Fatalf("ac = %+v after Escape, want nil", v.ac)
	}
	if got := v.Text(); got != "PRIN" {
		t.Fatalf("Text() = %q after Escape, want %q unchanged", got, "PRIN")
	}
}

func TestGUIEditorViewUpDownMoveTheAutocompleteSelection(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	v.TypedRune('P')
	// zx81Keywords/zx81Functions starting with "P": PAUSE, PEEK, PI, PLOT,
	// POKE, PRINT - candidatesFor sorts them, so this is deterministic.
	want := []string{"PAUSE", "PEEK", "PI", "PLOT", "POKE", "PRINT"}
	if got := v.ac.candidates; len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for i, w := range want {
		if v.ac.candidates[i] != w {
			t.Fatalf("candidates = %v, want %v", v.ac.candidates, want)
		}
	}
	if v.ac.selected != 0 {
		t.Fatalf("selected = %d right after typing, want 0", v.ac.selected)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if v.ac.selected != 1 {
		t.Fatalf("selected = %d after Down, want 1", v.ac.selected)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if v.ac.selected != 0 {
		t.Fatalf("selected = %d after Up, want 0", v.ac.selected)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if v.ac.selected != len(want)-1 {
		t.Fatalf("selected = %d after wrapping Up past the first candidate, want %d", v.ac.selected, len(want)-1)
	}
}

func TestGUIEditorViewRunBlockCommandClosesAutocomplete(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	if v.ac == nil {
		t.Fatalf("ac = nil before running a block command, want the popup open")
	}
	v.runBlockCommand("block.copy")
	if v.ac != nil {
		t.Fatalf("ac = %+v after a block command, want nil", v.ac)
	}
}

func TestGUIEditorViewRunSearchCommandClosesAutocomplete(t *testing.T) {
	v := NewGUIEditorView()
	v.SetDialect(dialectZX81)
	for _, r := range "PRIN" {
		v.TypedRune(r)
	}
	if v.ac == nil {
		t.Fatalf("ac = nil before running a search command, want the popup open")
	}
	v.runSearchCommand("search.marker")
	if v.ac != nil {
		t.Fatalf("ac = %+v after a search command, want nil", v.ac)
	}
}
