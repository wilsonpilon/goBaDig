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
// Folder, Delete. Not yet ported: Insert-to-mark + batch compile
// (F2's multi-file mode) and the New Project/Project List dialogs
// (Ctrl+N/Ctrl+P in the TUI) - both are real features, deferred to a
// follow-up slice rather than growing this one further.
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
	"github.com/wilsonpilon/goBaDig/internal/dialect"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zx81"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zxspectrum"
)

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

func newFileRow(fm *FileManager, panel, index int, e fmEntry) *fileRow {
	r := &fileRow{fm: fm, panel: panel, index: index}
	r.bg = canvas.NewRectangle(color.Transparent)
	r.name = canvas.NewText(fmEntryLabel(e), fmEntryColor(e))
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
	p.dir = abs
	p.entries = entries
	p.rows = make([]*fileRow, len(entries))
	objects := make([]fyne.CanvasObject, len(entries))
	for i, e := range entries {
		row := newFileRow(p.fm, p.index, i, e)
		p.rows[i] = row
		objects[i] = row
	}
	p.box.Objects = objects
	p.selectedRow = -1
	p.box.Refresh()
	return nil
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

// FileManager is the GUI's dual-panel browser, wired into the main
// window's content in Run (gui.go) - the same entry-point role
// internal/tui gives its own FileManager.
type FileManager struct {
	window fyne.Window
	store  *config.Store

	panels [2]*filePanel
	active int
	status *widget.Label
}

// NewFileManager builds a ready-to-show file manager, both panels
// starting at the current working directory, and returns its content
// ready to place in a window.
func NewFileManager(w fyne.Window, store *config.Store) *FileManager {
	fm := &FileManager{window: w, store: store}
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
	toolbar := container.NewHBox(
		widget.NewButton("Abrir", fm.enterSelected),
		widget.NewButton("Subir", fm.goUp),
		widget.NewButton("Compilar", fm.compileSelected),
		widget.NewButton("Executar", fm.executeSelected),
		widget.NewButton("Copiar →", fm.copySelected),
		widget.NewButton("Mover →", fm.moveSelected),
		widget.NewButton("Nova pasta", fm.promptMkdir),
		widget.NewButton("Apagar", fm.promptDelete),
	)
	return container.NewBorder(toolbar, fm.status, nil, nil, panels)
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
	return fmt.Sprintf("compilado: %s + %s", filepath.Base(classicPath), filepath.Base(binaryPath)), nil
}

func (fm *FileManager) compileSelected() {
	path, ok := fm.current().selectedPath()
	if !ok {
		fm.setStatus("selecione um arquivo pra compilar")
		return
	}
	msg, err := fm.compileOneFile(path)
	if err != nil {
		fm.setStatus("erro ao compilar: " + err.Error())
		return
	}
	_ = fm.current().reload()
	fm.setStatus(msg)
}

func (fm *FileManager) executeSelected() {
	path, ok := fm.current().selectedPath()
	if !ok {
		fm.setStatus("selecione um arquivo pra executar")
		return
	}
	artifactPath, err := dialect.RunInEmulatorByExtension(path, "")
	if err != nil {
		fm.setStatus("erro ao executar: " + err.Error())
		return
	}
	_ = fm.current().reload()
	fm.setStatus("executando " + filepath.Base(artifactPath) + " no emulador")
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
