package edit

// GUIEditor (this file) wraps GUIEditorView (gui_view.go) with the
// thin file-handling/toolbar/status chrome a standalone editor needs:
// open/save a path, a line/column/mode status line, and a Compilar
// button that saves and hands the path to a caller-supplied compile
// function - the same three-point wiring internal/filemanager already
// uses for the TUI's own embedded editor (NewFileManager(..,
// onOpenInEditor, onClose), the editor's own onClose) and
// internal/gui/filemanager.go now mirrors for this GUI editor:
// internal/gui owns both the FileManager and this GUIEditor and
// switches the window's content between them - see that package's
// gui.go for the wiring, kept out of this package so internal/editor
// never has to import internal/gui (the dependency already runs the
// other way: internal/editor has no notion of a file manager, project
// store or compiler at all, only a path string and two callbacks).
import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// menuCommandsFor returns one of neMenus' own menus (by its mnemonic
// key) as-is - e.g. 'B' for Block, 'S' for Search - so the GUI's own
// cascading menus (BlockMenu/SearchMenu below) show the exact same
// items/labels/order as the TUI's F3/F5 menus, from the same table,
// instead of maintaining a second list that could drift out of sync.
func menuCommandsFor(key rune) []commandSpec {
	for _, m := range neMenus {
		if m.key == key {
			return m.items
		}
	}
	return nil
}

// BlockMenu and SearchMenu build the cascading fyne.Menu internal/gui/
// gui.go sets on the window's main menu while this editor is showing,
// replacing Fase 2's original "Bloco" button (which opened a plain
// widget.List in a dialog.NewCustom - a pop-up, not a real cascading
// menu). Each item dispatches through GUIEditorView's own
// runBlockCommand/runSearchCommand - the same dispatcher the keyboard
// path (gui_view.go's runCommand) already uses - so a command behaves
// identically whether it's reached by key or by this menu.
// search.differences is left out of SearchMenu: it needs the second
// window (Fase 5, not implemented yet).
func (e *GUIEditor) BlockMenu() *fyne.Menu {
	return commandMenu("Bloco", menuCommandsFor('B'), e.view.runBlockCommand)
}

func (e *GUIEditor) SearchMenu() *fyne.Menu {
	all := menuCommandsFor('S')
	commands := make([]commandSpec, 0, len(all))
	for _, c := range all {
		if c.id == "search.differences" {
			continue
		}
		commands = append(commands, c)
	}
	return commandMenu("Busca", commands, e.view.runSearchCommand)
}

// PrintMenu is the cascading Print menu (Fase 4): the same items as
// the TUI's F6 menu (neMenus['P']), dispatched through the view's own
// runPrintCommand.
func (e *GUIEditor) PrintMenu() *fyne.Menu {
	return commandMenu("Imprimir", menuCommandsFor('P'), e.view.runPrintCommand)
}

// commandMenu turns a neMenus slice into a cascading fyne.Menu, one
// fyne.NewMenuItemSeparator preceding any item whose own separator
// field is true - the same "divider drawn before this item" semantics
// editor.go's own editorDropdown.Draw already gives that field.
func commandMenu(label string, commands []commandSpec, run func(id string)) *fyne.Menu {
	items := make([]*fyne.MenuItem, 0, len(commands))
	for _, c := range commands {
		if c.separator && len(items) > 0 {
			items = append(items, fyne.NewMenuItemSeparator())
		}
		id := c.id
		items = append(items, fyne.NewMenuItem(c.label, func() { run(id) }))
	}
	return fyne.NewMenu(label, items...)
}

// GUIEditor is the GUI's standalone text editor: one file at a time,
// no menus/split window/search yet - see gui_view.go's own doc
// comment for the full phase-1 scope this still leaves out.
type GUIEditor struct {
	window  fyne.Window
	view    *GUIEditorView
	status  *widget.Label
	message *widget.Label

	onClose   func()
	onCompile func(path string) (string, error)

	path    string
	changed bool
}

// NewGUIEditor builds an empty, ready-to-show editor. onClose is
// called when the user asks to go back (the "Voltar" button) - the
// caller is expected to switch the window's content back to whatever
// it was showing before, exactly like internal/filemanager's own
// onClose contract. onCompile, if not nil, backs the "Compilar"
// button: given the (already saved) open file's path, it compiles it
// and returns the same kind of one-line result message internal/gui/
// filemanager.go's own compileOneFile does, or an error.
func NewGUIEditor(w fyne.Window, onClose func(), onCompile func(path string) (string, error)) *GUIEditor {
	if onClose == nil {
		onClose = func() {}
	}
	e := &GUIEditor{
		window:    w,
		view:      NewGUIEditorView(),
		status:    widget.NewLabel(""),
		message:   widget.NewLabel(""),
		onClose:   onClose,
		onCompile: onCompile,
	}
	e.view.SetCallbacks(e.onChanged, e.onMoved)
	e.view.SetWindow(w)
	e.view.SetNotice(e.setMessage)
	e.updateStatus()
	return e
}

// OpenFile loads path's contents into the editor and picks its
// syntax-highlighting dialect from its extension (syntax.go's
// dialectForPath) - the GUI equivalent of internal/editor's own
// Editor.OpenFile, which internal/filemanager's onOpenInEditor
// callback already calls for the TUI.
func (e *GUIEditor) OpenFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	e.path = path
	e.view.SetPath(path)
	e.view.SetDialect(dialectForPath(path))
	e.view.SetText(string(data))
	e.changed = false
	e.setMessage("")
	e.updateStatus()
	return nil
}

// Save writes the editor's current text back to the open path. A no-
// op (not an error) when nothing has been opened yet.
func (e *GUIEditor) Save() error {
	if e.path == "" {
		return nil
	}
	if err := os.WriteFile(e.path, []byte(e.view.Text()), 0o644); err != nil {
		return err
	}
	e.changed = false
	e.updateStatus()
	return nil
}

func (e *GUIEditor) onChanged() {
	e.changed = true
	e.updateStatus()
}

func (e *GUIEditor) onMoved() {
	e.updateStatus()
}

func (e *GUIEditor) setMessage(text string) {
	e.message.SetText(text)
}

func (e *GUIEditor) updateStatus() {
	mode := "Insert"
	if e.view.Over() {
		mode = "Overstrike"
	}
	name := e.path
	dirty := ""
	if name == "" {
		name = "Sem nome"
	} else if e.changed {
		dirty = " *"
	}
	e.status.SetText(fmt.Sprintf("%s%s   Lin %d, Col %d   %s", name, dirty, e.view.CursorLine(), e.view.CursorColumn(), mode))
}

func (e *GUIEditor) saveClicked() {
	if err := e.Save(); err != nil {
		e.setMessage("erro ao salvar: " + err.Error())
		return
	}
	e.setMessage("salvo: " + e.path)
}

func (e *GUIEditor) compileClicked() {
	if e.path == "" {
		e.setMessage("nada para compilar")
		return
	}
	if err := e.Save(); err != nil {
		e.setMessage("erro ao salvar: " + err.Error())
		return
	}
	if e.onCompile == nil {
		e.setMessage("compilacao nao disponivel")
		return
	}
	msg, err := e.onCompile(e.path)
	if err != nil {
		e.setMessage("erro ao compilar: " + err.Error())
		return
	}
	e.setMessage(msg)
}

// requestClose confirms discarding unsaved changes before calling
// onClose - the only close-confirmation flow this phase has (no File
// menu, no Escape handling yet; see gui_view.go's own scope note).
func (e *GUIEditor) requestClose() {
	if !e.changed {
		e.onClose()
		return
	}
	dialog.ShowConfirm("Fechar editor", "Ha alteracoes nao salvas. Fechar sem salvar?", func(ok bool) {
		if ok {
			e.onClose()
		}
	}, e.window)
}

// Content builds the widget tree: a button row and message line on
// top, the status line on the bottom, the editing surface filling the
// rest - call once per GUIEditor and place the result in a window (or
// swap it in, as internal/gui/gui.go does).
func (e *GUIEditor) Content() fyne.CanvasObject {
	buttons := container.NewHBox(
		widget.NewButton("Salvar", e.saveClicked),
		widget.NewButton("Compilar", e.compileClicked),
		widget.NewButton("Voltar", e.requestClose),
	)
	top := container.NewVBox(buttons, e.message)
	return container.NewBorder(top, e.status, nil, nil, e.view)
}
