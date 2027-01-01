package zx81

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// TestCompileFileInsertsRemxAtItsAbsoluteLine is an end-to-end
// regression test for the real bug found testing examples/zx81/
// mcode-ok.dzx against the v2.3.0 build: "remx 0,256,\"0\"" used to
// reach the Lexer as ordinary text and get mangled into a nonsense
// long-variable-name assignment ("let z0,256,\"0\"") instead of
// reserving a REM line - confirmed against the real badig.py's own
// output for this exact source.
func TestCompileFileInsertsRemxAtItsAbsoluteLine(t *testing.T) {
	dir := t.TempDir()
	dzxPath := filepath.Join(dir, "mcode.dzx")
	source := "remx 0,8,\"0\"\n\ncls\nprint \"hi\"\n"
	if err := os.WriteFile(dzxPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	azxPath, _, err := CompileFile(dzxPath, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	content, err := os.ReadFile(azxPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "0 REM 00000000\r\n" +
		"10 REM Converted by goBaDig 2026\r\n" +
		"20 REM https://github.com/wilsonpilon/goBaDig\r\n" +
		"30 cls\r\n" +
		"40 print \"hi\"\r\n"
	if string(content) != want {
		t.Fatalf("azx content = %q, want %q", content, want)
	}
}

func TestCompileFileFailsWhenRemxCollidesWithAnExistingLine(t *testing.T) {
	dir := t.TempDir()
	dzxPath := filepath.Join(dir, "collide.dzx")
	source := "remx 10,4\n\ncls\nprint 1\n"
	if err := os.WriteFile(dzxPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CompileFile(dzxPath, nil, nil); err == nil {
		t.Fatal("CompileFile: want an error for a remx line already used by the program, got nil")
	}
}

func TestCompileFileFailsWhenRemxIsNotAloneOnItsLine(t *testing.T) {
	dir := t.TempDir()
	dzxPath := filepath.Join(dir, "misplaced.dzx")
	source := "cls\nprint 1: remx 20,4\n"
	if err := os.WriteFile(dzxPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CompileFile(dzxPath, nil, nil); err == nil {
		t.Fatal("CompileFile: want an error for remx not alone on its line, got nil")
	}
}

func TestExtractRemxLinesLeavesAnOrdinaryWordStartingWithRemxAlone(t *testing.T) {
	lines := []core.Line{{Number: 1, Text: "remxify = 5"}}
	out, entries, err := extractRemxLines(lines)
	if err != nil {
		t.Fatalf("extractRemxLines: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %v, want none (\"remxify\" is not the remx directive)", entries)
	}
	if out[0].Text != "remxify = 5" {
		t.Fatalf("line text = %q, want it untouched", out[0].Text)
	}
}
