package edit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/man"
)

func writeFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func twoWindowEditor(t *testing.T, first, second string) (*GUIEditor, string, string) {
	t.Helper()
	dir := t.TempDir()
	a, b := writeFile(t, dir, "a.dmx", first), writeFile(t, dir, "b.dmx", second)
	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := e.openSecondWindow(b); err != nil {
		t.Fatal(err)
	}
	return e, a, b
}

func TestSecondWindowOpensActiveAndKeepsFilesSeparate(t *testing.T) {
	e, a, b := twoWindowEditor(t, "alpha", "beta")

	if len(e.windows) != 2 || e.active != 1 || e.path != b || e.view.Text() != "beta" {
		t.Fatalf("windows=%d active=%d path=%q text=%q, want the new window active on %q", len(e.windows), e.active, e.path, e.view.Text(), b)
	}
	if e.windows[0].path != a || e.windows[0].view.Text() != "alpha" {
		t.Errorf("the first window changed: %q %q", e.windows[0].path, e.windows[0].view.Text())
	}

	// Editing the second window dirties only it; switching mirrors state.
	e.view.TypedRune('X')
	if !e.changed || e.windows[0].changed {
		t.Errorf("changed=%v first.changed=%v, want only the active window dirty", e.changed, e.windows[0].changed)
	}
	e.activate(e.windows[0])
	if e.path != a || e.changed || e.view != e.windows[0].view {
		t.Errorf("after switching: path=%q changed=%v", e.path, e.changed)
	}
	e.activate(e.windows[1])
	if !e.changed {
		t.Error("switching back must restore the second window's dirty flag")
	}
	if !strings.Contains(e.status.Text, "[janela 2/2]") {
		t.Errorf("status = %q, want the window indicator", e.status.Text)
	}
}

func TestSaveWritesOnlyTheActiveWindowAndCloseKeepsTheOther(t *testing.T) {
	e, a, b := twoWindowEditor(t, "alpha", "beta")
	e.view.TypedRune('X')
	if err := e.Save(); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(b); string(got) != "Xbeta" {
		t.Errorf("b.dmx = %q, want the active window saved", got)
	}
	if got, _ := os.ReadFile(a); string(got) != "alpha" {
		t.Errorf("a.dmx = %q, must be untouched", got)
	}

	e.closeWindow() // saved, so no confirmation (and no window to ask with)
	if len(e.windows) != 1 || e.path != a || e.view.Text() != "alpha" {
		t.Errorf("after closing: windows=%d path=%q text=%q, want window 1 alone", len(e.windows), e.path, e.view.Text())
	}
	e.closeWindow()
	if !strings.Contains(e.message.Text, "Nenhuma outra janela") {
		t.Errorf("message = %q, want the no-other-window notice", e.message.Text)
	}
}

func TestRequestCloseChecksEveryWindowAndCollapsesTheSplit(t *testing.T) {
	e, _, _ := twoWindowEditor(t, "alpha", "beta")
	closed := false
	e.onClose = func() { closed = true }

	e.activate(e.windows[0])
	e.view.TypedRune('X') // dirty in window 1 while window 2 is the other
	e.activate(e.windows[1])
	if !e.anyChanged() {
		t.Fatal("anyChanged must see the inactive window's unsaved edit")
	}

	if err := e.Save(); err != nil { // window 2 is clean already; save window 1 too
		t.Fatal(err)
	}
	e.activate(e.windows[0])
	if err := e.Save(); err != nil {
		t.Fatal(err)
	}
	e.requestClose()
	if !closed || len(e.windows) != 1 {
		t.Errorf("closed=%v windows=%d, want closed with the split collapsed", closed, len(e.windows))
	}
}

func TestDividerMovesInStepsWithinLimits(t *testing.T) {
	e, _, _ := twoWindowEditor(t, "a", "b")
	e.moveDivider(-5)
	if e.divider != 45 {
		t.Errorf("divider = %d, want 45", e.divider)
	}
	for range 20 {
		e.moveDivider(-5)
	}
	if e.divider != 20 {
		t.Errorf("divider = %d, want the 20%% lower limit", e.divider)
	}
	for range 20 {
		e.moveDivider(5)
	}
	if e.divider != 80 {
		t.Errorf("divider = %d, want the 80%% upper limit", e.divider)
	}

	single := NewGUIEditor(nil, nil, nil)
	single.moveDivider(5)
	if !strings.Contains(single.message.Text, "segunda janela") {
		t.Errorf("message = %q, want the open-second-window notice", single.message.Text)
	}
}

func TestWindowDifferencesMovesBothCursorsToTheFirstMismatch(t *testing.T) {
	e, _, _ := twoWindowEditor(t, "same text A", "same text B")
	e.windows[0].view.document.setCursor(documentPosition{}, false)
	e.windows[1].view.document.setCursor(documentPosition{}, false)

	if !e.windowDifferences() {
		t.Fatalf("no difference found (message %q)", e.message.Text)
	}
	for i, win := range e.windows {
		d := win.view.document
		if got := d.byteOffset(d.cursor); got != len("same text ") {
			t.Errorf("window %d cursor at %d, want %d", i+1, got, len("same text "))
		}
	}

	e.windows[1].view.SetText("same text A")
	e.windows[0].view.document.setCursor(documentPosition{}, false)
	e.windows[1].view.document.setCursor(documentPosition{}, false)
	if e.windowDifferences() || !strings.Contains(e.message.Text, "Nenhuma diferenca") {
		t.Errorf("identical texts: message = %q", e.message.Text)
	}

	single := NewGUIEditor(nil, nil, nil)
	if single.windowDifferences() {
		t.Error("with one window there is nothing to compare")
	}
}

func TestMenusDispatchToTheActiveWindow(t *testing.T) {
	e, _, _ := twoWindowEditor(t, "alpha", "beta")
	e.windows[0].view.document.setCursor(documentPosition{character: 2}, false)
	e.windows[1].view.document.setCursor(documentPosition{character: 2}, false)

	e.activate(e.windows[0])
	findMenuItem(t, e.BlockMenu(), "Set marker").Action()
	if _, _, ok := e.windows[0].view.document.findBlockMarker(); !ok {
		t.Error("the marker must land in the active (first) window")
	}
	if _, _, ok := e.windows[1].view.document.findBlockMarker(); ok {
		t.Error("the inactive window must not get the marker")
	}
	// A menu built while window 1 was active still follows later switches.
	menu := e.BlockMenu()
	e.activate(e.windows[1])
	findMenuItem(t, menu, "Set marker").Action()
	if _, _, ok := e.windows[1].view.document.findBlockMarker(); !ok {
		t.Error("an old menu must dispatch to the window that is active now")
	}
}

func TestWindowAndViewMenusListTheirCommands(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	window := e.WindowMenu()
	for _, label := range []string{"2nd window...", "Close window", "Move divider up", "Move divider down"} {
		findMenuItem(t, window, label)
	}
	view := e.ViewMenu()
	for _, label := range []string{"Information display", "Outline display", "Abrir manual..."} {
		findMenuItem(t, view, label)
	}
	// With no window the dialog-based commands are quiet no-ops.
	findMenuItem(t, view, "Information display").Action()
	findMenuItem(t, view, "Outline display").Action()
	findMenuItem(t, window, "2nd window...").Action()
}

func TestOutlineEntriesKeepTheSourceLineNumbers(t *testing.T) {
	entries := outlineEntries("10 PRINT\n\n   \n20\tEND\r\n")
	if len(entries) != 2 || entries[0].line != 0 || entries[1].line != 3 || entries[1].text != "20 END" {
		t.Fatalf("entries = %+v", entries)
	}
	if got := compactOutlineLines("a\n\nb"); len(got) != 2 || got[1] != "b" {
		t.Errorf("compactOutlineLines = %v", got)
	}

	v := NewGUIEditorView()
	v.SetText("one\ntwo\nthree\n")
	v.jumpToLine(2)
	if v.CursorLine() != 3 {
		t.Errorf("cursor line after jumpToLine(2) = %d, want 3", v.CursorLine())
	}
	v.jumpToLine(99)
	if v.CursorLine() > 4 {
		t.Errorf("jumpToLine must clamp, got line %d", v.CursorLine())
	}
}

func TestInformationLinesDescribeTheActiveDocument(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "info.dmx", "print 1\nprint 2\n")
	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	text := strings.Join(e.informationLines(), "\n")
	for _, want := range []string{"File: info.dmx", "Path: " + path, "Size: 16 bytes", "Lines: 3", "Cursor: line 1, column 1", "Character at cursor: 'p'"} {
		if !strings.Contains(text, want) {
			t.Errorf("information lacks %q:\n%s", want, text)
		}
	}
}

func TestManualViewerNavigatesLinksAndHistory(t *testing.T) {
	m := newManualViewer(man.Index())
	if len(m.history) != 1 || m.goBack() {
		t.Fatal("a fresh viewer has one page and nothing to go back to")
	}

	root := m.page()
	link := root.TOC[0] // every index line is a topic link
	if !m.activate(link.Line) {
		t.Fatalf("activate(%d) did not follow %q", link.Line, link.Title)
	}
	want, _ := man.Lookup(link.Title)
	if len(m.history) != 2 || m.page().Title != want.Title {
		t.Fatalf("history=%d page=%q, want the linked topic %q", len(m.history), m.page().Title, want.Title)
	}
	if m.back.Disabled() {
		t.Error("Voltar must be enabled once there is history")
	}

	if m.activate(1 << 20) {
		t.Error("a line with no TOC entry must not navigate")
	}
	if !m.goBack() || m.page().Title != root.Title || !m.back.Disabled() {
		t.Error("goBack must return to the index and disable Voltar")
	}
}

func TestManualHeadingsAreNotLinks(t *testing.T) {
	m := newManualViewer(man.Bas2RomEntriesPage(man.FindBas2RomEntries("WRTVRAM")))
	for _, entry := range m.page().TOC {
		if m.activate(entry.Line) {
			t.Errorf("heading %q on a topic page must not be a link", entry.Title)
		}
	}
}

func TestManualWindowIsReusedAndForgottenWhenClosed(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	e.openManual(man.Index())
	if e.manual == nil || e.manual.window == nil {
		t.Fatal("openManual did not open the viewer window")
	}
	first := e.manual
	e.openManual(man.Bas2RomIndex())
	if e.manual != first || len(first.history) != 2 {
		t.Errorf("a second openManual must navigate the open viewer (history %d)", len(first.history))
	}
	first.window.Close()
	if e.manual != nil {
		t.Error("closing the window must clear the editor's reference")
	}
}

func TestHelpPageForWordCoversEveryDialect(t *testing.T) {
	if page, _, ok := helpPageForWord(dialectMSX, "print"); !ok || page.Title != "PRINT" {
		t.Errorf("MSX print = %q, %v", page.Title, ok)
	}
	if page, _, ok := helpPageForWord(dialectMSX, "?"); !ok || page.Title != "PRINT" {
		t.Errorf("MSX ? = %q, %v", page.Title, ok)
	}
	if _, notice, ok := helpPageForWord(dialectMSX, ""); ok || !strings.Contains(notice, "Posicione") {
		t.Errorf("MSX empty word: ok=%v notice=%q", ok, notice)
	}
	if _, notice, ok := helpPageForWord(dialectMSX, "naoexiste"); ok || !strings.Contains(notice, "naoexiste") {
		t.Errorf("MSX unknown word: ok=%v notice=%q", ok, notice)
	}
	if page, _, ok := helpPageForWord(dialectMSXBas2Rom, "wrtvram"); !ok || !strings.Contains(page.Title, "MSXBAS2ROM") {
		t.Errorf("BAS2ROM wrtvram = %q, %v", page.Title, ok)
	}
	if page, _, ok := helpPageForWord(dialectMSXBas2Rom, "print"); !ok || !strings.Contains(page.Title, "MSXBAS2ROM") {
		t.Errorf("BAS2ROM print must prefer the compiler's reference, got %q", page.Title)
	}
	if page, _, ok := helpPageForWord(dialectZX81, "print"); !ok || len(page.TOC) == 0 {
		t.Error("ZX81 falls back to the general index")
	}
	if page, _, ok := helpPageForWord(dialectASM, "CHPUT"); !ok || page.Title != "CHPUT" {
		t.Errorf("ASM CHPUT = %q, %v", page.Title, ok)
	}
}

func TestContextualHelpReportsThroughTheEditorMessage(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	e.view.SetDialect(dialectMSX)
	e.view.SetText("NAOEXISTE")
	e.view.document.setCursor(documentPosition{character: 3}, false)
	e.contextualHelp()
	if !strings.Contains(e.message.Text, "NAOEXISTE") || e.manual != nil {
		t.Errorf("message=%q manual=%v, want a not-found notice and no viewer", e.message.Text, e.manual)
	}
}
