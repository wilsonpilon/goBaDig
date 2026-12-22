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
//
// Since Fase 5 it can also hold a SECOND window (a vertical split, the
// TUI's file.window): each window is a guiWindow - its own view, path
// and dirty flag - and e.view/e.path/e.changed always mirror the
// ACTIVE one (the same swap-in/swap-out the TUI's Editor does in
// activateWindow), so everything written for a single window keeps
// working unchanged.
import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/wilsonpilon/goBaDig/internal/core"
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

// BlockMenu, SearchMenu, PrintMenu, WindowMenu and ViewMenu build the
// cascading fyne.Menus internal/gui/gui.go sets on the window's main
// menu while this editor is showing. Each item dispatches through
// whichever window is ACTIVE when it is clicked (hence the closures:
// a method value like e.view.runBlockCommand would stay bound to the
// first window's view forever) - the same dispatcher the keyboard path
// (gui_view.go's runCommand) already uses, so a command behaves
// identically whether it's reached by key or by menu.
func (e *GUIEditor) BlockMenu() *fyne.Menu {
	return commandMenu("Bloco", menuCommandsFor('B'), func(id string) { e.view.runBlockCommand(id) })
}

func (e *GUIEditor) SearchMenu() *fyne.Menu {
	return commandMenu("Busca", menuCommandsFor('S'), func(id string) { e.view.runSearchCommand(id) })
}

// PrintMenu is the cascading Print menu (Fase 4): the same items as
// the TUI's F6 menu (neMenus['P']), dispatched through the active
// view's runPrintCommand.
func (e *GUIEditor) PrintMenu() *fyne.Menu {
	return commandMenu("Imprimir", menuCommandsFor('P'), func(id string) { e.view.runPrintCommand(id) })
}

// WindowMenu is the second-window menu (Fase 5): open/switch, close,
// and move the divider - the commands the TUI reaches through File
// (F2) and Ctrl-2/Alt-2.
func (e *GUIEditor) WindowMenu() *fyne.Menu {
	var commands []commandSpec
	for _, id := range []string{"file.window", "file.close-window", "window.divider-up", "window.divider-down"} {
		if command, ok := commandByID(id); ok {
			commands = append(commands, command)
		}
	}
	return commandMenu("Janela", commands, e.runHostCommand)
}

// ViewMenu holds the TUI's View items (information, outline) and the
// manual (F1; Shift+F1 for the word under the cursor).
func (e *GUIEditor) ViewMenu() *fyne.Menu {
	commands := append([]commandSpec(nil), menuCommandsFor('V')...)
	manual := commandSpec{id: "manual.open", label: "Abrir manual...", separator: true}
	if command, ok := commandByID("manual.open"); ok {
		manual = command
		manual.separator = true
	}
	commands = append(commands, manual)
	return commandMenu("Ver", commands, e.runHostCommand)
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

// guiWindow is one editing window: its view and that view's file.
type guiWindow struct {
	view    *GUIEditorView
	path    string
	changed bool
}

// GUIEditor is the GUI's text editor: one or two files at a time (a
// vertical split), a toolbar with Salvar/Compilar/Voltar and a status
// line - see gui_view.go's own doc comment for what each window's view
// does and does not do.
type GUIEditor struct {
	window  fyne.Window
	view    *GUIEditorView // the active window's view
	status  *widget.Label
	message *widget.Label

	onClose   func()
	onCompile func(path string) (string, error)

	// Set by SetExecute: the Executar button's run function, the
	// per-file emulator list, and the chooser showing it.
	onExecute   func(path, backend string) (string, error)
	backendsFor func(path string) []string
	backend     *widget.Select

	path    string // the active window's file
	changed bool   // ...and its dirty flag

	windows []*guiWindow
	active  int
	divider int // top window's share of the split, percent (20-80)
	body    *fyne.Container

	manual *manualViewer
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
	first := &guiWindow{view: NewGUIEditorView()}
	e := &GUIEditor{
		window:    w,
		view:      first.view,
		status:    widget.NewLabel(""),
		message:   widget.NewLabel(""),
		onClose:   onClose,
		onCompile: onCompile,
		windows:   []*guiWindow{first},
		divider:   50,
		body:      container.NewStack(),
		backend:   widget.NewSelect(nil, nil),
	}
	e.backend.PlaceHolder = "Emulador"
	e.backend.Hide()
	e.bindView(first)
	e.rebuildLayout()
	e.updateStatus()
	return e
}

// bindView wires one window's view to this editor: edits mark that
// window dirty, focusing a window makes it the active one, and the
// whole-editor commands (second window, manual, outline...) come back
// through hostCommand.
func (e *GUIEditor) bindView(win *guiWindow) {
	v := win.view
	v.SetCallbacks(func() { e.windowChanged(win) }, e.onMoved)
	v.SetWindow(e.window)
	v.SetNotice(e.setMessage)
	v.hostCommand = e.runHostCommand
	v.focusGained = func() { e.activate(win) }
}

func (e *GUIEditor) activeWindow() *guiWindow { return e.windows[e.active] }

// syncActive copies the mirrored path/changed fields into the active
// window (they are the working copy while it is active).
func (e *GUIEditor) syncActive() {
	win := e.activeWindow()
	win.path, win.changed = e.path, e.changed
}

// activate makes win the active window.
func (e *GUIEditor) activate(win *guiWindow) {
	index := -1
	for i, w := range e.windows {
		if w == win {
			index = i
		}
	}
	if index < 0 || index == e.active {
		return
	}
	e.syncActive()
	e.active = index
	e.view, e.path, e.changed = win.view, win.path, win.changed
	e.refreshBackends()
	e.updateStatus()
}

// rebuildLayout puts the window(s) in the body: the single view, or a
// vertical split at the divider position.
func (e *GUIEditor) rebuildLayout() {
	if len(e.windows) == 1 {
		e.body.Objects = []fyne.CanvasObject{e.windows[0].view}
	} else {
		split := container.NewVSplit(e.windows[0].view, e.windows[1].view)
		split.SetOffset(float64(e.divider) / 100)
		e.body.Objects = []fyne.CanvasObject{split}
	}
	e.body.Refresh()
}

// OpenFile loads path's contents into the active window and picks its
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
	e.syncActive()
	e.setMessage("")
	e.refreshBackends()
	e.updateStatus()
	return nil
}

// Save writes the active window's text back to its path. A no-op (not
// an error) when nothing has been opened in it yet.
func (e *GUIEditor) Save() error {
	if e.path == "" {
		return nil
	}
	if err := os.WriteFile(e.path, []byte(e.view.Text()), 0o644); err != nil {
		return err
	}
	e.changed = false
	e.syncActive()
	e.updateStatus()
	return nil
}

// windowChanged is a window's "text mutated" callback: that window is
// dirty, and, if it is the active one, so is the mirrored flag.
func (e *GUIEditor) windowChanged(win *guiWindow) {
	win.changed = true
	if win == e.activeWindow() {
		e.changed = true
	}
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
	which := ""
	if len(e.windows) == 2 {
		which = fmt.Sprintf("   [janela %d/2]", e.active+1)
	}
	e.status.SetText(fmt.Sprintf("%s%s   Lin %d, Col %d   %s%s", name, dirty, e.view.CursorLine(), e.view.CursorColumn(), mode, which))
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
	e.view.clearError()
	msg, err := e.onCompile(e.path)
	if err != nil {
		e.reportCompileError("erro ao compilar", err)
		return
	}
	e.setMessage(msg)
}

// reportCompileError shows a failure of the compile/execute run. One that points at a
// line of the file being edited (core.ErrorLocation) moves the cursor
// there and highlights the line, with the line/column and message in
// the message bar; one inside an INCLUDEd file names that file; the
// rest (a missing tool, a failed external compiler, ...) is shown as
// plain text.
func (e *GUIEditor) reportCompileError(prefix string, err error) {
	loc, ok := core.ErrorLocation(err)
	switch {
	case ok && sameFile(loc.File, e.path):
		e.view.showErrorAt(loc.Line, loc.Column)
		e.setMessage(fmt.Sprintf("erro na linha %d, coluna %d: %s", loc.Line, loc.Column, loc.Message))
	case ok:
		e.setMessage(fmt.Sprintf("erro em %s, linha %d, coluna %d: %s", filepath.Base(loc.File), loc.Line, loc.Column, loc.Message))
	default:
		e.setMessage(prefix + ": " + err.Error())
	}
}

// ShowErrorAt moves the cursor of the active window to a compile error
// (1-based line/column) and highlights the line - how the file
// manager's "Abrir no editor" lands on the problem.
func (e *GUIEditor) ShowErrorAt(line, column int) {
	e.view.showErrorAt(line, column)
	e.setMessage(fmt.Sprintf("erro na linha %d, coluna %d", line, column))
}

// sameFile is sameEditorPath after making both paths absolute - the
// compiler reports the absolute path of the file it read, the editor
// may hold a relative one.
func sameFile(a, b string) bool {
	if abs, err := filepath.Abs(a); err == nil {
		a = abs
	}
	if abs, err := filepath.Abs(b); err == nil {
		b = abs
	}
	return sameEditorPath(a, b)
}

// SetExecute enables the Executar button and the emulator chooser next
// to it: run(path, backend) compiles and opens path in that emulator
// ("" = the dialect's default) and returns a one-line result;
// backendsFor lists the emulators valid for path (internal/dialect's
// EmulatorBackends), empty when there is none (an .asm file).
func (e *GUIEditor) SetExecute(run func(path, backend string) (string, error), backendsFor func(path string) []string) {
	e.onExecute = run
	e.backendsFor = backendsFor
	e.refreshBackends()
}

// refreshBackends refills the emulator chooser for the active file,
// keeping the current pick if it is still valid; the chooser is hidden
// when the file has no emulator.
func (e *GUIEditor) refreshBackends() {
	var names []string
	if e.backendsFor != nil && e.path != "" {
		names = e.backendsFor(e.path)
	}
	current := e.backend.Selected
	e.backend.Options = names
	if len(names) == 0 {
		e.backend.ClearSelected()
		e.backend.Hide()
		return
	}
	if !slices.Contains(names, current) {
		current = names[0]
	}
	e.backend.SetSelected(current)
	e.backend.Show()
}

func (e *GUIEditor) executeClicked() {
	if e.path == "" {
		e.setMessage("nada para executar")
		return
	}
	if e.onExecute == nil {
		e.setMessage("execucao nao disponivel")
		return
	}
	if err := e.Save(); err != nil {
		e.setMessage("erro ao salvar: " + err.Error())
		return
	}
	e.view.clearError()
	msg, err := e.onExecute(e.path, e.backend.Selected)
	if err != nil {
		e.reportCompileError("erro ao executar", err)
		return
	}
	e.setMessage(msg)
}

// anyChanged reports whether any window has unsaved changes.
func (e *GUIEditor) anyChanged() bool {
	e.syncActive()
	for _, win := range e.windows {
		if win.changed {
			return true
		}
	}
	return false
}

// requestClose confirms discarding unsaved changes (in either window)
// before calling onClose, which first drops the second window so the
// editor is back to its single-window state for the next file.
func (e *GUIEditor) requestClose() {
	if !e.anyChanged() {
		e.closeEditor()
		return
	}
	dialog.ShowConfirm("Fechar editor", "Ha alteracoes nao salvas. Fechar sem salvar?", func(ok bool) {
		if ok {
			e.closeEditor()
		}
	}, e.window)
}

func (e *GUIEditor) closeEditor() {
	if len(e.windows) == 2 {
		e.closeActiveWindow()
	}
	e.onClose()
}

// Content builds the widget tree: a button row and message line on
// top, the status line on the bottom, the editing surface (one window
// or the split) filling the rest - call once per GUIEditor and place
// the result in a window (or swap it in, as internal/gui/gui.go does).
func (e *GUIEditor) Content() fyne.CanvasObject {
	buttons := container.NewHBox(
		widget.NewButton("Salvar", e.saveClicked),
		widget.NewButton("Compilar", e.compileClicked),
		widget.NewButton("Executar", e.executeClicked),
		e.backend,
		widget.NewButton("Voltar", e.requestClose),
	)
	top := container.NewVBox(buttons, e.message)
	return container.NewBorder(top, e.status, nil, nil, e.body)
}
