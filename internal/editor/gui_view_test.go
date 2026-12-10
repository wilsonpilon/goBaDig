package edit

// Tests for GUIEditorView (gui_view.go) - the GUI editor's Fyne-side
// key dispatch and rendering. test.NewApp (fyne.io/fyne/v2/test) is
// required before constructing ANY Fyne widget (TextGridCell styling,
// Theme() lookups, ...) - same precedent as internal/gui/
// options_panel_test.go's own TestMain, which this package's test
// binary didn't need until now (every other *_test.go here drives the
// TUI through tcell, never a real Fyne widget).
import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

func TestMain(m *testing.M) {
	test.NewApp()
	m.Run()
}

func TestGUIEditorViewTypedRuneInsertsText(t *testing.T) {
	v := NewGUIEditorView()
	v.TypedRune('A')
	v.TypedRune('B')
	if got := v.Text(); got != "AB" {
		t.Fatalf("Text() = %q, want %q", got, "AB")
	}
	if col := v.CursorColumn(); col != 3 {
		t.Fatalf("CursorColumn() = %d, want 3 (after 2 typed runes)", col)
	}
}

func TestGUIEditorViewArrowsAndBackspace(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("AB")
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	if col := v.CursorColumn(); col != 1 {
		t.Fatalf("after Home, CursorColumn() = %d, want 1", col)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	if col := v.CursorColumn(); col != 3 {
		t.Fatalf("after End, CursorColumn() = %d, want 3", col)
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if got := v.Text(); got != "A" {
		t.Fatalf("after Backspace, Text() = %q, want %q", got, "A")
	}
}

func TestGUIEditorViewEnterInsertsNewline(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("AB")
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	// document.load defaults newline to "\r\n" when the loaded text
	// (here "AB", set via SetText above) contains no "\n" at all to
	// infer a convention from (document.go's own load()).
	if got := v.Text(); got != "A\r\nB" {
		t.Fatalf("after Enter between A and B, Text() = %q, want %q", got, "A\r\nB")
	}
}

func TestGUIEditorViewTabInsertsTabCharacter(t *testing.T) {
	v := NewGUIEditorView()
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if got := v.Text(); got != "\t" {
		t.Fatalf("Text() = %q, want a single tab", got)
	}
}

func TestGUIEditorViewShiftTabUnindents(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("\tX")
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight}) // cursor right after the tab, before X
	v.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	v.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	if got := v.Text(); got != "X" {
		t.Fatalf("after Shift-Tab, Text() = %q, want %q (tab unindented)", got, "X")
	}
}

// TestGUIEditorViewCtrlWDeletesWordLeft exercises the
// desktop.CustomShortcut path (fyneCommandForShortcut) - the common
// case, a Ctrl/Alt combination Fyne doesn't recognize as one of its
// own named shortcuts.
func TestGUIEditorViewCtrlWDeletesWordLeft(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("foo bar")
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	v.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyW, Modifier: fyne.KeyModifierControl})
	if got := v.Text(); got != "foo " {
		t.Fatalf("after Ctrl-W at end of %q, Text() = %q, want %q", "foo bar", got, "foo ")
	}
}

// TestGUIEditorViewCtrlAFlipsCaseNotSelectAll confirms the
// Fyne-intercepted-shortcut remap documented on fyneCommandForShortcut:
// Ctrl-A arrives as *fyne.ShortcutSelectAll (Fyne's own built-in
// gesture, detected before a desktop.CustomShortcut would ever be
// built), and here it must still mean Wib's own "edit.case-left" (flip
// case from line start to the cursor), not a text-selection gesture
// this editor doesn't implement.
func TestGUIEditorViewCtrlAFlipsCaseNotSelectAll(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("abc")
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	v.TypedShortcut(&fyne.ShortcutSelectAll{})
	if got := v.Text(); got != "ABC" {
		t.Fatalf("after Ctrl-A (ShortcutSelectAll) at end of %q, Text() = %q, want %q", "abc", got, "ABC")
	}
}

// TestGUIEditorViewCtrlZScrollsNotUndo is the same kind of remap as
// Ctrl-A above: Fyne delivers Ctrl-Z as *fyne.ShortcutUndo, but Wib
// binds plain Ctrl-Z to "cursor.scroll-down", not undo.
func TestGUIEditorViewCtrlZScrollsNotUndo(t *testing.T) {
	v := NewGUIEditorView()
	v.document.resize(20, 3, true)
	v.SetText("1\n2\n3\n4\n5\n6\n7\n8\n9\n10")
	v.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierAlt}) // Alt-Z: scroll-up
	v.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyZ, Modifier: fyne.KeyModifierAlt})
	if v.document.top != 2 {
		t.Fatalf("after two Alt-Z (scroll-up), document.top = %d, want 2", v.document.top)
	}
	v.TypedShortcut(&fyne.ShortcutUndo{})
	if v.document.top != 1 {
		t.Fatalf("after Ctrl-Z (ShortcutUndo), document.top = %d, want 1 (scroll-down by one row, not undo)", v.document.top)
	}
}

func TestGUIEditorViewEditInsertTogglesOverstrike(t *testing.T) {
	v := NewGUIEditorView()
	if v.Over() {
		t.Fatalf("Over() = true before any edit.insert, want false")
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyInsert})
	if !v.Over() {
		t.Fatalf("Over() = false after one Insert keypress, want true")
	}
	v.TypedKey(&fyne.KeyEvent{Name: fyne.KeyInsert})
	if v.Over() {
		t.Fatalf("Over() = true after two Insert keypresses, want false")
	}
}

// TestGUIEditorViewSyntaxHighlighting exercises the renderRow/
// tokenizeLine/styleFor pipeline end to end: a keyword and a string
// literal in an MSX-dialect line must come out styled differently
// from plain text and from each other.
func TestGUIEditorViewSyntaxHighlighting(t *testing.T) {
	v := NewGUIEditorView()
	v.document.resize(40, 3, true)
	v.SetDialect(dialectMSX)
	v.SetText(`10 PRINT "HI"`)

	if len(v.grid.Rows) == 0 || len(v.grid.Rows[0].Cells) < 13 {
		t.Fatalf("grid has no rendered row wide enough to inspect")
	}
	row := v.grid.Rows[0]
	plainStyle := row.Cells[0].Style // '1' of "10", no highlight
	keywordStyle := row.Cells[3].Style // 'P' of PRINT
	stringStyle := row.Cells[10].Style // 'H' inside "HI"

	if keywordStyle.TextColor() == plainStyle.TextColor() {
		t.Fatalf("PRINT's cell color matches plain text's; keyword highlighting didn't apply")
	}
	if stringStyle.TextColor() == plainStyle.TextColor() {
		t.Fatalf("the string literal's cell color matches plain text's; string highlighting didn't apply")
	}
	if stringStyle.TextColor() == keywordStyle.TextColor() {
		t.Fatalf("the string literal's cell color matches PRINT's keyword color; expected distinct categories")
	}
}

// TestGUIEditorViewCursorStyleOnlyWhenFocused checks the one visible
// substitute this phase has for a terminal's native blinking cursor
// (see refreshGrid's doc comment): the cursor's own cell is styled
// distinctly only while the view reports itself focused.
func TestGUIEditorViewCursorStyleOnlyWhenFocused(t *testing.T) {
	v := NewGUIEditorView()
	v.document.resize(10, 3, true)
	v.SetText("AB")
	plain := v.grid.Rows[0].Cells[0].Style.TextColor()

	v.FocusGained()
	focusedColor := v.grid.Rows[0].Cells[0].Style.TextColor()
	if focusedColor == plain {
		t.Fatalf("cursor cell's color unchanged after FocusGained; expected the cursor highlight to apply")
	}

	v.FocusLost()
	if got := v.grid.Rows[0].Cells[0].Style.TextColor(); got != plain {
		t.Fatalf("cursor cell's color still highlighted after FocusLost; expected it to revert to plain text style")
	}
}
