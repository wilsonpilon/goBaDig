package filemanager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/wilsonpilon/goBaDig/internal/chrome"
	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/dialect"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

// projectExtensions maps each known project dialect to the source
// file extension internal/dialect dispatches on, for the optional
// starter file a new project can be created with.
var projectExtensions = map[string]string{
	options.CategoryMSX:        ".dmx",
	options.CategoryZX81:       ".dzx",
	options.CategoryZXSpectrum: ".dzs",
}

var projectDialectLabels = []struct {
	id    string
	label string
}{
	{options.CategoryMSX, "MSX"},
	{options.CategoryZX81, "ZX81"},
	{options.CategoryZXSpectrum, "ZX Spectrum"},
}

func (fm *FileManager) newDialogWindow(form *tview.Form, icon, title string, rows int) *tview.Grid {
	colors := fm.colors
	form.SetBorder(true)
	form.SetBorderColor(colors.DialogBorder)
	chrome.WindowChrome(form.Box, icon, title, colors.DialogText)
	form.SetBackgroundColor(colors.DialogBackground)
	form.SetFieldBackgroundColor(tcell.ColorWhite)
	form.SetFieldTextColor(tcell.ColorBlack)
	form.SetLabelColor(colors.DialogText)
	form.SetButtonBackgroundColor(colors.DialogBorder)
	form.SetButtonTextColor(tcell.ColorBlack)
	form.SetButtonsAlign(tview.AlignRight)
	// SetBackgroundColor on Grid must stay on its own statement - see
	// the IMPORTANT comment on internal/tui's showThemePicker: chained
	// onto NewGrid()/AddItem(), it silently downgrades the chain's
	// result to a plain *tview.Box, so nothing ever draws the grid's
	// children.
	window := tview.NewGrid().SetRows(0, rows, 0).SetColumns(0, 60, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	// Fixed blue backdrop around the centered form, matching the
	// margin color internal/tui's own showThemePicker/
	// showOptionsPanel dialogs use (colors.desktopBg there) - that
	// margin is the TUI's desktop color, which is itself fixed, not
	// theme-driven (see paletteFor in tui.go).
	window.SetBackgroundColor(tcell.ColorBlue)
	return window
}

func (fm *FileManager) openDialog(name string, primitive tview.Primitive, focus tview.Primitive) {
	fm.dialogOpen = true
	fm.AddPage(name, primitive, true, true)
	fm.app.SetFocus(focus)
}

func (fm *FileManager) closeDialog(name string) {
	fm.RemovePage(name)
	fm.dialogOpen = false
	fm.app.SetFocus(fm.current().table)
}

// confirm shows a Yes/No modal and calls onYes only if the user
// confirms - used for the two actions that change or remove existing
// files (move, delete).
func (fm *FileManager) confirm(text string, onYes func()) {
	colors := fm.colors
	modal := tview.NewModal().SetText(text).AddButtons([]string{"Sim", "Nao"})
	modal.SetBackgroundColor(colors.DialogBackground)
	modal.SetTextColor(colors.DialogText)
	modal.SetButtonBackgroundColor(colors.DialogBorder)
	modal.SetButtonTextColor(tcell.ColorBlack)
	chrome.AttachShadow(modal.Box)
	modal.SetDoneFunc(func(_ int, label string) {
		fm.closeDialog("confirm")
		if label == "Sim" {
			onYes()
		}
	})
	fm.openDialog("confirm", modal, modal)
}

func (fm *FileManager) promptMkdir() {
	form := tview.NewForm()
	form.AddInputField("Nome do diretorio", "", 40, nil, nil)
	form.AddButton("Criar", func() {
		name := form.GetFormItemByLabel("Nome do diretorio").(*tview.InputField).GetText()
		fm.closeDialog("mkdir")
		fm.mkdir(name)
	})
	form.AddButton("Cancelar", func() { fm.closeDialog("mkdir") })
	form.SetCancelFunc(func() { fm.closeDialog("mkdir") })
	window := fm.newDialogWindow(form, chrome.IconFolder, "Novo Diretorio", 7)
	fm.openDialog("mkdir", window, form)
}

// promptNewProject implements Ctrl+N: name + parent folder (defaults
// to the active panel's current directory) + dialect. Per-project
// settings beyond name/path/dialect are deliberately not part of this
// dialog (confirmed with the user).
//
// "Pasta" is the PARENT location, not the project's own folder:
// createProject below always creates a new subfolder named after the
// project inside it, so a project's files stay organized in their own
// place instead of being dumped straight into whatever directory the
// user happened to be browsing (requested by the user: "crie uma
// pasta dentro do diretório corrente para organizar os arquivos").
//
// The starter file is always created (no longer an optional
// checkbox - the file manager is meant to be the project's full
// control center, so a project without anything to immediately edit
// defeats the point) as "main<ext>" - a fixed, predictable entry
// point name, not "<project name><ext>", so every project's starter
// file is found the same way regardless of what the project itself
// is called. It's opened in the embedded WibEdit editor right away,
// completing the create -> edit -> save -> compile -> execute loop
// entirely from the file manager.
func (fm *FileManager) promptNewProject() {
	labels := make([]string, len(projectDialectLabels))
	for i, d := range projectDialectLabels {
		labels[i] = d.label
	}
	selectedDialect := 0

	form := tview.NewForm()
	form.AddInputField("Nome", "", 40, nil, nil)
	form.AddInputField("Pasta", fm.current().dir, 40, nil, nil)
	form.AddDropDown("Dialeto", labels, selectedDialect, func(_ string, index int) {
		selectedDialect = index
	})
	form.AddButton("Criar", func() {
		name := form.GetFormItemByLabel("Nome").(*tview.InputField).GetText()
		parent := form.GetFormItemByLabel("Pasta").(*tview.InputField).GetText()
		dialectID := projectDialectLabels[selectedDialect].id
		fm.closeDialog("new-project")
		fm.createProject(name, parent, dialectID)
	})
	form.AddButton("Cancelar", func() { fm.closeDialog("new-project") })
	form.SetCancelFunc(func() { fm.closeDialog("new-project") })
	window := fm.newDialogWindow(form, chrome.IconFile, "Novo Projeto", 9)
	fm.openDialog("new-project", window, form)
}

// createProject creates a new subfolder named name inside parent -
// not parent itself - and makes THAT the project's own directory.
func (fm *FileManager) createProject(name, parent, dialectID string) {
	if name == "" {
		fm.setStatus(" o projeto precisa de um nome")
		return
	}
	path := filepath.Join(parent, name)
	err := fm.store.CreateProject(name, path, dialectID)
	// Reload the active panel either way, even on error below: store.
	// CreateProject's own os.MkdirAll runs BEFORE its database insert,
	// so a failure at the database step (most commonly a duplicate
	// project name - "name" is that table's primary key, and it
	// persists across restarts in the user's real settings.db, so
	// reusing a name from a past session fails here too) still leaves
	// a real, newly-created directory on disk that this panel hadn't
	// shown yet. Previously this returned before ever reloading,
	// leaving that directory invisible until the whole program was
	// restarted (reported bug: "às vezes dá erro e não mostra os
	// arquivos... mas entrando e saindo do programa o diretório está
	// lá").
	_ = fm.current().load(parent)
	if err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao criar projeto: %v", err))
		return
	}
	starter := filepath.Join(path, "main"+projectExtensions[dialectID])
	if _, err := os.Stat(starter); os.IsNotExist(err) {
		_ = os.WriteFile(starter, []byte(dialect.StarterProgram(projectExtensions[dialectID])), 0o644)
	}
	_ = fm.current().load(path)
	fm.setStatus(fmt.Sprintf(" projeto %q criado em %s", name, path))
	fm.onOpenInEditor(starter)
}

// promptNewFile implements F3: a blank file in the active panel's
// current directory, named by the user (so the extension picks the
// dialect - .dmx/.dzx/.dzs for a source file the file manager can
// later compile/execute, or anything else for a plain text file).
// Opened in the embedded editor immediately, same reasoning as
// promptNewProject's starter file.
func (fm *FileManager) promptNewFile() {
	form := tview.NewForm()
	form.AddInputField("Nome do arquivo", "", 40, nil, nil)
	form.AddButton("Criar", func() {
		name := form.GetFormItemByLabel("Nome do arquivo").(*tview.InputField).GetText()
		fm.closeDialog("new-file")
		fm.createFile(name)
	})
	form.AddButton("Cancelar", func() { fm.closeDialog("new-file") })
	form.SetCancelFunc(func() { fm.closeDialog("new-file") })
	window := fm.newDialogWindow(form, chrome.IconSource, "Novo Arquivo", 7)
	fm.openDialog("new-file", window, form)
}

func (fm *FileManager) createFile(name string) {
	if name == "" {
		fm.setStatus(" o arquivo precisa de um nome")
		return
	}
	path := filepath.Join(fm.current().dir, name)
	if _, err := os.Stat(path); err == nil {
		fm.setStatus(fmt.Sprintf(" %q ja existe", name))
		return
	}
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao criar arquivo: %v", err))
		return
	}
	_ = fm.current().reload()
	fm.setStatus(fmt.Sprintf(" arquivo %q criado", name))
	fm.onOpenInEditor(path)
}

// promptProjectList implements Ctrl+P: pick a saved project and jump
// the active panel straight to its folder.
func (fm *FileManager) promptProjectList() {
	projects, err := fm.store.ListProjects()
	if err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao listar projetos: %v", err))
		return
	}
	if len(projects) == 0 {
		fm.setStatus(" nenhum projeto salvo ainda (Ctrl+N pra criar um)")
		return
	}

	colors := fm.colors
	list := tview.NewList().ShowSecondaryText(true)
	list.SetBorder(true)
	list.SetBorderColor(colors.DialogBorder)
	chrome.WindowChrome(list.Box, chrome.IconFolder, "Projetos", colors.DialogText)
	list.SetBackgroundColor(colors.DialogBackground)
	list.SetMainTextColor(colors.DialogText)
	list.SetSecondaryTextColor(colors.DialogBorder)
	list.SetSelectedBackgroundColor(colors.SelectionBg)
	list.SetSelectedTextColor(colors.SelectionFg)
	for _, project := range projects {
		p := project
		secondary := fmt.Sprintf("%s - %s", p.Dialect, tview.Escape(p.Path))
		if _, err := os.Stat(p.Path); err != nil {
			secondary += " (ausente)"
		}
		// tview.Escape: p.Name/p.Path are user-controlled (typed into
		// the New Project dialog) - see entryLabel in panel.go for
		// why this isn't optional.
		list.AddItem(tview.Escape(p.Name), secondary, 0, func() {
			fm.closeDialog("project-list")
			fm.openProject(p, projects)
		})
	}
	list.AddItem("Cancelar", "", 0, func() { fm.closeDialog("project-list") })
	// Esc cancels same as picking "Cancelar" - List has no SetCancelFunc
	// of its own (that's a tview.Form-only method), but it does call
	// SetDoneFunc on Escape, which amounts to the same thing here.
	list.SetDoneFunc(func() { fm.closeDialog("project-list") })
	chrome.AttachListScrollbar(list, colors.DialogBorder)
	rows := min(len(projects)+6, 20)
	window := tview.NewGrid().SetRows(0, rows, 0).SetColumns(0, 60, 0).
		AddItem(list, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(tcell.ColorBlue)
	fm.openDialog("project-list", window, list)
}

// openProject jumps the active panel to p's folder - but if that
// folder no longer exists on disk (its project was moved, deleted, or
// lived on a drive that isn't attached right now, yet the project row
// is still in settings.db), it tries to recreate it in place first
// (same MkdirAll + starter-file content a brand new project gets), and
// if even that fails - most often because the original drive letter
// itself doesn't exist anymore - asks the user for a new projects
// root and relocates every OTHER missing project from the same list
// under that root too, not just this one: "navegando nos diretorios...
// se estiverem no SQLite, devem ser descompactados no diretorio
// indicado, e senao for possivel o usuario deve informar a raiz dos
// projetos para poder extrair tudo por la" (reported 2026-12-10).
func (fm *FileManager) openProject(p config.Project, all []config.Project) {
	if err := fm.current().load(p.Path); err == nil {
		fm.setStatus(fmt.Sprintf(" projeto %q aberto", p.Name))
		return
	}
	if _, statErr := os.Stat(p.Path); statErr == nil {
		// The directory exists but load failed for some other reason -
		// a real error, not a missing-project situation.
		fm.setStatus(fmt.Sprintf(" erro ao abrir projeto %q: %v", p.Name, statErr))
		return
	}
	if mkErr := os.MkdirAll(p.Path, 0o755); mkErr == nil {
		fm.writeProjectStarter(p.Path, p.Dialect)
		_ = fm.current().load(p.Path)
		fm.setStatus(fmt.Sprintf(" projeto %q nao estava mais no disco - recriado em %s", p.Name, p.Path))
		return
	}
	fm.promptProjectRoot(p, all)
}

// writeProjectStarter writes a fresh starter file for dialectID into
// path, the same content createProject itself writes for a brand new
// project - so a recreated project directory is immediately usable
// again, not just an empty folder.
func (fm *FileManager) writeProjectStarter(path, dialectID string) {
	starter := filepath.Join(path, "main"+projectExtensions[dialectID])
	if _, err := os.Stat(starter); os.IsNotExist(err) {
		_ = os.WriteFile(starter, []byte(dialect.StarterProgram(projectExtensions[dialectID])), 0o644)
	}
}

// promptProjectRoot asks for a new projects root directory and, once
// given, relocates every missing project from all under it.
func (fm *FileManager) promptProjectRoot(missing config.Project, all []config.Project) {
	form := tview.NewForm()
	form.AddInputField("Raiz dos projetos", "", 60, nil, nil)
	form.AddButton("Extrair", func() {
		root := form.GetFormItemByLabel("Raiz dos projetos").(*tview.InputField).GetText()
		fm.closeDialog("project-root")
		fm.relocateMissingProjects(root, missing, all)
	})
	form.AddButton("Cancelar", func() { fm.closeDialog("project-root") })
	form.SetCancelFunc(func() { fm.closeDialog("project-root") })
	window := fm.newDialogWindow(form, chrome.IconFolder, "Projeto nao encontrado", 7)
	fm.openDialog("project-root", window, form)
}

// relocateMissingProjects recreates every project in all whose own
// Path is no longer on disk as root/<name> (not just missing, the one
// that triggered the prompt - its own original path may be
// unrecoverable, but every other missing project gets fixed in the
// same pass instead of asking for the root again and again), updates
// each one's saved Path, and opens missing's own new location.
func (fm *FileManager) relocateMissingProjects(root string, missing config.Project, all []config.Project) {
	if root == "" {
		fm.setStatus(" informe a raiz dos projetos")
		return
	}
	var openPath string
	relocated := 0
	for _, p := range all {
		if _, err := os.Stat(p.Path); err == nil {
			continue // still on disk, nothing to relocate
		}
		newPath := filepath.Join(root, p.Name)
		if err := os.MkdirAll(newPath, 0o755); err != nil {
			fm.setStatus(fmt.Sprintf(" erro ao recriar %q em %s: %v", p.Name, newPath, err))
			continue
		}
		fm.writeProjectStarter(newPath, p.Dialect)
		if err := fm.store.UpdateProjectPath(p.Name, newPath); err != nil {
			fm.setStatus(fmt.Sprintf(" erro ao atualizar projeto %q: %v", p.Name, err))
			continue
		}
		relocated++
		if p.Name == missing.Name {
			openPath = newPath
		}
	}
	if relocated == 0 {
		fm.setStatus(" nenhum projeto pode ser relocado em " + root)
		return
	}
	if openPath != "" {
		_ = fm.current().load(openPath)
	}
	fm.setStatus(fmt.Sprintf(" %d projeto(s) ausente(s) recriado(s) em %s", relocated, root))
}

// showBatchLog displays compileBatch's per-file results (actions.go):
// a scrollable, read-only window, since a batch can easily produce
// more lines than the single status bar line every other action here
// uses. Closed with Esc or Enter - unlike the Form-based dialogs
// above (which get that for free from tview.Form's own
// SetCancelFunc), a bare TextView needs an explicit SetInputCapture.
func (fm *FileManager) showBatchLog(title string, lines []string) {
	colors := fm.colors
	escaped := make([]string, len(lines))
	for i, line := range lines {
		// tview.Escape: each line embeds a filename and/or an error
		// message, both arbitrary/uncontrolled text - see entryLabel
		// in panel.go for the bug this exact pattern caused when left
		// unescaped.
		escaped[i] = tview.Escape(line)
	}
	view := tview.NewTextView().SetDynamicColors(true).SetScrollable(true)
	view.SetText(strings.Join(escaped, "\n") + "\n\n(Esc/Enter fecha)")
	view.SetBorder(true)
	view.SetBorderColor(colors.DialogBorder)
	view.SetBackgroundColor(colors.DialogBackground)
	view.SetTextColor(colors.DialogText)
	chrome.WindowChrome(view.Box, chrome.IconFolder, title, colors.DialogText)
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEsc || event.Key() == tcell.KeyEnter {
			fm.closeDialog("batch-log")
			return nil
		}
		return event
	})
	rows := min(len(lines)+6, 24)
	window := tview.NewGrid().SetRows(0, rows, 0).SetColumns(0, 70, 0).
		AddItem(view, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(tcell.ColorBlue)
	fm.openDialog("batch-log", window, view)
}
