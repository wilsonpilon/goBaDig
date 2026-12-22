package edit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

func compileDiagnostic(path string, number, column int, message string) error {
	d := core.Diagnostic{
		Message: message,
		Pos: &core.Position{
			Source: []core.Line{{Number: 0, Text: "PROGRAM"}, {Number: number, Text: "x", File: path}},
			Line:   1, Column: column,
		},
	}
	return fmt.Errorf("compile %s: %w", filepath.Base(path), d)
}

func TestCompileErrorMovesTheCursorAndHighlightsTheLine(t *testing.T) {
	path := writeFile(t, t.TempDir(), "main.dmx", "one\ntwo\nthree\n")
	e := NewGUIEditor(nil, nil, func(p string) (string, error) {
		return "", compileDiagnostic(p, 2, 3, "invalid thing")
	})
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}

	e.compileClicked()

	if e.view.CursorLine() != 2 || e.view.CursorColumn() != 3 {
		t.Errorf("cursor at line %d, column %d, want 2/3", e.view.CursorLine(), e.view.CursorColumn())
	}
	if e.view.errorLine != 2 {
		t.Errorf("errorLine = %d, want 2", e.view.errorLine)
	}
	if want := "erro na linha 2, coluna 3: invalid thing"; e.message.Text != want {
		t.Errorf("message = %q, want %q", e.message.Text, want)
	}

	// The highlight goes away with the next edit.
	e.view.TypedRune('x')
	if e.view.errorLine != 0 {
		t.Error("an edit must clear the error highlight")
	}
}

func TestErrorHighlightColorsTheWholeRow(t *testing.T) {
	v := NewGUIEditorView()
	v.SetText("one\ntwo\n")
	v.layoutDocument(v.MinSize())
	v.showErrorAt(2, 1)

	row := v.renderRow(v.document.rows[1])
	for i, cell := range row.Cells {
		if bg := cell.Style.BackgroundColor(); bg != guiEditorErrorColor {
			t.Fatalf("cell %d background = %v, want the error color across the whole row", i, bg)
		}
	}
	other := v.renderRow(v.document.rows[0])
	if other.Cells[0].Style.BackgroundColor() == guiEditorErrorColor {
		t.Error("only the error line is highlighted")
	}
	v.clearError()
	if v.errorLine != 0 {
		t.Error("clearError must drop the highlight")
	}
}

func TestCompileErrorsInAnotherFileOrWithoutPositionOnlyShowText(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "main.dmx", "one\ntwo\n")
	include := filepath.Join(dir, "lib.dmx")
	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}

	e.reportCompileError("erro ao compilar", compileDiagnostic(include, 9, 4, "bad include"))
	if e.view.errorLine != 0 || !strings.Contains(e.message.Text, "lib.dmx, linha 9") {
		t.Errorf("errorLine=%d message=%q, want the other file named and no highlight here", e.view.errorLine, e.message.Text)
	}

	e.reportCompileError("erro ao executar", errors.New("openmsx not found in PATH"))
	if e.message.Text != "erro ao executar: openmsx not found in PATH" {
		t.Errorf("message = %q", e.message.Text)
	}
}

func TestExecuteSavesThenRunsWithTheChosenBackend(t *testing.T) {
	path := writeFile(t, t.TempDir(), "game.dmx", "old")
	e := NewGUIEditor(nil, nil, nil)
	var gotPath, gotBackend, onDisk string
	e.SetExecute(func(p, backend string) (string, error) {
		gotPath, gotBackend = p, backend
		data, _ := os.ReadFile(p)
		onDisk = string(data)
		return "executando game.dsk no emulador", nil
	}, func(p string) []string {
		if strings.HasSuffix(p, ".dmx") {
			return []string{"openmsx", "fmsx"}
		}
		return nil
	})
	if e.backend.Visible() {
		t.Error("the chooser must stay hidden until a file with emulators is open")
	}
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	if !e.backend.Visible() || e.backend.Selected != "openmsx" {
		t.Fatalf("visible=%v selected=%q, want the chooser shown on the default emulator", e.backend.Visible(), e.backend.Selected)
	}

	e.backend.SetSelected("fmsx")
	e.view.TypedRune('X')
	e.executeClicked()
	if gotPath != path || gotBackend != "fmsx" || onDisk != "Xold" {
		t.Errorf("run(%q, %q) with %q on disk, want the saved text run on fmsx", gotPath, gotBackend, onDisk)
	}
	if e.message.Text != "executando game.dsk no emulador" {
		t.Errorf("message = %q", e.message.Text)
	}

	// Switching to a file with no emulator hides the chooser again.
	asm := writeFile(t, t.TempDir(), "rotina.asm", "nop")
	if err := e.OpenFile(asm); err != nil {
		t.Fatal(err)
	}
	if e.backend.Visible() {
		t.Error("an .asm has no emulator: the chooser must hide")
	}
}

func TestExecuteWithoutAFileOrRunnerExplainsWhy(t *testing.T) {
	e := NewGUIEditor(nil, nil, nil)
	e.executeClicked()
	if e.message.Text != "nada para executar" {
		t.Errorf("message = %q", e.message.Text)
	}
	e.path = "x.dmx"
	e.executeClicked()
	if e.message.Text != "execucao nao disponivel" {
		t.Errorf("message = %q", e.message.Text)
	}
}

func TestRealCompilerErrorIsLocatedInTheEditedFile(t *testing.T) {
	path := writeFile(t, t.TempDir(), "bad.dmx", "print 1\nfunc .broken()\n")
	e := NewGUIEditor(nil, nil, func(p string) (string, error) {
		_, _, err := msx.CompileFile(p, nil, nil, nil)
		return "", err
	})
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	e.compileClicked()
	if e.view.errorLine == 0 || !strings.HasPrefix(e.message.Text, "erro na linha") {
		t.Errorf("a real FUNC-without-RET error must be pinned to a line: errorLine=%d message=%q", e.view.errorLine, e.message.Text)
	}
}

func TestShowErrorAtIsWhatTheFileManagerCalls(t *testing.T) {
	path := writeFile(t, t.TempDir(), "main.dmx", "a\nb\nc\n")
	e := NewGUIEditor(nil, nil, nil)
	if err := e.OpenFile(path); err != nil {
		t.Fatal(err)
	}
	e.ShowErrorAt(3, 1)
	if e.view.CursorLine() != 3 || e.view.errorLine != 3 {
		t.Errorf("cursor line %d, errorLine %d, want 3/3", e.view.CursorLine(), e.view.errorLine)
	}
}
