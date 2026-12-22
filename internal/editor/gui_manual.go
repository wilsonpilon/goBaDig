package edit

// gui_manual.go is the GUI side of view_man.go/view_outline.go/
// view_information.go: the Manual viewer (a window of its own, so the
// reference stays open next to the text being edited), the outline
// (here also navigable: picking a line jumps to it) and the
// information display. The content comes from the same places the TUI
// uses - internal/man's pages and helpPageForWord (Shift+F1), and
// outlineEntries - only the presentation is Fyne's.
import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/wilsonpilon/goBaDig/internal/man"
)

// manualViewer shows man.Page content as a scrollable list: headings
// bold, code monospace, and - on a page whose table of contents links
// to other topics (the index pages) - clicking a link line opens that
// topic, with a history behind the "Voltar" button, like the TUI's
// editorManView.
type manualViewer struct {
	history []man.Page
	links   map[int]man.Page // memo: line -> page its TOC entry resolves to
	noLink  map[int]bool

	list  *widget.List
	title *widget.Label
	back  *widget.Button
	root  fyne.CanvasObject

	window fyne.Window
}

func newManualViewer(page man.Page) *manualViewer {
	m := &manualViewer{}
	m.title = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	m.back = widget.NewButton("Voltar", func() { m.goBack() })
	m.list = widget.NewList(
		func() int { return len(m.page().Lines) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			label.Wrapping = fyne.TextWrapOff
			return label
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			label := item.(*widget.Label)
			lines := m.page().Lines
			if id < 0 || id >= len(lines) {
				return
			}
			line := lines[id]
			label.TextStyle = manualTextStyle(line.Style)
			label.Importance = widget.MediumImportance
			switch {
			case line.Style == man.StyleHeading1:
				label.Importance = widget.HighImportance
			case line.Style == man.StyleHeading2 || line.Style == man.StyleHeading3:
				label.Importance = widget.WarningImportance
			case line.Style == man.StyleCode:
				label.Importance = widget.SuccessImportance
			case m.linkAt(id) != nil:
				label.Importance = widget.HighImportance
			}
			label.SetText(line.Text)
		},
	)
	m.list.OnSelected = func(id widget.ListItemID) {
		m.activate(id)
		m.list.Unselect(id)
	}
	m.root = container.NewBorder(container.NewHBox(m.back, m.title), nil, nil, nil, m.list)
	m.push(page)
	return m
}

func manualTextStyle(style man.LineStyle) fyne.TextStyle {
	switch style {
	case man.StyleHeading1, man.StyleHeading2, man.StyleHeading3:
		return fyne.TextStyle{Bold: true}
	case man.StyleCode:
		return fyne.TextStyle{Monospace: true}
	case man.StyleQuote:
		return fyne.TextStyle{Italic: true}
	}
	return fyne.TextStyle{}
}

func (m *manualViewer) page() man.Page {
	if len(m.history) == 0 {
		return man.Page{}
	}
	return m.history[len(m.history)-1]
}

// push opens page on top of the history (the first push, from the
// constructor, seeds it).
func (m *manualViewer) push(page man.Page) {
	m.history = append(m.history, page)
	m.pageChanged()
}

// goBack returns to the previous topic; false when already at the
// first one (the caller then closes the viewer).
func (m *manualViewer) goBack() bool {
	if len(m.history) <= 1 {
		return false
	}
	m.history = m.history[:len(m.history)-1]
	m.pageChanged()
	return true
}

func (m *manualViewer) pageChanged() {
	m.links = map[int]man.Page{}
	m.noLink = map[int]bool{}
	m.title.SetText(m.page().Title)
	if len(m.history) > 1 {
		m.back.Enable()
	} else {
		m.back.Disable()
	}
	m.list.Refresh()
	m.list.ScrollToTop()
}

// linkAt reports the topic the page's TOC entry at line resolves to,
// or nil. A heading is also a TOC entry but not a topic, so Lookup
// decides; results are memoized per page (the index pages have
// hundreds of lines).
func (m *manualViewer) linkAt(line int) *man.Page {
	if page, ok := m.links[line]; ok {
		return &page
	}
	if m.noLink[line] {
		return nil
	}
	for _, entry := range m.page().TOC {
		if entry.Line != line {
			continue
		}
		if linked, err := man.Lookup(entry.Title); err == nil {
			m.links[line] = linked
			return &linked
		}
	}
	m.noLink[line] = true
	return nil
}

// activate follows the link on line, if it has one.
func (m *manualViewer) activate(line int) bool {
	linked := m.linkAt(line)
	if linked == nil {
		return false
	}
	m.push(*linked)
	return true
}

// show opens the viewer in its own window; Esc goes back one topic and
// closes at the root, Backspace goes back.
func (m *manualViewer) show(app fyne.App, onClosed func()) {
	w := app.NewWindow("Manual - goBaDig")
	w.SetContent(m.root)
	w.Resize(fyne.NewSize(640, 520))
	w.SetOnClosed(onClosed)
	w.Canvas().SetOnTypedKey(func(event *fyne.KeyEvent) {
		switch event.Name {
		case fyne.KeyEscape:
			if !m.goBack() {
				w.Close()
			}
		case fyne.KeyBackspace:
			m.goBack()
		}
	})
	m.window = w
	w.Show()
}

// openManual shows page in the Manual window, reusing it (navigating
// into page) when it is already open - the TUI's openManView behavior.
func (e *GUIEditor) openManual(page man.Page) {
	if e.manual != nil {
		e.manual.push(page)
		if e.manual.window != nil {
			e.manual.window.RequestFocus()
		}
		return
	}
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	e.manual = newManualViewer(page)
	e.manual.show(app, func() { e.manual = nil })
}

// contextualHelp is Shift+F1: the manual page for the word under the
// cursor (helpPageForWord, shared with the TUI).
func (e *GUIEditor) contextualHelp() {
	d := e.view.document
	page, notice, ok := helpPageForWord(resolveDialect(e.view.dialect, d.text), wordAtCursor(d))
	if !ok {
		e.setMessage(notice)
		return
	}
	e.openManual(page)
}

// showOutline lists the document's non-blank lines (the TUI's outline
// display); picking one closes the list and jumps the cursor to it.
func (e *GUIEditor) showOutline() {
	entries := outlineEntries(e.view.Text())
	if e.window == nil {
		return
	}
	if len(entries) == 0 {
		dialog.ShowInformation("Outline", "O documento esta vazio.", e.window)
		return
	}
	view := e.view
	var d dialog.Dialog
	list := widget.NewList(
		func() int { return len(entries) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			label.Wrapping = fyne.TextWrapOff
			label.TextStyle = fyne.TextStyle{Monospace: true}
			return label
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			entry := entries[id]
			item.(*widget.Label).SetText(fmt.Sprintf("%5d  %s", entry.line+1, entry.text))
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		d.Hide()
		view.jumpToLine(entries[id].line)
		view.requestFocus()
	}
	d = dialog.NewCustom("Outline", "Fechar", list, e.window)
	d.Resize(fyne.NewSize(520, 420))
	d.Show()
}

// showInformation is the information display (view.information).
func (e *GUIEditor) showInformation() {
	lines := e.informationLines()
	if e.window == nil {
		return
	}
	dialog.ShowInformation("Information display", strings.Join(lines, "\n"), e.window)
}

// informationLines mirrors view_information.go's informationLines for
// the active window - minus the partial-file bookkeeping the GUI
// editor (which always loads a whole file) does not have.
func (e *GUIEditor) informationLines() []string {
	d := e.view.document
	text := d.text
	directory := "-"
	freeSpace := "unknown"
	modified := "Not saved"
	if e.path != "" {
		directory = filepath.Dir(e.path)
		switch info, err := os.Stat(e.path); {
		case err == nil:
			modified = info.ModTime().Format(time.RFC3339)
		case os.IsNotExist(err):
			modified = "Not on disk"
		default:
			modified = "unreadable: " + err.Error()
		}
	} else if wd, err := os.Getwd(); err == nil {
		directory = wd
	}
	if directory != "-" {
		if free, err := editorAvailableSpace(directory); err == nil {
			freeSpace = formatInformationSize(free)
		}
	}

	character := "None at cursor"
	line := d.lines[d.cursor.line]
	if d.cursor.character < len(line.cells) {
		cell := line.cells[d.cursor.character]
		raw := d.text[cell.start:cell.end]
		r, size := utf8.DecodeRuneInString(raw)
		if r == utf8.RuneError && size == 1 && !utf8.ValidString(raw) {
			character = fmt.Sprintf("Invalid UTF-8 byte 0x%02X", raw[0])
		} else {
			character = fmt.Sprintf("%q (U+%04X, %d)", r, r, r)
		}
	}

	name := "Untitled"
	if e.path != "" {
		name = filepath.Base(e.path)
	}
	return []string{
		"File: " + name,
		"Path: " + displayPath(e.path),
		"Directory: " + directory,
		fmt.Sprintf("Size: %d bytes (%s)", len(text), formatInformationSize(uint64(len(text)))),
		fmt.Sprintf("Lines: %d  Words: %d  Characters: %d",
			strings.Count(text, "\n")+1, len(strings.Fields(text)), utf8.RuneCountInString(text)),
		fmt.Sprintf("Cursor: line %d, column %d", e.view.CursorLine(), e.view.CursorColumn()),
		"On-disk modified: " + modified,
		"System time: " + time.Now().Format(time.RFC3339),
		"Free space available: " + freeSpace,
		"Character at cursor: " + character,
	}
}
