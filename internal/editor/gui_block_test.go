package edit

// Tests for gui_block.go - the pure (dialog-free) halves of each
// block.* command: everything that doesn't need a *fyne.Window (no
// window is ever set on these views, matching the window-is-nil
// no-op precedent gui_editor_test.go already established for
// requestClose). promptBlockIndent/promptBlockOutput/
// confirmDeleteBlock's dialog-opening branches aren't exercised here
// for the same reason.
import "testing"

func TestGUIEditorViewBlockCopyPastesMarkedText(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABCDE")
	v.document.setBlockRange(0, 2) // marks "AB"
	v.document.setCursor(v.document.positionAtByte(5), false)
	v.runBlockCommand("block.copy")
	if got := v.Text(); got != "ABCDEAB" {
		t.Fatalf("after block.copy, Text() = %q, want %q", got, "ABCDEAB")
	}
}

func TestGUIEditorViewBlockMoveMovesMarkedText(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABCDE")
	v.document.setBlockRange(0, 2) // marks "AB"
	v.document.setCursor(v.document.positionAtByte(5), false)
	v.runBlockCommand("block.move")
	if got := v.Text(); got != "CDEAB" {
		t.Fatalf("after block.move, Text() = %q, want %q", got, "CDEAB")
	}
}

func TestGUIEditorViewBlockDeleteDirectRemovesMarkedText(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABCDE")
	v.document.setBlockRange(0, 2) // marks "AB"
	v.runBlockCommand("block.delete-direct")
	if got := v.Text(); got != "CDE" {
		t.Fatalf("after block.delete-direct, Text() = %q, want %q", got, "CDE")
	}
	if _, _, ok := v.document.markedBlock(); ok {
		t.Fatalf("block markers still set after block.delete-direct")
	}
}

func TestGUIEditorViewApplyBlockIndentIndentsMarkedLines(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("AB\nCD")
	v.document.setBlockRange(0, len(v.document.text))
	v.applyBlockIndent("block.indent", 2)
	if got := v.Text(); got != "  AB\n  CD" {
		t.Fatalf("after indenting both lines by 2, Text() = %q, want %q", got, "  AB\n  CD")
	}
}

func TestGUIEditorViewApplyBlockUnindentRemovesLeadingSpaces(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("  AB\n  CD")
	v.document.setBlockRange(0, len(v.document.text))
	v.applyBlockIndent("block.unindent", 2)
	if got := v.Text(); got != "AB\nCD" {
		t.Fatalf("after unindenting both lines by 2, Text() = %q, want %q", got, "AB\nCD")
	}
}

func TestGUIEditorViewBlockMarkLineAndMarkEnd(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABC\nDEF")
	v.runBlockCommand("block.mark-line")
	start, end, ok := v.document.markedBlock()
	if !ok || v.Text()[start:end] != "ABC\n" {
		t.Fatalf("after block.mark-line, marked block = %q, want %q", v.Text()[start:end], "ABC\n")
	}

	v.document.setCursor(v.document.positionAtByte(1), false) // between A and B
	v.runBlockCommand("block.mark-end")
	start, end, ok = v.document.markedBlock()
	if !ok || v.Text()[start:end] != "BC" {
		t.Fatalf("after block.mark-end from offset 1, marked block = %q, want %q", v.Text()[start:end], "BC")
	}
}

func TestGUIEditorViewBlockSetAndRemoveMarkers(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABCDE")
	v.runBlockCommand("block.set")
	if v.document.blockMarkerCount != 1 {
		t.Fatalf("after one block.set, blockMarkerCount = %d, want 1", v.document.blockMarkerCount)
	}
	v.document.setCursor(v.document.positionAtByte(3), false)
	v.runBlockCommand("block.set")
	if _, _, ok := v.document.markedBlock(); !ok {
		t.Fatalf("after two block.set calls, expected a complete marked block")
	}
	v.runBlockCommand("block.remove")
	if v.document.blockMarkerCount != 0 {
		t.Fatalf("after block.remove, blockMarkerCount = %d, want 0", v.document.blockMarkerCount)
	}
}

func TestGUIEditorViewBlockFindMovesCursorToMarker(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("ABCDE")
	v.document.setBlockRange(3, 4)
	v.document.setCursor(documentPosition{}, false)
	v.runBlockCommand("block.find")
	if got := v.document.byteOffset(v.document.cursor); got != 3 {
		t.Fatalf("after block.find, cursor byte offset = %d, want 3", got)
	}
}
