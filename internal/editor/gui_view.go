package edit

// GUIEditorView (this file) is the GUI's rendering/input surface for
// the shared *document model (document.go) - the Fyne equivalent of
// document_view.go's tview-coupled documentView, built on
// widget.TextGrid (a cell grid with per-cell styling - the same
// per-cell model tview/tcell's own Draw already paints onto a
// tcell.Screen; see fyne.io/fyne/v2/widget/textgrid.go, read directly
// from the module cache for this, not documentation).
//
// Fyne splits key delivery across two unrelated paths that tcell
// bundles into a single EventKey: a plain key (no modifier, or Shift
// alone) reaches Focusable.TypedKey as a bare fyne.KeyEvent with NO
// modifier bits at all, while a Ctrl/Alt combination is intercepted
// earlier by the desktop driver and delivered to
// fyne.Shortcutable.TypedShortcut as a typed Shortcut value instead
// (desktop.CustomShortcut for most combinations, one of Fyne's own
// named shortcuts - ShortcutUndo, ShortcutSelectAll, ... - for the
// handful of letters it recognizes before building a CustomShortcut;
// confirmed reading internal/driver/glfw/window.go's triggersShortcut
// directly). gui_keys.go's fyneCommandForKey/fyneCommandForShortcut
// normalize both paths back into the same commandSpec lookup
// commands.go's tcell-side commandForKey already uses, so the actual
// command ids dispatched here (and document.navigate/document.edit,
// which run them) are identical to the TUI's.
//
// Scope for this first version (OUTLINE.md Bloco 7's "Fase 1" of the
// documented GUI-editor plan): single-window editing with
// neKeyCommands' cursor/edit keys, plus syntax highlighting.
// Deliberately NOT here yet - menus (Block/Text-layout/Search/Print/
// View/Manual), block markers/search highlighting, autocomplete,
// printing, the manual/outline views, and the second-window split:
// each a later phase of the same plan, each its own release.
//
// Fase 2 (gui_block.go, gui_search.go) adds block.*/search.* on top of
// this: the GUI versions of block_operations.go/search.go/brackets.go
// reimplemented directly against *document (notify/notice callbacks
// instead of tview dialogs/e.notice), since those files' own
// higher-level helpers are *Editor methods, not document methods.
// block.copy/move's "partial file loaded"/source-run bookkeeping
// (file.load-more, print/diff-against-disk) is deliberately dropped -
// the GUI always loads a whole file at once (GUIEditor.OpenFile), so
// that machinery has nothing to track. The TUI's gutter marker glyphs
// (markerGutterWidth, one column per set block marker) aren't drawn
// either - the marked block's own highlight (below) is feedback
// enough for this phase. search.replace is "Replace All" only, not
// WibEdit's per-occurrence confirm loop - a deliberate simplification
// noted here rather than ported, given the added UI complexity for
// comparatively small value. Block and Search also gained their own
// cascading fyne.Menu (GUIEditor.BlockMenu/SearchMenu, gui_editor.go),
// set on the window's main menu while this editor is showing
// (internal/gui/gui.go) in place of Fase 2's original "Bloco" button
// that opened a plain list dialog.
//
// Fase 3 (gui_autocomplete.go) adds prefix-based autocomplete, reusing
// autocomplete.go's own pure state/helpers (autocompleteState,
// wordPrefixBeforeCursor, candidatesFor) unchanged - only the popup
// itself (a *widget.PopUp instead of a screen overlay redrawn every
// frame) and the Tab/Enter/Up/Down/Escape key interception below are
// new. search.bracket (Ctrl-]), already wired in Fase 2, covers this
// phase's "colchete" half: WibEdit itself has no separate always-on
// bracket highlight to port, only the jump-to-match command both
// phases share.
//
// Display wrapping is always forced on (document.wrap, set true once
// in newGUIEditorView and never toggled) - a deliberate simplification
// over the TUI, which defaults to off and relies on horizontal
// scrolling. A GUI window is normally much wider than the TUI's 79/80
// columns, and forcing wrap removes a whole axis of state (document.
// left always stays 0 once wrap is on - document.go's own layout())
// this phase doesn't need. layout.wrap, the menu command that would
// toggle it, isn't wired here for the same reason menus aren't yet.
import (
	"image/color"
	"sort"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Fixed syntax/content accent colors, independent of the installed
// Fyne theme - the same approach internal/gui/filemanager.go's
// fmEntryColor already takes for its own file-category colors, kept
// here rather than wired through theme.Color so the highlight palette
// reads the same regardless of which of the app's installable themes
// (internal/theme) is active.
var (
	guiEditorTextColor       = color.NRGBA{R: 224, G: 224, B: 224, A: 255}
	guiEditorBackgroundColor = color.NRGBA{R: 30, G: 30, B: 30, A: 255}
	guiEditorKeywordColor    = color.NRGBA{R: 255, G: 121, B: 198, A: 255}
	guiEditorFunctionColor   = color.NRGBA{R: 139, G: 233, B: 253, A: 255}
	guiEditorCommentColor    = color.NRGBA{R: 140, G: 140, B: 140, A: 255}
	guiEditorStringColor     = color.NRGBA{R: 80, G: 250, B: 123, A: 255}
	guiEditorNumberColor     = color.NRGBA{R: 255, G: 85, B: 85, A: 255}
	guiEditorLabelColor      = color.NRGBA{R: 241, G: 250, B: 140, A: 255}
	guiEditorConstantColor   = color.NRGBA{R: 255, G: 184, B: 108, A: 255}
	guiEditorBlockColor      = color.NRGBA{R: 68, G: 71, B: 90, A: 255}
	guiEditorSearchColor     = color.NRGBA{R: 189, G: 147, B: 249, A: 255}
	guiEditorErrorColor      = color.NRGBA{R: 110, G: 40, B: 40, A: 255}
)

// GUIEditorView is a focusable, keyboard-driven text grid bound to one
// *document. GUIEditor (gui_editor.go) wraps it with a toolbar/status
// line and file handling; this type alone has no notion of a file -
// just text, a cursor and a dialect to highlight by.
type GUIEditorView struct {
	widget.BaseWidget

	document  *document
	dialect   syntaxDialect
	over      bool
	shiftHeld bool
	focused   bool

	// path is the file being shown (SetPath) and printer the sink for
	// the Print menu's byte stream - sendToDefaultPrinter unless a test
	// swaps it (gui_print.go).
	path    string
	printer func([]byte) error

	// hostCommand receives every command the view cannot run on its
	// own - the ones that concern the whole editor (second window,
	// manual, outline, information; ver GUIEditor.runHostCommand) - and
	// focusGained tells the editor which window the user just clicked
	// into. Both nil for a bare view (every Fase 1-4 test).
	hostCommand func(id string)
	focusGained func()

	// errorLine is the 1-based source line a compile error points at
	// (0 = none): drawn with an error background until the next edit.
	errorLine int

	// window, set via SetWindow, backs every Fase 2 dialog (find,
	// replace, go-to-line, block delete confirm, block indent amount,
	// block output file-save) - nil in every Fase 1 test that never
	// calls SetWindow, in which case the dialog-opening prompt* methods
	// (gui_search.go, gui_block.go) do nothing rather than risk a panic
	// from a Fyne dialog shown against a nil window; their underlying
	// action methods (findSearchText, applyBlockIndent, ...) don't
	// depend on window at all and are exercised directly in tests.
	window fyne.Window

	// notice mirrors Editor.notice (editor.go)/e.updateStatus - a one-
	// line status message for the Fase 2 commands that need to report
	// something beyond "the document changed" (not found, no markers
	// set, wrong cursor position, ...). nil in tests that don't care.
	notice func(string)

	// lastSearch mirrors Editor.lastSearch (search.go's searchState) -
	// state for Continue fwd/rev (search.forward/search.reverse) and
	// Text in Block (search.block) across repeated commands.
	lastSearch searchState

	// ac mirrors Editor.ac (autocomplete.go) - nil whenever the popup is
	// closed. acPopup/acList are the Fyne widgets showing it, built
	// lazily and reused across the view's lifetime (gui_autocomplete.go).
	ac      *autocompleteState
	acPopup *widget.PopUp
	acList  *widget.List

	grid *widget.TextGrid

	// changed/moved mirror documentView's own callback pair (notify,
	// document_view.go): changed fires only when the document's text
	// actually mutated (GUIEditor uses it to mark the file dirty),
	// moved fires for every other cursor/view update (GUIEditor uses
	// it to refresh its line/column status without treating a pure
	// cursor move as an edit).
	changed func()
	moved   func()
}

// NewGUIEditorView creates an empty editor view, wrapping (not word-
// wrapping - see the file doc comment) display lines at whatever
// width Resize last reported.
func NewGUIEditorView() *GUIEditorView {
	v := &GUIEditorView{document: newDocument(""), grid: widget.NewTextGrid(), printer: sendToDefaultPrinter}
	v.document.wrap = true
	v.ExtendBaseWidget(v)
	return v
}

// SetCallbacks installs the changed/moved hooks described above -
// separate from the constructor so GUIEditor can wire itself in after
// NewGUIEditorView returns, the same split NewFileManager/panel
// construction already uses elsewhere in this project.
func (v *GUIEditorView) SetCallbacks(changed, moved func()) {
	v.changed = changed
	v.moved = moved
}

// SetWindow and SetNotice install the Fase 2 dialog/status hooks - see
// their doc comments on the window/notice fields above. Separate
// setters rather than constructor parameters, same split SetCallbacks
// already uses, so existing callers/tests that don't need them are
// unaffected.
func (v *GUIEditorView) SetWindow(w fyne.Window)  { v.window = w }
func (v *GUIEditorView) SetNotice(f func(string)) { v.notice = f }

func (v *GUIEditorView) say(message string) {
	if v.notice != nil {
		v.notice(message)
	}
}

func (v *GUIEditorView) SetDialect(d syntaxDialect) {
	v.dialect = d
	v.refreshGrid()
}

func (v *GUIEditorView) SetText(text string) {
	v.document.load(text)
	v.refreshGrid()
}

func (v *GUIEditorView) Text() string { return v.document.text }

func (v *GUIEditorView) Over() bool { return v.over }

// CursorLine/CursorColumn are 1-based, ready for direct display in a
// status bar (GUIEditor), matching the TUI's own lineStatus/
// columnStatus convention (editor.go's updateStatus).
func (v *GUIEditorView) CursorLine() int   { return v.document.cursor.line + 1 }
func (v *GUIEditorView) CursorColumn() int { return v.document.column(v.document.cursor) + 1 }

func (v *GUIEditorView) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.grid)
}

func (v *GUIEditorView) MinSize() fyne.Size {
	return fyne.NewSize(200, 100)
}

func (v *GUIEditorView) Resize(size fyne.Size) {
	v.BaseWidget.Resize(size)
	v.layoutDocument(size)
}

func (v *GUIEditorView) measureCell() fyne.Size {
	return fyne.MeasureText("M", v.Theme().Size(theme.SizeNameText), fyne.TextStyle{Monospace: true})
}

func (v *GUIEditorView) layoutDocument(size fyne.Size) {
	cell := v.measureCell()
	if cell.Width <= 0 || cell.Height <= 0 {
		return
	}
	cols := max(1, int(size.Width/cell.Width))
	rows := max(1, int(size.Height/cell.Height))
	v.document.resize(cols, rows, true)
	v.refreshGrid()
}

// notify mirrors documentView.notify exactly (same changed/moved
// branching), just renamed to avoid colliding with the tview-coupled
// type of the same method name in the same package.
func (v *GUIEditorView) notify(changed bool) {
	if changed {
		v.errorLine = 0 // the highlighted line may have moved or been fixed
	}
	v.refreshGrid()
	v.refreshAutocomplete()
	if changed && v.changed != nil {
		v.changed()
	} else if v.moved != nil {
		v.moved()
	}
}

func (v *GUIEditorView) requestFocus() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(v); c != nil {
		c.Focus(v)
	}
}

func (v *GUIEditorView) Tapped(e *fyne.PointEvent) {
	v.requestFocus()
	row, col := v.grid.CursorLocationForPosition(e.Position)
	v.document.setCursor(v.document.positionOnRow(row+v.document.top, col), false)
	v.notify(false)
}

func (v *GUIEditorView) FocusGained() {
	v.focused = true
	if v.focusGained != nil {
		v.focusGained()
	}
	v.refreshGrid()
}

// host hands a command to the owning GUIEditor, if there is one.
func (v *GUIEditorView) host(id string) {
	if v.hostCommand != nil {
		v.hostCommand(id)
	}
}

// showErrorAt moves the cursor to line (1-based) and column (1-based,
// 0 = start of the line) and highlights the line as a compile error.
func (v *GUIEditorView) showErrorAt(line, column int) {
	d := v.document
	line = max(1, min(line, len(d.lines)))
	v.errorLine = line
	d.setCursor(documentPosition{line: line - 1, character: max(0, column-1)}, false)
	v.notify(false)
}

// clearError drops the compile-error highlight.
func (v *GUIEditorView) clearError() {
	if v.errorLine != 0 {
		v.errorLine = 0
		v.refreshGrid()
	}
}

// jumpToLine puts the cursor at the start of the 0-based source line
// (clamped to the document) - the outline's way of navigating.
func (v *GUIEditorView) jumpToLine(line int) {
	d := v.document
	line = max(0, min(line, len(d.lines)-1))
	d.setCursor(documentPosition{line: line}, false)
	v.notify(false)
}

func (v *GUIEditorView) FocusLost() {
	v.focused = false
	v.shiftHeld = false
	v.closeAutocomplete()
	v.refreshGrid()
}

func (v *GUIEditorView) TypedRune(r rune) {
	v.notify(v.document.insertText(string(r), v.over))
}

// TypedKey intercepts Tab/Enter/Up/Down/Escape first when the
// autocomplete popup is open, the same priority editor.go's Capture
// gives e.ac before falling through to its own normal key handling -
// every other key (including the arrows that move within/off the
// word, Backspace, and any printable rune via TypedRune) falls
// through unchanged, and notify's own refreshAutocomplete call is what
// actually updates or closes the popup for those.
func (v *GUIEditorView) TypedKey(event *fyne.KeyEvent) {
	if v.ac != nil {
		switch event.Name {
		case fyne.KeyTab, fyne.KeyReturn, fyne.KeyEnter:
			v.confirmAutocomplete()
			return
		case fyne.KeyUp:
			v.moveAutocompleteSelection(-1)
			return
		case fyne.KeyDown:
			v.moveAutocompleteSelection(1)
			return
		case fyne.KeyEscape:
			v.closeAutocomplete()
			return
		}
	}
	// F1 is the manual (Shift+F1: the word under the cursor) - WibEdit's
	// own F1 help screens are not ported to the GUI.
	if event.Name == fyne.KeyF1 {
		if v.shiftHeld {
			v.host("help.contextual")
		} else {
			v.host("manual.open")
		}
		return
	}
	if command, ok := fyneCommandForKey(event.Name, v.shiftHeld); ok {
		v.runCommand(command)
	}
}

func (v *GUIEditorView) TypedShortcut(shortcut fyne.Shortcut) {
	if command, ok := fyneCommandForShortcut(shortcut); ok {
		v.runCommand(command)
	}
}

// AcceptsTab makes the desktop driver route a plain Tab keypress to
// TypedKey (edit.tab) instead of the default focus-traversal behavior
// - see internal/driver/glfw/window.go's capturesTab, read directly
// from the module cache. Shift-Tab (edit.unindent's "Backtab" binding)
// is disambiguated from plain Tab via shiftHeld (KeyDown/KeyUp below),
// since fyne.KeyEvent carries no modifier bits of its own.
func (v *GUIEditorView) AcceptsTab() bool { return true }

// KeyDown/KeyUp (desktop.Keyable) are used ONLY to track whether
// Shift is currently held - never to dispatch a command themselves
// (TypedKey/TypedShortcut already cover every bound key once per
// press; acting here too would double-dispatch every key, not just
// Shift).
func (v *GUIEditorView) KeyDown(event *fyne.KeyEvent) {
	if event.Name == desktop.KeyShiftLeft || event.Name == desktop.KeyShiftRight {
		v.shiftHeld = true
	}
}

func (v *GUIEditorView) KeyUp(event *fyne.KeyEvent) {
	if event.Name == desktop.KeyShiftLeft || event.Name == desktop.KeyShiftRight {
		v.shiftHeld = false
	}
}

func (v *GUIEditorView) runCommand(command commandSpec) {
	switch {
	case command.id == "edit.insert":
		v.over = !v.over
	case command.id == "edit.literal":
		// Ctrl-P's literal-next-character capture needs a notice/
		// pending-key mechanism this phase doesn't have on the GUI
		// side yet (editor.go's own e.literal flag, Capture-level).
		// Silently ignored, same as any other not-yet-wired command.
	case strings.HasPrefix(command.id, "cursor."):
		if v.document.navigate(command.id) {
			v.notify(false)
		}
	case strings.HasPrefix(command.id, "edit."):
		changed, _, handled := v.document.edit(command.id, v.over)
		if handled {
			v.notify(changed)
		}
	case strings.HasPrefix(command.id, "block."):
		v.runBlockCommand(command.id)
	case strings.HasPrefix(command.id, "search."):
		v.runSearchCommand(command.id)
	case strings.HasPrefix(command.id, "print."):
		v.runPrintCommand(command.id)
	default:
		// file.window, file.close-window, window.divider-*, view.*, ...
		v.host(command.id)
	}
}

// refreshGrid rebuilds the TextGrid's visible rows from the document's
// current viewport (d.top..d.top+d.height, same window document.go's
// own reveal() keeps the cursor inside) and, if focused, re-styles the
// cursor's own cell - the GUI's substitute for the terminal's native
// blinking cursor (tcell.Screen.ShowCursor), which has no Fyne
// equivalent for a custom widget: a static inverted cell instead of a
// blinking one, a deliberate, acknowledged simplification for this
// phase.
func (v *GUIEditorView) refreshGrid() {
	d := v.document
	rows := make([]widget.TextGridRow, d.height)
	for dy := 0; dy < d.height; dy++ {
		idx := dy + d.top
		if idx < len(d.rows) {
			rows[dy] = v.renderRow(d.rows[idx])
		} else {
			rows[dy] = v.blankRow()
		}
	}
	v.grid.Rows = rows
	if v.focused {
		v.applyCursorStyle()
	}
	v.grid.Refresh()
}

func (v *GUIEditorView) blankRow() widget.TextGridRow {
	cells := make([]widget.TextGridCell, v.document.width)
	style := v.styleFor(synNone)
	for i := range cells {
		cells[i] = widget.TextGridCell{Rune: ' ', Style: style}
	}
	return widget.TextGridRow{Cells: cells}
}

// renderRow renders one VISUAL row (document.documentRow: a line
// index plus a [from,to) column range within it - a whole line when
// wrap fits it on one row, a slice of it otherwise) into one
// TextGridRow. Mirrors document_view.go's Draw loop over d.rows cell
// by cell, substrating onto TextGridCells instead of a tcell.Screen;
// tokenizeLine runs once per visible row (not once per unique source
// line), same redundancy document_view.go's own Draw already accepts
// - see tokenizeLine's own doc comment on being a cheap single-pass
// scan, bounded by what's actually on screen.
func (v *GUIEditorView) renderRow(row documentRow) widget.TextGridRow {
	d := v.document
	width := d.width
	cells := make([]widget.TextGridCell, width)
	base := v.styleFor(synNone)
	// The line a compile error points at (showError) gets a reddish
	// background across the whole row, so it reads at a glance.
	errored := v.errorLine > 0 && row.line == v.errorLine-1
	if errored {
		base = &widget.CustomTextGridStyle{FGColor: guiEditorTextColor, BGColor: guiEditorErrorColor}
	}
	for i := range cells {
		cells[i] = widget.TextGridCell{Rune: ' ', Style: base}
	}
	line := d.lines[row.line]
	left := row.from
	var spans []syntaxSpan
	if v.dialect != dialectNone {
		spans = tokenizeLine(resolveDialect(v.dialect, d.text), d.text[line.start:line.end])
	}
	blockStart, blockEnd := d.selection()
	first := sort.Search(len(line.cells), func(i int) bool {
		return line.cells[i].column+line.cells[i].width > left
	})
	for _, cell := range line.cells[first:] {
		cx := cell.column - left
		if cell.column >= row.to || cx >= width {
			break
		}
		style := base
		if kind := spanKindAt(spans, cell.start-line.start); kind != synNone {
			style = v.styleFor(kind)
			if errored {
				style = &widget.CustomTextGridStyle{FGColor: style.TextColor(), BGColor: guiEditorErrorColor}
			}
		}
		if cell.start >= blockStart && cell.start < blockEnd {
			style = &widget.CustomTextGridStyle{FGColor: guiEditorTextColor, BGColor: guiEditorBlockColor}
		}
		if d.searchMatch && cell.start < d.searchMatchEnd && cell.end > d.searchMatchStart {
			style = &widget.CustomTextGridStyle{FGColor: guiEditorBackgroundColor, BGColor: guiEditorSearchColor}
		}
		if cell.tab {
			for dx := max(0, cx); dx < min(width, cx+cell.width); dx++ {
				cells[dx] = widget.TextGridCell{Rune: ' ', Style: style}
			}
			continue
		}
		if cx < 0 || cx >= width {
			continue
		}
		cells[cx] = widget.TextGridCell{Rune: cellRune(cell.text), Style: style}
		for dx := cx + 1; dx < min(width, cx+cell.width); dx++ {
			cells[dx] = widget.TextGridCell{Rune: ' ', Style: style}
		}
	}
	return widget.TextGridRow{Cells: cells}
}

func cellRune(text string) rune {
	r, _ := utf8.DecodeRuneInString(text)
	if r == utf8.RuneError {
		return ' '
	}
	return r
}

func (v *GUIEditorView) applyCursorStyle() {
	d := v.document
	absRow := d.rowAt(d.cursor)
	row := absRow - d.top
	if row < 0 || row >= len(v.grid.Rows) {
		return
	}
	col := d.column(d.cursor) - d.rows[absRow].from
	if col < 0 || col >= len(v.grid.Rows[row].Cells) {
		return
	}
	v.grid.Rows[row].Cells[col].Style = &widget.CustomTextGridStyle{
		FGColor: guiEditorBackgroundColor,
		BGColor: guiEditorTextColor,
	}
}

func (v *GUIEditorView) styleFor(kind syntaxKind) *widget.CustomTextGridStyle {
	fg := guiEditorTextColor
	switch kind {
	case synKeyword:
		fg = guiEditorKeywordColor
	case synFunction:
		fg = guiEditorFunctionColor
	case synComment:
		fg = guiEditorCommentColor
	case synString:
		fg = guiEditorStringColor
	case synNumber:
		fg = guiEditorNumberColor
	case synLabel:
		fg = guiEditorLabelColor
	case synConstant:
		fg = guiEditorConstantColor
	}
	return &widget.CustomTextGridStyle{FGColor: fg, BGColor: guiEditorBackgroundColor}
}
