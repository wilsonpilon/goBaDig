package gui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	edit "github.com/wilsonpilon/goBaDig/internal/editor"
)

// TestGobadigMenuIncludesBlockAndSearchOnlyWithAnEditor is the
// regression test for the cascading menu bar that replaced the
// earlier "Bloco" button (a dialog.NewCustom list, not a real
// fyne.Menu): gobadigMenu must show only the three app-level menus
// while editor is nil (the FileManager is showing), and insert the
// editor's own Block/Search menus between File and Setup once an
// editor exists (showEditor in Run, gui.go).
func TestGobadigMenuIncludesBlockAndSearchOnlyWithAnEditor(t *testing.T) {
	a := fyne.CurrentApp()
	store := newGUITestStore(t)
	label := widget.NewLabel("")

	withoutEditor := gobadigMenu(a, nil, store, label, nil)
	if got, want := menuLabels(withoutEditor), []string{"File", "Setup", "Help"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("menu labels without an editor = %v, want %v", got, want)
	}

	editor := edit.NewGUIEditor(nil, nil, nil)
	withEditor := gobadigMenu(a, nil, store, label, editor)
	if got, want := menuLabels(withEditor), []string{"File", "Bloco", "Busca", "Imprimir", "Janela", "Ver", "Setup", "Help"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("menu labels with an editor = %v, want %v", got, want)
	}
}

func menuLabels(menu *fyne.MainMenu) []string {
	labels := make([]string, len(menu.Items))
	for i, m := range menu.Items {
		labels[i] = m.Label
	}
	return labels
}
