package edit

// gui_windows.go is the second-window half of GUIEditor (Fase 5): the
// GUI side of editor.go's openSecondWindow/activateWindow/
// closeActiveWindowNow/moveDivider and window_differences.go's
// windowDifferences, plus the dispatcher for every command that
// concerns the whole editor rather than one view.
import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/wilsonpilon/goBaDig/internal/man"
)

// runHostCommand runs a command that belongs to the editor as a whole
// - the views hand these over through hostCommand, and the Janela/Ver
// menus call it directly. Unknown ids are ignored, like any key with
// no bound command.
func (e *GUIEditor) runHostCommand(id string) {
	switch id {
	case "file.window":
		e.secondWindowCommand()
	case "file.close-window":
		e.closeWindow()
	case "window.divider-up":
		e.moveDivider(-5)
	case "window.divider-down":
		e.moveDivider(5)
	case "search.differences":
		e.windowDifferences()
	case "view.information":
		e.showInformation()
	case "view.outline":
		e.showOutline()
	case "manual.open":
		e.openManual(man.Index())
	case "help.contextual":
		e.contextualHelp()
	}
}

// secondWindowCommand is "2nd window...": with two windows open it
// switches to the other one; otherwise it asks for a file to open in a
// new second window - the TUI's file.window.
func (e *GUIEditor) secondWindowCommand() {
	if len(e.windows) == 2 {
		other := e.windows[1-e.active]
		e.activate(other)
		other.view.requestFocus()
		return
	}
	if e.window == nil {
		return
	}
	dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			e.setMessage("erro ao abrir: " + err.Error())
			return
		}
		if reader == nil {
			return
		}
		path := reader.URI().Path()
		reader.Close()
		if err := e.openSecondWindow(path); err != nil {
			e.setMessage("erro ao abrir: " + err.Error())
		}
	}, e.window).Show()
}

// openSecondWindow opens path in a new second window (below the first)
// and makes it active; with two windows already open it just loads
// path into the active one.
func (e *GUIEditor) openSecondWindow(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(e.windows) == 2 {
		return e.OpenFile(path)
	}
	e.syncActive()
	win := &guiWindow{view: NewGUIEditorView(), path: path}
	// The print setup is per document; start the new one from the
	// active window's, like the TUI does.
	src, dst := e.view.document, win.view.document
	dst.tabWidth, dst.pageLength = src.tabWidth, src.pageLength
	dst.printTopMargin, dst.printLeftMargin = src.printTopMargin, src.printLeftMargin
	dst.formfeedBetween, dst.formfeedAfter = src.formfeedBetween, src.formfeedAfter
	win.view.SetPath(path)
	win.view.SetDialect(dialectForPath(path))
	win.view.SetText(string(data))
	e.bindView(win)
	e.windows = append(e.windows, win)
	e.rebuildLayout()
	e.activate(win)
	e.setMessage("")
	win.view.requestFocus()
	return nil
}

// closeWindow closes the active window of two, confirming first if it
// has unsaved changes (the TUI's file.close-window).
func (e *GUIEditor) closeWindow() {
	if len(e.windows) != 2 {
		e.setMessage("Nenhuma outra janela esta aberta [file.close-window].")
		return
	}
	e.syncActive()
	if !e.changed || e.window == nil {
		e.closeActiveWindow()
		return
	}
	dialog.ShowConfirm("Fechar janela", "Ha alteracoes nao salvas nesta janela. Fechar sem salvar?", func(ok bool) {
		if ok {
			e.closeActiveWindow()
		}
	}, e.window)
}

// closeActiveWindow drops the active window without asking; the other
// one becomes the only (and active) window.
func (e *GUIEditor) closeActiveWindow() {
	if len(e.windows) != 2 {
		return
	}
	e.syncActive()
	remaining := e.windows[1-e.active]
	e.windows = []*guiWindow{remaining}
	e.active = 0
	e.view, e.path, e.changed = remaining.view, remaining.path, remaining.changed
	e.rebuildLayout()
	e.updateStatus()
	remaining.view.requestFocus()
}

// moveDivider shifts the split by delta percent, within 20-80.
func (e *GUIEditor) moveDivider(delta int) {
	if len(e.windows) != 2 {
		e.setMessage("Abra a segunda janela antes de mover o divisor.")
		return
	}
	next := max(20, min(80, e.divider+delta))
	if next == e.divider {
		return
	}
	e.divider = next
	e.rebuildLayout()
	e.setMessage(fmt.Sprintf("Divisor das janelas: %d%%", e.divider))
}

// windowDifferences moves both windows' cursors to the next place
// their texts differ (starting from each cursor), highlighting it in
// both - search.differences.
func (e *GUIEditor) windowDifferences() bool {
	if len(e.windows) != 2 {
		e.setMessage("Abra a segunda janela antes de comparar [search.differences].")
		return false
	}
	active := e.view.document
	other := e.windows[1-e.active].view
	otherDoc := other.document
	firstOffset, secondOffset, found := firstWindowDifference(
		active.text, otherDoc.text,
		active.byteOffset(active.cursor), otherDoc.byteOffset(otherDoc.cursor),
	)
	if !found {
		e.setMessage("Nenhuma diferenca encontrada [search.differences].")
		return false
	}
	active.setCursor(active.positionAtByte(firstOffset), false)
	active.setSearchMatch(firstOffset, min(len(active.text), firstOffset+1))
	otherDoc.setCursor(otherDoc.positionAtByte(secondOffset), false)
	otherDoc.setSearchMatch(secondOffset, min(len(otherDoc.text), secondOffset+1))
	other.notify(false)
	e.view.notify(false)
	e.setMessage("Ambas as janelas movidas para a proxima diferenca [search.differences].")
	return true
}
