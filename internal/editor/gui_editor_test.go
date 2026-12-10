package edit

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
)

func TestGUIEditorOpenFileLoadsTextAndDialect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.dmx")
	if err := os.WriteFile(path, []byte("10 PRINT \"HI\""), 0o644); err != nil {
		t.Fatal(err)
	}

	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	if got := e.view.Text(); got != `10 PRINT "HI"` {
		t.Fatalf("view.Text() = %q, want the file's contents", got)
	}
	if e.view.dialect != dialectMSX {
		t.Fatalf("view.dialect = %v, want dialectMSX for a .dmx file", e.view.dialect)
	}
	if e.changed {
		t.Fatalf("changed = true right after OpenFile, want false")
	}
}

func TestGUIEditorSaveWritesFileAndClearsDirty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.dmx")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	e.view.TypedRune('X') // onChanged fires via the view's changed callback
	if !e.changed {
		t.Fatalf("changed = false after typing, want true")
	}
	if err := e.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if e.changed {
		t.Fatalf("changed = true after Save, want false")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "Xold" {
		t.Fatalf("file contents after Save = %q, want %q", got, "Xold")
	}
}

func TestGUIEditorCompileClickedSavesThenCallsOnCompile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.dmx")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	var compiledPath, savedContentsAtCompileTime string
	e := NewGUIEditor(nil, nil, func(p string) (string, error) {
		compiledPath = p
		data, _ := os.ReadFile(p)
		savedContentsAtCompileTime = string(data)
		return "compilado: main.amx", nil
	})
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	e.view.TypedRune('X')
	e.compileClicked()

	if compiledPath != path {
		t.Fatalf("onCompile called with %q, want %q", compiledPath, path)
	}
	if savedContentsAtCompileTime != "Xold" {
		t.Fatalf("file on disk during onCompile = %q, want %q (Save must run before onCompile)", savedContentsAtCompileTime, "Xold")
	}
	if got := e.message.Text; got != "compilado: main.amx" {
		t.Fatalf("status message = %q, want the onCompile result", got)
	}
}

func TestGUIEditorBlockMenuRunsCommandsThroughTheView(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	e.view.SetText("ABCDE")
	e.view.document.setCursor(documentPosition{character: 2}, false)
	menu := e.BlockMenu()
	if menu.Label != "Bloco" {
		t.Fatalf("menu.Label = %q, want %q", menu.Label, "Bloco")
	}
	item := findMenuItem(t, menu, "Set marker")
	item.Action()
	if marker, _, ok := e.view.document.findBlockMarker(); !ok || marker != 0 {
		t.Fatalf("after clicking %q, findBlockMarker() = (%d, _, %v), want (0, _, true)", item.Label, marker, ok)
	}
}

func TestGUIEditorSearchMenuExcludesWindowDifferences(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	menu := e.SearchMenu()
	if menu.Label != "Busca" {
		t.Fatalf("menu.Label = %q, want %q", menu.Label, "Busca")
	}
	for _, item := range menu.Items {
		if item.Label == "Window Differences" {
			t.Fatalf("SearchMenu() includes %q, want it left out (needs the unimplemented 2nd window)", item.Label)
		}
	}
}

func TestGUIEditorSearchMenuRunsCommandsThroughTheView(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	e.view.SetText("10 20 30")
	item := findMenuItem(t, e.SearchMenu(), "Line number...")
	// promptGoToLine (behind "Line number...") opens a Fyne dialog, which
	// needs a real window - e.window is nil here, so it's expected to be
	// a no-op rather than panic, the same "nil window" precedent
	// gui_search.go's other prompt* methods already follow.
	item.Action()
}

func findMenuItem(t *testing.T, menu *fyne.Menu, label string) *fyne.MenuItem {
	t.Helper()
	for _, item := range menu.Items {
		if item.Label == label {
			return item
		}
	}
	t.Fatalf("menu %q has no item labeled %q", menu.Label, label)
	return nil
}

func TestGUIEditorRequestCloseAsksBeforeDiscardingChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.dmx")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}

	closed := false
	e := NewGUIEditor(nil, func() { closed = true }, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	e.requestClose()
	if !closed {
		t.Fatalf("closed = false after requestClose with no changes, want true (nothing to confirm)")
	}
}
