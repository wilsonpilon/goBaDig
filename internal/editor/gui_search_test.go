package edit

// Tests for gui_search.go - the pure (dialog-free) halves of each
// search.* command, plus the full key-dispatch path (TypedShortcut) for
// the ones that keep their default key (Ctrl-F doesn't have a plain-
// text-entry test here since promptFind needs a *fyne.Window - see
// gui_block_test.go's own note on the same precedent). promptFind/
// promptReplace/promptGoToLine aren't exercised here for that reason.
import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

func TestGUIEditorViewFindSearchTextMovesCursorToMatch(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("foo bar baz")
	if !v.findSearchText("bar", false, false) {
		t.Fatalf("findSearchText(%q) = false, want true", "bar")
	}
	if got := v.document.byteOffset(v.document.cursor); got != 7 {
		t.Fatalf("cursor byte offset after finding %q = %d, want 7 (right after the match)", "bar", got)
	}
	if !v.document.searchMatch {
		t.Fatalf("document.searchMatch = false after a successful find, want true")
	}
}

func TestGUIEditorViewFindSearchTextNotFound(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("foo bar")
	if v.findSearchText("nope", false, false) {
		t.Fatalf("findSearchText(%q) = true, want false (not in the document)", "nope")
	}
}

// TestGUIEditorViewContinueSearchForwardAndReverse exercises
// search.forward/search.reverse through the real key-dispatch path
// (TypedShortcut -> fyneCommandForShortcut -> runCommand ->
// runSearchCommand), matching the "Alt-C"/"Ctrl-C" keys commands.go
// binds them to.
func TestGUIEditorViewContinueSearchForwardAndReverse(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("a-a-a")
	v.findSearchText("a", false, false) // first match at offset 0, cursor lands at 1

	v.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyC, Modifier: fyne.KeyModifierAlt}) // search.forward
	if got := v.document.byteOffset(v.document.cursor); got != 3 {
		t.Fatalf("after one Alt-C (search.forward), cursor byte offset = %d, want 3 (second 'a')", got)
	}

	// continueSearch finds the match nearest at-or-before the cursor, so
	// reversing direction right after a forward match (cursor sitting
	// exactly at that match's own end) would just re-find it. Jump to
	// the end of the document first so the backward search has to find
	// a genuinely different (the last) occurrence.
	v.document.setCursor(v.document.positionAtByte(len(v.Text())), false)
	v.TypedShortcut(&fyne.ShortcutCopy{}) // Ctrl-C arrives as Fyne's own ShortcutCopy, remapped to search.reverse
	if got := v.document.byteOffset(v.document.cursor); got != 4 {
		t.Fatalf("after Ctrl-C (search.reverse) from the end of the document, cursor byte offset = %d, want 4 (the last 'a')", got)
	}
}

func TestGUIEditorViewContinueSearchWithoutPriorFindDoesNothing(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("abc")
	if v.continueSearch(false) {
		t.Fatalf("continueSearch() = true before any findSearchText call, want false")
	}
}

func TestGUIEditorViewGoToLineMovesCursor(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("one\ntwo\nthree")
	if !v.goToLine(2) {
		t.Fatalf("goToLine(2) = false, want true")
	}
	if v.document.cursor.line != 1 {
		t.Fatalf("cursor.line after goToLine(2) = %d, want 1 (0-based)", v.document.cursor.line)
	}
}

func TestGUIEditorViewGoToLineOutOfRange(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("one\ntwo")
	if v.goToLine(99) {
		t.Fatalf("goToLine(99) = true for a 2-line document, want false")
	}
}

func TestGUIEditorViewSearchTextInBlockFindsMarkedText(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("needle hay needle")
	v.document.setBlockRange(0, 6) // marks "needle"
	v.document.setCursor(v.document.positionAtByte(6), false)
	if !v.searchTextInBlock() {
		t.Fatalf("searchTextInBlock() = false, want true (second \"needle\" is present)")
	}
	if got := v.document.byteOffset(v.document.cursor); got != 17 {
		t.Fatalf("cursor byte offset after search.block = %d, want 17 (end of the second \"needle\")", got)
	}
}

// TestGUIEditorViewJumpToMatchingBracket exercises search.bracket
// through the real key-dispatch path (Ctrl-]), confirmed the key
// commands.go binds it to.
func TestGUIEditorViewJumpToMatchingBracket(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("(abc)")
	v.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyRightBracket, Modifier: fyne.KeyModifierControl})
	if got := v.document.byteOffset(v.document.cursor); got != 4 {
		t.Fatalf("after Ctrl-] on the opening paren, cursor byte offset = %d, want 4 (the closing paren)", got)
	}
}

func TestGUIEditorViewReplaceAllReplacesEveryOccurrence(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("cat cat cat")
	count := v.replaceAll("cat", "dog", false)
	if count != 3 {
		t.Fatalf("replaceAll count = %d, want 3", count)
	}
	if got := v.Text(); got != "dog dog dog" {
		t.Fatalf("after replaceAll, Text() = %q, want %q", got, "dog dog dog")
	}
}

func TestGUIEditorViewReplaceAllEmptyQueryDoesNothing(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("cat cat")
	if count := v.replaceAll("", "dog", false); count != 0 {
		t.Fatalf("replaceAll(\"\", ...) count = %d, want 0", count)
	}
	if got := v.Text(); got != "cat cat" {
		t.Fatalf("Text() changed after an empty-query replaceAll: %q", got)
	}
}
