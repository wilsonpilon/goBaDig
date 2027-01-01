package zxspectrum

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// TestCompileFileInsertsRemxAtItsAbsoluteLine is an end-to-end test
// for REMX, confirmed against the real badig.py's own output for
// examples/zxspectrum/graphics.dzs's own "REMX 1000,32" line.
func TestCompileFileInsertsRemxAtItsAbsoluteLine(t *testing.T) {
	dir := t.TempDir()
	dzsPath := filepath.Join(dir, "remx.dzs")
	source := "CLS\nPRINT \"HI\"\nREMX 1000,8\n"
	if err := os.WriteFile(dzsPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	azsPath, _, err := CompileFile(dzsPath, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	content, err := os.ReadFile(azsPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "10 REM Converted by goBaDig 2026\r\n" +
		"20 REM https://github.com/wilsonpilon/goBaDig\r\n" +
		"30 CLS\r\n" +
		"40 PRINT \"HI\"\r\n" +
		"1000 REM 00000000\r\n"
	if string(content) != want {
		t.Fatalf("azs content = %q, want %q", content, want)
	}
}

// TestCompileFileRendersA128KTokenByteAsARawEscape confirms a REMX
// fill byte that collides with the SPECTRUM/PLAY token codes under
// SP_MODEL=128 renders as the braced raw escape ("\{A3}"), never the
// bare graphic escape ("\A3") those two codes would otherwise use -
// mirrors parse_remx's own model-aware branch
// (tokenizer_zxspectrum.py:280).
func TestCompileFileRendersA128KTokenByteAsARawEscape(t *testing.T) {
	dir := t.TempDir()
	dzsPath := filepath.Join(dir, "remx128.dzs")
	source := "##BB:SP_MODEL=128\nREMX 500,2,163\nCLS\n"
	if err := os.WriteFile(dzsPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	azsPath, _, err := CompileFile(dzsPath, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	content, err := os.ReadFile(azsPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(content); !strings.Contains(got, "500 REM \\{A3}\\{A3}\r\n") {
		t.Fatalf("azs content = %q, want a line with \\{A3}\\{A3}", got)
	}
}

func TestCompileFileFailsWhenRemxCollidesWithAnExistingLine(t *testing.T) {
	dir := t.TempDir()
	dzsPath := filepath.Join(dir, "collide.dzs")
	source := "REMX 10,4\nCLS\n"
	if err := os.WriteFile(dzsPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CompileFile(dzsPath, nil, nil); err == nil {
		t.Fatal("CompileFile: want an error for a REMX line already used by the program, got nil")
	}
}

func TestCompileFileFailsWhenRemxIsNotAloneOnItsLine(t *testing.T) {
	dir := t.TempDir()
	dzsPath := filepath.Join(dir, "misplaced.dzs")
	source := "CLS\nPRINT 1: REMX 20,4\n"
	if err := os.WriteFile(dzsPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CompileFile(dzsPath, nil, nil); err == nil {
		t.Fatal("CompileFile: want an error for REMX not alone on its line, got nil")
	}
}

func TestExtractRemxLinesLeavesAnOrdinaryWordStartingWithRemxAlone(t *testing.T) {
	lines := []core.Line{{Number: 1, Text: "remxify = 5"}}
	out, entries, err := extractRemxLines(lines, "48")
	if err != nil {
		t.Fatalf("extractRemxLines: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %v, want none (\"remxify\" is not the REMX directive)", entries)
	}
	if out[0].Text != "remxify = 5" {
		t.Fatalf("line text = %q, want it untouched", out[0].Text)
	}
}
