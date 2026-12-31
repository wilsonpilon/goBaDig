// Package filemanager implements a two-panel, Norton-Commander-style
// file manager for the TUI: browse the local filesystem in two side-
// by-side panels, open a file in the embedded WibEdit editor, compile
// or execute a BASIC source file through internal/dialect, do basic
// file operations (copy/move/mkdir/delete), and create or reopen a
// goBaDig "project" (internal/config's projects table).
//
// Modeled on internal/editor's own shape: FileManager embeds
// *tview.Pages (its "main" page plus any dialog overlay), is built
// with NewFileManager(app, store, colors, onOpenInEditor, onClose),
// and exposes a Capture method for internal/tui's input-routing
// switch - the same three-point wiring already used for the editor.
//
// Unlike the embedded WibEdit editor (which keeps its own, theme-
// independent chrome), the file manager renders with the TUI's
// active theme (see Colors) - internal/tui passes the current
// palette in at construction and calls SetColors again whenever the
// user picks a new theme via Setup > Install.
package filemanager

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/wilsonpilon/goBaDig/internal/config"
)

// FileManager is a full-screen TUI component: two directory panels,
// a status bar showing the available shortcuts and the last action's
// result, and its own dialog overlays (new project, project list,
// confirmations) layered on top via its embedded *tview.Pages.
type FileManager struct {
	*tview.Pages

	app            *tview.Application
	store          *config.Store
	onOpenInEditor func(path string)
	onClose        func()

	panels     [2]*panel
	active     int
	status     *tview.TextView
	colors     Colors
	dialogOpen bool
	helpGroup  int
}

// statusHelpGroups splits the full shortcut list into pages that F12
// cycles through, one page shown at a time - the status bar got too
// crowded to show everything at once (the original, single-line
// statusHelp below was it, kept as the default/first page). XTree's
// own trick of switching the hint line by which modifier key (Ctrl/
// Shift/Alt) is currently held down doesn't translate to a terminal
// program: terminals only report a modifier combined with another
// key, never a bare Ctrl/Shift/Alt press by itself, so there is no
// event to react to. F12 (not F1 - already "ajuda" in WibEdit) is a
// manual substitute: same effect (less clutter, more atalhos
// reachable), explicit key instead of a modifier state.
var statusHelpGroups = []string{
	statusHelp,
	" F3 Arquivo  F4 Edita  F5 Copia  F6 Move  F7 Dir  F8 Apaga  F12 Mais",
	// Ctrl+N/Ctrl+P spelled out in full (not abbreviated to "Prj") - the
	// user found "Projeto"/"Projetos" alone ambiguous at a glance (which
	// one creates, which one lists?), reported together with the wrap bug
	// above since a truncated "Ctrl+P Projetos" and "Ctrl+N Projeto" read
	// even more alike than the full labels do.
	" F2 Compila  F9 Executa  Ctrl+N Novo Projeto  Ctrl+P Listar Projetos  F12 Mais",
}

const statusHelp = " Tab Painel  Enter/Backspace Navega  Insert Marca  Esc Fecha  F12 Mais"

// statusHelpText returns the shortcut-list page currently selected by
// F12 - see statusHelpGroups.
func (fm *FileManager) statusHelpText() string {
	return statusHelpGroups[fm.helpGroup]
}

// NewFileManager builds a ready-to-show file manager starting both
// panels at the current working directory. colors is the palette to
// render with (see Colors) - pass DefaultColors() where no theme is
// available. onOpenInEditor is called with the path of a file the
// user chose to edit (F4) - the caller (internal/tui) is expected to
// hand it to the already-embedded WibEdit editor and switch pages to
// it, exactly like the Editor menu already does. onClose is called
// when the user asks to leave the file manager (Esc/F10).
func NewFileManager(app *tview.Application, store *config.Store, colors Colors, onOpenInEditor func(path string), onClose func()) *FileManager {
	if onOpenInEditor == nil {
		onOpenInEditor = func(string) {}
	}
	if onClose == nil {
		onClose = func() {}
	}
	fm := &FileManager{
		Pages:          tview.NewPages(),
		app:            app,
		store:          store,
		onOpenInEditor: onOpenInEditor,
		onClose:        onClose,
		colors:         colors,
	}
	fm.panels[0] = newPanel(colors)
	fm.panels[1] = newPanel(colors)
	start, err := os.Getwd()
	if err != nil {
		start = "."
	}
	_ = fm.panels[0].load(start)
	_ = fm.panels[1].load(start)

	// SetWrap(false): the TUI's own bars (tui.go's titleBar/bar/statusBar)
	// already disable wrap for exactly this reason - without it, tview
	// tries to word-wrap this single-row box's text as if it had room for
	// a second line, which it never gets to draw. The user reported the
	// visible result directly: shortcut labels getting cut off oddly or
	// appearing "glued together" into one word, which is wrapping
	// collapsing the double-space between two labels at the line break it
	// computed internally rather than this box ever actually clipping
	// cleanly at its own right edge.
	fm.status = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	fm.setStatus(fm.statusHelpText())

	// Reset the status bar back to the shortcut list whenever the
	// user moves the selection - the fix for a bug reported directly
	// by the user: "a linha de status ainda não está sendo atualizada
	// a cada opção usada, algumas alteram a barra de status e a mesma
	// não volta". Arrow-key navigation within a panel is handled
	// entirely by tview.Table's own InputHandler (Up/Down/PageUp/
	// PageDown aren't in Capture's switch below, so they never reach
	// this component's own code at all) - this was the one case that
	// could leave a stale action message (e.g. "compilado: ...")
	// on screen indefinitely, since only Enter/Backspace (navigating
	// a directory) explicitly reset it. Safe to fire unconditionally
	// on every selection change, including the ones every action
	// below triggers itself via reload()/load(): each action's own
	// final setStatus call always runs AFTER its reload/load, so it
	// overwrites this reset right back to the action's own message.
	for _, p := range fm.panels {
		p.table.SetSelectionChangedFunc(func(row, column int) {
			fm.setStatus(fm.statusHelpText())
		})
	}

	body := tview.NewFlex().
		AddItem(fm.panels[0].table, 0, 1, true).
		AddItem(fm.panels[1].table, 0, 1, false)
	root := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true).
		AddItem(fm.status, 1, 0, false)
	fm.AddPage("main", root, true, true)
	fm.applyColors(colors)
	fm.setActive(0)
	return fm
}

// SetColors restyles an already-built file manager - called by
// internal/tui right after the user applies a new theme in
// Setup > Install, so the file manager stays consistent with the
// rest of the TUI without needing to be reopened.
func (fm *FileManager) SetColors(colors Colors) {
	fm.applyColors(colors)
	fm.panels[0].applyColors(colors)
	fm.panels[1].applyColors(colors)
	fm.setActive(fm.active)
}

func (fm *FileManager) applyColors(colors Colors) {
	fm.colors = colors
	fm.status.SetBackgroundColor(colors.StatusBg)
	fm.status.SetTextColor(colors.StatusFg)
}

// setStatus shows text in the status bar. Escaped here, once, for
// every caller: a status message frequently embeds a path or error
// text (os errors routinely quote the path that failed), which is
// arbitrary, uncontrolled text - see entryLabel in panel.go for the
// bug this exact pattern caused when left unescaped (tview's print
// functions treat "[...]" as an attempted style tag and silently
// drop it instead of printing it).
func (fm *FileManager) setStatus(text string) {
	fm.status.SetText(tview.Escape(text))
}

func (fm *FileManager) setActive(i int) {
	fm.active = i
	for idx, p := range fm.panels {
		if idx == i {
			p.table.SetBorderColor(fm.colors.ActiveBorder)
		} else {
			p.table.SetBorderColor(fm.colors.InactiveBorder)
		}
	}
	fm.app.SetFocus(fm.panels[i].table)
}

func (fm *FileManager) current() *panel { return fm.panels[fm.active] }
func (fm *FileManager) other() *panel   { return fm.panels[1-fm.active] }

// Capture is this component's key-routing hook, called from
// internal/tui's own app.SetInputCapture switch whenever the file
// manager page is the front page - same contract as editor.Editor's
// own Capture method.
func (fm *FileManager) Capture(event *tcell.EventKey) *tcell.EventKey {
	if fm.dialogOpen {
		return event
	}
	switch event.Key() {
	case tcell.KeyTab:
		fm.setActive(1 - fm.active)
		return nil
	case tcell.KeyEsc, tcell.KeyF10:
		fm.onClose()
		return nil
	case tcell.KeyEnter:
		fm.enterSelected()
		return nil
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		fm.goUp()
		return nil
	case tcell.KeyInsert:
		fm.current().toggleMark()
		return nil
	case tcell.KeyF2:
		fm.compileSelected()
		return nil
	case tcell.KeyF3:
		fm.promptNewFile()
		return nil
	case tcell.KeyF4:
		fm.editSelected()
		return nil
	case tcell.KeyF5:
		fm.copySelected()
		return nil
	case tcell.KeyF6:
		fm.moveSelected()
		return nil
	case tcell.KeyF7:
		fm.promptMkdir()
		return nil
	case tcell.KeyF8:
		fm.promptDelete()
		return nil
	case tcell.KeyF9:
		fm.executeSelected()
		return nil
	case tcell.KeyCtrlN:
		fm.promptNewProject()
		return nil
	case tcell.KeyCtrlP:
		fm.promptProjectList()
		return nil
	case tcell.KeyF12:
		fm.helpGroup = (fm.helpGroup + 1) % len(statusHelpGroups)
		fm.setStatus(fm.statusHelpText())
		return nil
	}
	return event
}

func (fm *FileManager) enterSelected() {
	p := fm.current()
	e, ok := p.selected()
	if !ok || !e.isDir {
		return
	}
	var next string
	if e.isParent() {
		next = filepath.Dir(p.dir)
	} else {
		next = filepath.Join(p.dir, e.name)
	}
	// No explicit fm.setStatus(statusHelp) needed on success: p.load
	// re-renders and re-selects row 0, which fires the
	// SetSelectionChangedFunc reset registered in NewFileManager.
	if err := p.load(next); err != nil {
		fm.setStatus(fmt.Sprintf(" erro: %v", err))
	}
}

func (fm *FileManager) goUp() {
	p := fm.current()
	parent := filepath.Dir(p.dir)
	if parent == p.dir {
		return
	}
	if err := p.load(parent); err != nil {
		fm.setStatus(fmt.Sprintf(" erro: %v", err))
	}
}
