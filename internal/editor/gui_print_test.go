package edit

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// printSpy returns a view whose printer records what it was sent and
// whose notices are collected, plus accessors for both.
func printSpy(t *testing.T, text string) (v *GUIEditorView, sent func() []byte, notice func() string) {
	t.Helper()
	v = NewGUIEditorView()
	v.SetText(text)
	var got []byte
	var last string
	v.printer = func(b []byte) error { got = append(got, b...); return nil }
	v.SetNotice(func(s string) { last = s })
	return v, func() []byte { return got }, func() string { return last }
}

func TestPrintDocumentSendsTheSameStreamTheTUIWould(t *testing.T) {
	v, sent, notice := printSpy(t, "10 PRINT \"HI\"\n20 END\n")
	want, err := v.document.printStreamForText(v.document.text)
	if err != nil {
		t.Fatal(err)
	}

	v.runPrintCommand("print.document")

	if !bytes.Equal(sent(), want) {
		t.Errorf("printer got %q, want %q", sent(), want)
	}
	if !strings.Contains(notice(), "bytes") {
		t.Errorf("notice = %q, want a byte count", notice())
	}
}

func TestPrintBlockSendsOnlyTheMarkedText(t *testing.T) {
	v, sent, notice := printSpy(t, "one\ntwo\nthree\n")

	v.runPrintCommand("print.block")
	if len(sent()) != 0 || !strings.Contains(notice(), "marcas de bloco") {
		t.Fatalf("without markers: sent %q, notice %q", sent(), notice())
	}

	v.document.setCursor(documentPosition{line: 1}, false)
	v.document.markCurrentLine()
	v.runPrintCommand("print.block")
	if !strings.Contains(string(sent()), "two") || strings.Contains(string(sent()), "one") || strings.Contains(string(sent()), "three") {
		t.Errorf("printer got %q, want just the marked line", sent())
	}
}

func TestPrintEjectSendsAFormfeedAndPrinterErrorsAreReported(t *testing.T) {
	v, sent, _ := printSpy(t, "x")
	v.runPrintCommand("print.eject")
	if string(sent()) != "\f" {
		t.Errorf("eject sent %q, want a formfeed", sent())
	}

	var last string
	v.SetNotice(func(s string) { last = s })
	v.printer = func([]byte) error { return errors.New("sem papel") }
	v.runPrintCommand("print.document")
	if !strings.Contains(last, "sem papel") {
		t.Errorf("notice = %q, want the printer's error", last)
	}
	v.printer = nil
	v.runPrintCommand("print.document")
	if !strings.Contains(last, "nao esta disponivel") {
		t.Errorf("notice = %q, want an unavailable-printer message", last)
	}
}

func TestApplyPrintSetupValidatesBeforeStoring(t *testing.T) {
	v := NewGUIEditorView()
	d := v.document

	if err := v.applyPrintSetup("5", "4", "55", false, 2); err != nil {
		t.Fatal(err)
	}
	if d.printTopMargin != 5 || d.printLeftMargin != 4 || d.pageLength != 55 || d.formfeedBetween || d.formfeedAfter != 2 {
		t.Errorf("setup not stored: %+v", d)
	}

	for _, bad := range [][5]any{
		{"x", "0", "10", true, 1}, {"-1", "0", "10", true, 1}, {"0", "0", "0", true, 1},
		{"0", "10001", "10", true, 1}, {"0", "0", "10", true, 3},
	} {
		if err := v.applyPrintSetup(bad[0].(string), bad[1].(string), bad[2].(string), bad[3].(bool), bad[4].(int)); err == nil {
			t.Errorf("applyPrintSetup(%v): want an error", bad)
		}
	}
	if d.printTopMargin != 5 || d.pageLength != 55 {
		t.Error("an invalid setup must leave the stored one untouched")
	}
}

func TestExportPDFWritesAPDFAndProtectsFiles(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "main.dmx")
	v, _, notice := printSpy(t, "10 PRINT \"HI\"\n")
	v.SetPath(source)

	out := filepath.Join(dir, "main.pdf")
	v.exportPDFTo(out, false)
	data, err := os.ReadFile(out)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatalf("pdf = %q, %v; want a PDF file (notice %q)", data[:min(len(data), 8)], err, notice())
	}

	// Existing files are not replaced without confirmation (no window
	// here, so the view just refuses); overwrite=true replaces.
	if err := os.WriteFile(out, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	v.exportPDFTo(out, false)
	if got, _ := os.ReadFile(out); string(got) != "old" || !strings.Contains(notice(), "ja existe") {
		t.Errorf("existing file was touched: %q (notice %q)", got, notice())
	}
	v.exportPDFTo(out, true)
	if got, _ := os.ReadFile(out); !bytes.HasPrefix(got, []byte("%PDF")) {
		t.Errorf("overwrite=true did not replace the file: %q", got)
	}

	if err := os.WriteFile(source, []byte("source"), 0o644); err != nil {
		t.Fatal(err)
	}
	v.exportPDFTo(source, true)
	if got, _ := os.ReadFile(source); string(got) != "source" || !strings.Contains(notice(), "proprio documento") {
		t.Errorf("the document itself was overwritten: %q (notice %q)", got, notice())
	}
}

func TestGUIEditorPrintMenuMirrorsTheTUIMenuAndDispatches(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	menu := e.PrintMenu()
	commands := 0
	for _, item := range menu.Items {
		if !item.IsSeparator {
			commands++
		}
	}
	if menu.Label != "Imprimir" || commands != len(menuCommandsFor('P')) {
		t.Fatalf("menu = %q with %d commands, want Imprimir with the TUI's %d", menu.Label, commands, len(menuCommandsFor('P')))
	}

	var sent []byte
	e.view.printer = func(b []byte) error { sent = b; return nil }
	e.view.SetText("hello\n")
	findMenuItem(t, menu, "Print").Action()
	if !strings.Contains(string(sent), "hello") {
		t.Errorf("menu Print sent %q", sent)
	}
	// Setup/PDF open Fyne dialogs; with no window they must be no-ops.
	findMenuItem(t, menu, "Setup...").Action()
	findMenuItem(t, menu, "Export PDF... (WIB)").Action()
}
