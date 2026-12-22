// FileManager (this file) is the GUI's port of internal/filemanager's
// two-panel, Norton-Commander-style browser - the same "control
// center" role it plays in the TUI (compile/execute/copy/move a file,
// or just navigate), rebuilt with Fyne widgets instead of tview since
// that package is tview/tcell-coupled throughout (no toolkit-neutral
// layer to import directly, unlike internal/editor's document model).
// The underlying compile/execute/dialect-resolution calls below are
// the exact same internal/dialect and internal/platforms/* functions
// internal/filemanager/actions.go uses - only the widget/dialog layer
// is new.
//
// Scope for this first version, kept deliberately smaller than the
// TUI's file manager: browse, Compile, Execute, Copy, Move, New
// Folder, Delete. Mark-to-batch-compile (the "Marcar" button, GUI
// equivalent of Insert+F2 in the TUI) and the New Project/Project
// List dialogs (Ctrl+N/Ctrl+P in the TUI) were ported in a follow-up
// slice - see toggleMark/compileBatch and promptNewProject/
// promptProjectList below.
package gui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/wilsonpilon/goBaDig/internal/chrome"
	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/dialect"
	"github.com/wilsonpilon/goBaDig/internal/options"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zx81"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zxspectrum"
)

// fmProjectExtensions/fmProjectDialectLabels mirror internal/
// filemanager/dialogs.go's projectExtensions/projectDialectLabels -
// duplicated here for the same reason fmCategory above duplicates
// categorize: small, GUI-rendering-specific, not worth importing a
// tview-coupled package for.
var fmProjectExtensions = map[string]string{
	options.CategoryMSX:        ".dmx",
	options.CategoryZX81:       ".dzx",
	options.CategoryZXSpectrum: ".dzs",
}

var fmProjectDialectLabels = []struct {
	id    string
	label string
}{
	{options.CategoryMSX, "MSX"},
	{options.CategoryZX81, "ZX81"},
	{options.CategoryZXSpectrum, "ZX Spectrum"},
}

// fmCategory and its extension sets mirror internal/filemanager/
// panel.go's categorize/fileCategory exactly (same three extension
// sets) - small enough, and tied closely enough to this file's own
// rendering, that duplicating it here beats exporting it from a
// tview-coupled package just for one GUI import.
type fmCategory int

const (
	fmCategoryOther fmCategory = iota
	fmCategorySource
	fmCategoryClassic
	fmCategoryBinary
)

var fmSourceExtensions = map[string]bool{".dmx": true, ".dzx": true, ".dzs": true}
var fmClassicExtensions = map[string]bool{".amx": true, ".azx": true, ".azs": true}
var fmBinaryExtensions = map[string]bool{".bmx": true, ".p": true, ".tap": true, ".tzx": true, ".dsk": true}

func fmCategorize(name string) fmCategory {
	switch ext := strings.ToLower(filepath.Ext(name)); {
	case fmSourceExtensions[ext]:
		return fmCategorySource
	case fmClassicExtensions[ext]:
		return fmCategoryClassic
	case fmBinaryExtensions[ext]:
		return fmCategoryBinary
	default:
		return fmCategoryOther
	}
}

type fmEntry struct {
	name    string
	isDir   bool
	size    int64
	modTime time.Time
}

func (e fmEntry) isParent() bool { return e.name == ".." }

// fileRow is one clickable row in a panel: a small custom widget
// (rather than widget.List's own items) specifically so it can
// implement fyne.Tappable AND fyne.DoubleTappable - widget.List's own
// Select short-circuits (never calling OnSelected, so never firing at
// all) when the same, already-selected row is tapped again, which
// made double-click-to-open silently do nothing. The desktop driver
// (internal/driver/glfw/window.go's waitForDoubleTap) already knows
// how to tell a single tap from a double tap by timing and dispatch
// to whichever method applies - no manual timer needed here.
type fileRow struct {
	widget.BaseWidget

	fm    *FileManager
	panel int
	index int

	bg   *canvas.Rectangle
	name *canvas.Text
	size *widget.Label
	date *widget.Label
}

// newFileRow renders marked exactly like internal/filemanager/
// panel.go's entryLabel does for Insert-tagged entries: a leading
// chrome.IconMarked plus bold text, so a batch marked for compile
// looks the same way in both UIs.
func newFileRow(fm *FileManager, panel, index int, e fmEntry, marked bool) *fileRow {
	r := &fileRow{fm: fm, panel: panel, index: index}
	r.bg = canvas.NewRectangle(color.Transparent)
	label := fmEntryLabel(e)
	if marked {
		label = chrome.IconMarked + " " + label
	}
	r.name = canvas.NewText(label, fmEntryColor(e))
	r.name.TextStyle = fyne.TextStyle{Bold: marked}
	r.size = widget.NewLabel("")
	r.date = widget.NewLabel("")
	if !e.isDir {
		r.size.SetText(fmt.Sprintf("%d", e.size))
	}
	if !e.modTime.IsZero() {
		r.date.SetText(e.modTime.Format("2006-01-02 15:04"))
	}
	r.ExtendBaseWidget(r)
	return r
}

func (r *fileRow) CreateRenderer() fyne.WidgetRenderer {
	content := container.NewBorder(nil, nil, nil, container.NewHBox(r.size, r.date), r.name)
	return widget.NewSimpleRenderer(container.NewStack(r.bg, content))
}

func (r *fileRow) setSelected(selected bool) {
	if selected {
		r.bg.FillColor = theme.Color(theme.ColorNameSelection)
	} else {
		r.bg.FillColor = color.Transparent
	}
	r.bg.Refresh()
}

func (r *fileRow) Tapped(*fyne.PointEvent) {
	r.fm.selectRow(r.panel, r.index)
}

func (r *fileRow) DoubleTapped(*fyne.PointEvent) {
	r.fm.selectRow(r.panel, r.index)
	r.fm.enterSelected()
}

// filePanel is one side of the two-panel browser: the directory it is
// showing and the *fileRow widgets rendering its entries, stacked in
// box (wrapped in a scroll container once, at Content() build time).
type filePanel struct {
	fm    *FileManager
	index int

	dir         string
	entries     []fmEntry
	rows        []*fileRow
	box         *fyne.Container
	selectedRow int

	// marked holds the names (not full paths) the user tagged via
	// toggleMark for a batch operation (currently just compileSelected's
	// batch-compile mode) - same contract as internal/filemanager/
	// panel.go's own marked field: keyed by name so a reload() of the
	// SAME directory keeps it, while a load() into a DIFFERENT
	// directory clears it (see the dir-changed check in load below).
	marked map[string]bool
}

func newFilePanel(fm *FileManager, index int) *filePanel {
	return &filePanel{fm: fm, index: index, selectedRow: -1, box: container.NewVBox()}
}

func fmEntryLabel(e fmEntry) string {
	if e.isDir {
		return chrome.IconFolder + " [" + e.name + "]"
	}
	icon := ""
	switch fmCategorize(e.name) {
	case fmCategorySource:
		icon = chrome.IconSource + " "
	case fmCategoryClassic:
		icon = chrome.IconListing + " "
	case fmCategoryBinary:
		icon = chrome.IconBinary + " "
	}
	return icon + e.name
}

func fmEntryColor(e fmEntry) color.Color {
	if e.isDir {
		return theme.Color(theme.ColorNameForeground)
	}
	switch fmCategorize(e.name) {
	case fmCategorySource:
		return color.NRGBA{R: 102, G: 204, B: 255, A: 255}
	case fmCategoryClassic:
		return color.NRGBA{R: 230, G: 204, B: 77, A: 255}
	case fmCategoryBinary:
		return color.NRGBA{R: 153, G: 255, B: 128, A: 255}
	default:
		return theme.Color(theme.ColorNameForeground)
	}
}

// load reads dir's contents into the panel and refreshes its list -
// same ".." pseudo-entry and sort order (directories first, then
// case-insensitive name) as internal/filemanager/panel.go's load.
func (p *filePanel) load(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	osEntries, err := os.ReadDir(abs)
	if err != nil {
		return err
	}
	entries := make([]fmEntry, 0, len(osEntries)+1)
	if parent := filepath.Dir(abs); parent != abs {
		entries = append(entries, fmEntry{name: "..", isDir: true})
	}
	for _, de := range osEntries {
		info, err := de.Info()
		if err != nil {
			continue
		}
		entries = append(entries, fmEntry{
			name:    de.Name(),
			isDir:   de.IsDir(),
			size:    info.Size(),
			modTime: info.ModTime(),
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].isParent() {
			return true
		}
		if entries[j].isParent() {
			return false
		}
		if entries[i].isDir != entries[j].isDir {
			return entries[i].isDir
		}
		return strings.ToLower(entries[i].name) < strings.ToLower(entries[j].name)
	})
	if abs != p.dir {
		p.marked = nil
	}
	p.dir = abs
	p.entries = entries
	p.selectedRow = -1
	p.render()
	return nil
}

// render rebuilds the panel's row widgets from its current entries and
// marked set - split out of load so toggleMark/clearMarks (which only
// change marked state, not the directory listing) can refresh the
// panel without a fresh os.ReadDir.
func (p *filePanel) render() {
	p.rows = make([]*fileRow, len(p.entries))
	objects := make([]fyne.CanvasObject, len(p.entries))
	for i, e := range p.entries {
		row := newFileRow(p.fm, p.index, i, e, p.marked[e.name])
		p.rows[i] = row
		objects[i] = row
	}
	p.box.Objects = objects
	p.box.Refresh()
}

func (p *filePanel) reload() error { return p.load(p.dir) }

// selectRow updates which row is highlighted, clearing the previous
// one first - called from fileRow.Tapped/DoubleTapped, never directly
// by a test (tests set selectedRow to drive selected()/selectedPath()
// without needing a real tap event).
func (p *filePanel) selectRow(row int) {
	if p.selectedRow >= 0 && p.selectedRow < len(p.rows) {
		p.rows[p.selectedRow].setSelected(false)
	}
	p.selectedRow = row
	if row >= 0 && row < len(p.rows) {
		p.rows[row].setSelected(true)
	}
}

func (p *filePanel) selected() (fmEntry, bool) {
	if p.selectedRow < 0 || p.selectedRow >= len(p.entries) {
		return fmEntry{}, false
	}
	return p.entries[p.selectedRow], true
}

func (p *filePanel) selectedPath() (string, bool) {
	e, ok := p.selected()
	if !ok || e.isParent() {
		return "", false
	}
	return filepath.Join(p.dir, e.name), true
}

func (p *filePanel) toggleMark() {
	e, ok := p.selected()
	if !ok || e.isParent() || e.isDir {
		return
	}
	if p.marked == nil {
		p.marked = make(map[string]bool)
	}
	if p.marked[e.name] {
		delete(p.marked, e.name)
	} else {
		p.marked[e.name] = true
	}
	next := p.selectedRow
	p.render()
	if next+1 < len(p.entries) {
		next++
	}
	p.selectRow(next)
}

func (p *filePanel) markedPaths() []string {
	if len(p.marked) == 0 {
		return nil
	}
	paths := make([]string, 0, len(p.marked))
	for _, e := range p.entries {
		if p.marked[e.name] {
			paths = append(paths, filepath.Join(p.dir, e.name))
		}
	}
	return paths
}

func (p *filePanel) clearMarks() {
	if len(p.marked) == 0 {
		return
	}
	p.marked = nil
	p.render()
}

// FileManager is the GUI's dual-panel browser, wired into the main
// window's content in Run (gui.go) - the same entry-point role
// internal/tui gives its own FileManager.
type FileManager struct {
	window fyne.Window
	store  *config.Store

	panels [2]*filePanel
	active int
	status *widget.Label

	// onOpenInEditor is called with the path of a FILE (never a
	// directory) the user opened - via the "Abrir" button or a
	// double-click - exactly like internal/filemanager's own
	// onOpenInEditor callback feeds the TUI's embedded WibEdit
	// instance. The caller (gui.go) is expected to hand it to its own
	// GUIEditor and switch the window's content to it.
	onOpenInEditor func(path string)

	// onOpenAt, if set, opens path in the editor with the cursor on a
	// compile error (line/column, both 1-based) - the "Abrir no editor"
	// button of the compile-error dialog (showCompileFailure).
	onOpenAt func(path string, line, column int)
}

// NewFileManager builds a ready-to-show file manager, both panels
// starting at the current working directory, and returns its content
// ready to place in a window. onOpenInEditor may be nil (enterSelected
// below already guards the call).
func NewFileManager(w fyne.Window, store *config.Store, onOpenInEditor func(path string)) *FileManager {
	fm := &FileManager{window: w, store: store, onOpenInEditor: onOpenInEditor}
	fm.status = widget.NewLabel("")

	start, err := os.Getwd()
	if err != nil {
		start = "."
	}
	for i := range fm.panels {
		fm.panels[i] = newFilePanel(fm, i)
	}
	for _, p := range fm.panels {
		_ = p.load(start)
	}

	return fm
}

func (fm *FileManager) current() *filePanel { return fm.panels[fm.active] }
func (fm *FileManager) other() *filePanel   { return fm.panels[1-fm.active] }

func (fm *FileManager) setStatus(text string) { fm.status.SetText(text) }

// selectRow is fileRow.Tapped/DoubleTapped's entry point: a tap on
// any row both makes its panel the active one (for the toolbar
// actions below) and highlights that row within its own panel.
func (fm *FileManager) selectRow(panel, row int) {
	fm.active = panel
	fm.panels[panel].selectRow(row)
}

// Content builds the widget tree: two panels side by side, an action
// toolbar, and the status line - call once and place the result in a
// window.
func (fm *FileManager) Content() fyne.CanvasObject {
	panels := container.NewHSplit(
		container.NewBorder(widget.NewLabel("Painel 1"), nil, nil, nil, container.NewVScroll(fm.panels[0].box)),
		container.NewBorder(widget.NewLabel("Painel 2"), nil, nil, nil, container.NewVScroll(fm.panels[1].box)),
	)
	toolbar := container.NewVBox(
		container.NewHBox(
			widget.NewButton("Abrir", fm.enterSelected),
			widget.NewButton("Subir", fm.goUp),
			widget.NewButton("Marcar", fm.toggleMark),
			widget.NewButton("Compilar", fm.compileSelected),
			widget.NewButton("Executar", fm.executeSelected),
			widget.NewButton("Copiar", fm.copySelected),
			widget.NewButton("Mover", fm.moveSelected),
			widget.NewButton("Novo arquivo", fm.promptNewFile),
			widget.NewButton("Nova pasta", fm.promptMkdir),
			widget.NewButton("Apagar", fm.promptDelete),
		),
		container.NewHBox(
			widget.NewButton("Novo Projeto", fm.promptNewProject),
			widget.NewButton("Projetos", fm.promptProjectList),
		),
	)
	return container.NewBorder(toolbar, fm.status, nil, nil, panels)
}

func (fm *FileManager) enterSelected() {
	p := fm.current()
	e, ok := p.selected()
	if !ok {
		return
	}
	if !e.isDir {
		if fm.onOpenInEditor != nil {
			fm.onOpenInEditor(filepath.Join(p.dir, e.name))
		}
		return
	}
	var next string
	if e.isParent() {
		next = filepath.Dir(p.dir)
	} else {
		next = filepath.Join(p.dir, e.name)
	}
	if err := p.load(next); err != nil {
		fm.setStatus("erro: " + err.Error())
	}
}

func (fm *FileManager) goUp() {
	p := fm.current()
	parent := filepath.Dir(p.dir)
	if parent == p.dir {
		return
	}
	if err := p.load(parent); err != nil {
		fm.setStatus("erro: " + err.Error())
	}
}

// compileOneFile dispatches by extension - the same switch
// internal/filemanager/actions.go's compileOneFile uses, calling the
// identical internal/dialect and internal/platforms/* functions.
func (fm *FileManager) compileOneFile(path string) (string, error) {
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".asm":
		asmsxExe, err := msx.ResolveAsmsxPath(fm.store)
		if err != nil {
			return "", err
		}
		binPath, _, err := msx.CompileAsm(path, asmsxExe)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("compilado: %s", filepath.Base(binPath)), nil
	case ".azs":
		dzsPath, err := zxspectrum.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dzsPath)), nil
	case ".azx":
		dzxPath, err := zx81.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dzxPath)), nil
	case ".amx":
		dmxPath, err := msx.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dmxPath)), nil
	}
	project, err := fm.store.ProjectForPath(path)
	if err != nil {
		return "", err
	}
	settings, msxParser, reports, err := dialect.ResolveCompileInputs(fm.store, project)
	if err != nil {
		return "", err
	}
	classicPath, binaryPath, err := dialect.CompileByExtension(path, settings, msxParser, reports)
	if err != nil {
		return "", err
	}
	if binaryPath == "" { // TK_TOKENIZE=false: listing only
		return fmt.Sprintf("compilado: %s", filepath.Base(classicPath)), nil
	}
	return fmt.Sprintf("compilado: %s + %s", filepath.Base(classicPath), filepath.Base(binaryPath)), nil
}

// CompileOneFile is compileOneFile exported for GUIEditor's own
// Compilar button (internal/editor's GUIEditor takes a compile
// callback rather than importing this package, to keep the
// dependency one-directional - see gui_editor.go's doc comment).
func (fm *FileManager) CompileOneFile(path string) (string, error) {
	return fm.compileOneFile(path)
}

func (fm *FileManager) toggleMark() {
	fm.current().toggleMark()
}

func (fm *FileManager) compileSelected() {
	paths := fm.current().markedPaths()
	if len(paths) == 0 {
		path, ok := fm.current().selectedPath()
		if !ok {
			fm.setStatus("selecione um arquivo pra compilar")
			return
		}
		paths = []string{path}
	}
	if len(paths) > 1 {
		fm.compileBatch(paths)
		return
	}
	msg, err := fm.compileOneFile(paths[0])
	if err != nil {
		fm.showCompileFailure(err)
		return
	}
	_ = fm.current().reload()
	fm.setStatus(msg)
}

// showCompileFailure reports a failed single-file compile: a short
// line in the status bar and, when there is more to read (the
// original engine's error excerpt with a "^" under the exact column)
// or a position to go to, a dialog with the full text and - for an
// error pinned to a line - an "Abrir no editor" button that opens that
// file with the cursor on it (the editor highlights the line).
func (fm *FileManager) showCompileFailure(err error) {
	text := err.Error()
	loc, located := core.ErrorLocation(err)
	short := "erro ao compilar: " + strings.SplitN(text, "\n", 2)[0]
	if located {
		short = fmt.Sprintf("erro em %s, linha %d, coluna %d: %s", filepath.Base(loc.File), loc.Line, loc.Column, loc.Message)
	}
	fm.setStatus(short)
	if fm.window == nil || (!located && !strings.Contains(text, "\n")) {
		return
	}

	body := widget.NewLabel(text)
	body.TextStyle = fyne.TextStyle{Monospace: true}
	content := container.NewVScroll(body)
	content.SetMinSize(fyne.NewSize(480, 200))
	if !located || fm.onOpenAt == nil {
		dialog.NewCustom("Erro de compilacao", "Fechar", content, fm.window).Show()
		return
	}
	dialog.NewCustomConfirm("Erro de compilacao", "Abrir no editor", "Fechar", content, func(open bool) {
		if open {
			fm.onOpenAt(loc.File, loc.Line, loc.Column)
		}
	}, fm.window).Show()
}

func (fm *FileManager) compileBatch(paths []string) {
	lines := make([]string, 0, len(paths))
	ok, failed := 0, 0
	for _, path := range paths {
		base := filepath.Base(path)
		msg, err := fm.compileOneFile(path)
		if err != nil {
			failed++
			lines = append(lines, fmt.Sprintf("%s: erro: %v", base, err))
			continue
		}
		ok++
		lines = append(lines, fmt.Sprintf("%s: %s", base, msg))
	}
	fm.current().clearMarks()
	_ = fm.current().reload()
	_ = fm.other().reload()
	fm.setStatus(fmt.Sprintf("lote: %d compilado(s), %d erro(s)", ok, failed))
	fm.showBatchLog(fmt.Sprintf("Compilacao em lote (%d arquivos)", len(paths)), lines)
}

func (fm *FileManager) showBatchLog(title string, lines []string) {
	content := widget.NewLabel(strings.Join(lines, "\n"))
	content.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom(title, "Fechar", container.NewVScroll(content), fm.window)
	d.Resize(fyne.NewSize(480, 360))
	d.Show()
}

func (fm *FileManager) executeSelected() {
	path, ok := fm.current().selectedPath()
	if !ok {
		fm.setStatus("selecione um arquivo pra executar")
		return
	}
	msg, err := fm.ExecuteFile(path, "")
	if err != nil {
		fm.setStatus("erro ao executar: " + firstLine(err.Error()))
		return
	}
	_ = fm.current().reload()
	fm.setStatus(msg)
}

// ExecuteFile compiles path and opens the result in an emulator
// (backend "" = the dialect's default; internal/dialect's
// EmulatorBackends lists the valid names) - what the Executar buttons
// call, here and in the editor (GUIEditor.SetExecute).
func (fm *FileManager) ExecuteFile(path, backend string) (string, error) {
	artifactPath, err := dialect.RunInEmulatorByExtension(path, backend)
	if err != nil {
		return "", err
	}
	return "executando " + filepath.Base(artifactPath) + " no emulador", nil
}

// EmulatorBackends lists the emulators the dialect of path supports,
// default first (nil for a file with none, like an .asm).
func EmulatorBackends(path string) []string {
	return dialect.EmulatorBackends[strings.ToLower(filepath.Ext(path))]
}

func firstLine(text string) string {
	return strings.SplitN(text, "\n", 2)[0]
}

func copyFile(src, dest string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, info.Mode())
}

func copyDir(src, dest string) error {
	if _, err := os.Stat(dest); err == nil {
		return fmt.Errorf("%s ja existe", dest)
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}

func (fm *FileManager) copySelected() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus("selecione um arquivo ou pasta pra copiar")
		return
	}
	src := filepath.Join(fm.current().dir, e.name)
	dest := filepath.Join(fm.other().dir, e.name)
	var err error
	if e.isDir {
		err = copyDir(src, dest)
	} else {
		err = copyFile(src, dest)
	}
	if err != nil {
		fm.setStatus("erro ao copiar: " + err.Error())
		return
	}
	_ = fm.other().reload()
	fm.setStatus("copiado: " + e.name)
}

func (fm *FileManager) moveSelected() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus("selecione um arquivo ou pasta pra mover")
		return
	}
	src := filepath.Join(fm.current().dir, e.name)
	dest := filepath.Join(fm.other().dir, e.name)
	dialog.ShowConfirm("Mover", fmt.Sprintf("Mover %q para %q?", e.name, fm.other().dir), func(ok bool) {
		if !ok {
			return
		}
		if err := os.Rename(src, dest); err != nil {
			fm.setStatus("erro ao mover: " + err.Error())
			return
		}
		_ = fm.current().reload()
		_ = fm.other().reload()
		fm.setStatus("movido: " + e.name)
	}, fm.window)
}

// promptNewFile and createFile are the GUI's equivalent of the TUI's
// F3 ("Novo Arquivo"): a blank file in the active panel's current
// directory, named by the user (so the extension picks the dialect -
// .dmx/.dzx/.dzs for a source file the file manager can later
// compile/execute, or anything else for a plain text file), opened in
// the editor immediately via onOpenInEditor - the same reasoning
// createProject's own starter file uses. Added alongside
// StarterProgram (internal/dialect) after the user reported there was
// no way to get a file open in the new GUI editor at all without one
// of these two commands (2026-12-10).
func (fm *FileManager) promptNewFile() {
	entry := widget.NewEntry()
	dialog.ShowForm("Novo Arquivo", "Criar", "Cancelar",
		[]*widget.FormItem{widget.NewFormItem("Nome", entry)},
		func(ok bool) {
			if !ok {
				return
			}
			fm.createFile(entry.Text)
		}, fm.window)
}

func (fm *FileManager) createFile(name string) {
	if name == "" {
		fm.setStatus("o arquivo precisa de um nome")
		return
	}
	path := filepath.Join(fm.current().dir, name)
	if _, err := os.Stat(path); err == nil {
		fm.setStatus(fmt.Sprintf("%q ja existe", name))
		return
	}
	if err := os.WriteFile(path, []byte{}, 0o644); err != nil {
		fm.setStatus("erro ao criar arquivo: " + err.Error())
		return
	}
	_ = fm.current().reload()
	fm.setStatus(fmt.Sprintf("arquivo %q criado", name))
	if fm.onOpenInEditor != nil {
		fm.onOpenInEditor(path)
	}
}

func (fm *FileManager) promptMkdir() {
	entry := widget.NewEntry()
	dialog.ShowForm("Nova pasta", "Criar", "Cancelar",
		[]*widget.FormItem{widget.NewFormItem("Nome", entry)},
		func(ok bool) {
			if !ok || entry.Text == "" {
				return
			}
			if err := os.Mkdir(filepath.Join(fm.current().dir, entry.Text), 0o755); err != nil {
				fm.setStatus("erro ao criar pasta: " + err.Error())
				return
			}
			_ = fm.current().reload()
			fm.setStatus("pasta criada: " + entry.Text)
		}, fm.window)
}

func (fm *FileManager) promptNewProject() {
	labels := make([]string, len(fmProjectDialectLabels))
	for i, d := range fmProjectDialectLabels {
		labels[i] = d.label
	}
	nameEntry := widget.NewEntry()
	parentEntry := widget.NewEntry()
	parentEntry.SetText(fm.current().dir)
	dialectSelect := widget.NewSelect(labels, nil)
	dialectSelect.SetSelected(labels[0])
	items := []*widget.FormItem{
		widget.NewFormItem("Nome", nameEntry),
		widget.NewFormItem("Pasta", parentEntry),
		widget.NewFormItem("Dialeto", dialectSelect),
	}
	dialog.ShowForm("Novo Projeto", "Criar", "Cancelar", items, func(ok bool) {
		if !ok {
			return
		}
		dialectID := fmProjectDialectLabels[0].id
		for _, d := range fmProjectDialectLabels {
			if d.label == dialectSelect.Selected {
				dialectID = d.id
			}
		}
		fm.createProject(nameEntry.Text, parentEntry.Text, dialectID)
	}, fm.window)
}

func (fm *FileManager) createProject(name, parent, dialectID string) {
	if name == "" {
		fm.setStatus("o projeto precisa de um nome")
		return
	}
	path := filepath.Join(parent, name)
	err := fm.store.CreateProject(name, path, dialectID)
	_ = fm.current().load(parent)
	if err != nil {
		fm.setStatus("erro ao criar projeto: " + err.Error())
		return
	}
	starter := filepath.Join(path, "main"+fmProjectExtensions[dialectID])
	if _, statErr := os.Stat(starter); os.IsNotExist(statErr) {
		_ = os.WriteFile(starter, []byte(dialect.StarterProgram(fmProjectExtensions[dialectID])), 0o644)
	}
	_ = fm.current().load(path)
	fm.setStatus(fmt.Sprintf("projeto %q criado em %s", name, path))
}

func (fm *FileManager) promptProjectList() {
	projects, err := fm.store.ListProjects()
	if err != nil {
		fm.setStatus("erro ao listar projetos: " + err.Error())
		return
	}
	if len(projects) == 0 {
		fm.setStatus("nenhum projeto salvo ainda")
		return
	}

	list := widget.NewList(
		func() int { return len(projects) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, o fyne.CanvasObject) {
			p := projects[id]
			text := fmt.Sprintf("%s (%s) - %s", p.Name, p.Dialect, p.Path)
			if _, err := os.Stat(p.Path); err != nil {
				text += " (ausente)"
			}
			o.(*widget.Label).SetText(text)
		},
	)
	var d dialog.Dialog
	list.OnSelected = func(id widget.ListItemID) {
		p := projects[id]
		d.Hide()
		fm.openProject(p, projects)
	}
	d = dialog.NewCustom("Projetos", "Fechar", list, fm.window)
	d.Resize(fyne.NewSize(480, 320))
	d.Show()
}

// openProject jumps the active panel to p's folder - but if that
// folder no longer exists on disk (its project was moved, deleted, or
// lived on a drive that isn't attached right now, yet the project row
// is still in settings.db), it tries to recreate it in place first
// (same MkdirAll + starter-file content a brand new project gets), and
// if even that fails - most often because the original drive letter
// itself doesn't exist anymore - asks the user for a new projects
// root and relocates every OTHER missing project from the same list
// under that root too, not just this one (reported 2026-12-10, same
// bug/gap as internal/filemanager/dialogs.go's own openProject).
func (fm *FileManager) openProject(p config.Project, all []config.Project) {
	if err := fm.current().load(p.Path); err == nil {
		fm.setStatus(fmt.Sprintf("projeto %q aberto", p.Name))
		return
	}
	if _, statErr := os.Stat(p.Path); statErr == nil {
		fm.setStatus(fmt.Sprintf("erro ao abrir projeto %q: %v", p.Name, statErr))
		return
	}
	if mkErr := os.MkdirAll(p.Path, 0o755); mkErr == nil {
		fm.writeProjectStarter(p.Path, p.Dialect)
		_ = fm.current().load(p.Path)
		fm.setStatus(fmt.Sprintf("projeto %q nao estava mais no disco - recriado em %s", p.Name, p.Path))
		return
	}
	fm.promptProjectRoot(p, all)
}

// writeProjectStarter writes a fresh starter file for dialectID into
// path, the same content createProject itself writes for a brand new
// project - so a recreated project directory is immediately usable
// again, not just an empty folder.
func (fm *FileManager) writeProjectStarter(path, dialectID string) {
	starter := filepath.Join(path, "main"+fmProjectExtensions[dialectID])
	if _, statErr := os.Stat(starter); os.IsNotExist(statErr) {
		_ = os.WriteFile(starter, []byte(dialect.StarterProgram(fmProjectExtensions[dialectID])), 0o644)
	}
}

// promptProjectRoot asks for a new projects root directory and, once
// given, relocates every missing project from all under it.
func (fm *FileManager) promptProjectRoot(missing config.Project, all []config.Project) {
	rootEntry := widget.NewEntry()
	dialog.ShowForm("Projeto nao encontrado", "Extrair", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Raiz dos projetos", rootEntry),
	}, func(ok bool) {
		if !ok {
			return
		}
		fm.relocateMissingProjects(rootEntry.Text, missing, all)
	}, fm.window)
}

// relocateMissingProjects recreates every project in all whose own
// Path is no longer on disk as root/<name> (not just missing, the one
// that triggered the prompt - its own original path may be
// unrecoverable, but every other missing project gets fixed in the
// same pass instead of asking for the root again and again), updates
// each one's saved Path, and opens missing's own new location.
func (fm *FileManager) relocateMissingProjects(root string, missing config.Project, all []config.Project) {
	if root == "" {
		fm.setStatus("informe a raiz dos projetos")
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
			fm.setStatus(fmt.Sprintf("erro ao recriar %q em %s: %v", p.Name, newPath, err))
			continue
		}
		fm.writeProjectStarter(newPath, p.Dialect)
		if err := fm.store.UpdateProjectPath(p.Name, newPath); err != nil {
			fm.setStatus(fmt.Sprintf("erro ao atualizar projeto %q: %v", p.Name, err))
			continue
		}
		relocated++
		if p.Name == missing.Name {
			openPath = newPath
		}
	}
	if relocated == 0 {
		fm.setStatus("nenhum projeto pode ser relocado em " + root)
		return
	}
	if openPath != "" {
		_ = fm.current().load(openPath)
	}
	fm.setStatus(fmt.Sprintf("%d projeto(s) ausente(s) recriado(s) em %s", relocated, root))
}

func (fm *FileManager) promptDelete() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus("selecione um arquivo ou pasta pra apagar")
		return
	}
	path := filepath.Join(fm.current().dir, e.name)
	dialog.ShowConfirm("Apagar", fmt.Sprintf("Apagar %q? Esta acao nao pode ser desfeita.", e.name), func(ok bool) {
		if !ok {
			return
		}
		var err error
		if e.isDir {
			err = os.RemoveAll(path)
		} else {
			err = os.Remove(path)
		}
		if err != nil {
			fm.setStatus("erro ao apagar: " + err.Error())
			return
		}
		_ = fm.current().reload()
		fm.setStatus("apagado: " + e.name)
	}, fm.window)
}
