package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunCompileHonorsAnInitialLineOverride confirms the --initial-
// line flag reaches the actual generated listing end to end through
// Run(), without persisting the override - runCompile opens the real
// default settings store (config.OpenDefault), same accepted,
// idempotent real-environment touch as TestRunCompileDispatchesAsmFilesToAsmsx
// above (EnsureOptionDefaults only ever seeds a missing row, never
// overwrites one the user already set; the override itself is never
// written back, by design).
func TestRunCompileHonorsAnInitialLineOverride(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	handled, code := Run([]string{"--initial-line", "777", dmxPath})
	if !handled || code != 0 {
		t.Fatalf("Run(--initial-line 777 %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
	}
	listing, err := os.ReadFile(filepath.Join(dir, "programa.amx"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(listing), "777 ") {
		t.Fatalf("listing = %q, want it to start with line 777", listing)
	}
}

// TestRunCompileHonorsStripSpacesAndCapitalizeAllOverrides mirrors
// TestRunCompileHonorsAnInitialLineOverride above, for the 2 flags
// Bloco 5, Fase 2 added.
func TestRunCompileHonorsStripSpacesAndCapitalizeAllOverrides(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	handled, code := Run([]string{"--no-rem-header", "--strip-spaces", "--capitalize-all", dmxPath})
	if !handled || code != 0 {
		t.Fatalf("Run(--no-rem-header --strip-spaces --capitalize-all %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
	}
	listing, err := os.ReadFile(filepath.Join(dir, "programa.amx"))
	if err != nil {
		t.Fatal(err)
	}
	want := "10PRINT1"
	if strings.TrimRight(string(listing), "\r\n") != want {
		t.Fatalf("listing = %q, want %q", listing, want)
	}
}

// TestRunCompileHonorsVariableAndLineReportOverrides mirrors
// TestRunCompileHonorsStripSpacesAndCapitalizeAllOverrides above, for
// the 2 reports Bloco 5, Fase 3a added.
func TestRunCompileHonorsVariableAndLineReportOverrides(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("counter=0\nprint counter\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	handled, code := Run([]string{"--no-rem-header", "--variable-report", "--line-report", dmxPath})
	if !handled || code != 0 {
		t.Fatalf("Run(--no-rem-header --variable-report --line-report %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
	}
	varContent, err := os.ReadFile(filepath.Join(dir, "programa_variables.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(varContent), ":counter") {
		t.Fatalf("variables report = %q, want it to contain %q", varContent, ":counter")
	}
	lineContent, err := os.ReadFile(filepath.Join(dir, "programa_lines.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lineContent), "10 - 1") {
		t.Fatalf("lines report = %q, want it to contain %q", lineContent, "10 - 1")
	}
}

// TestRunCompileHonorsLexerAndParserReportOverrides mirrors
// TestRunCompileHonorsVariableAndLineReportOverrides above, for the 2
// reports Bloco 5, Fase 3b added.
func TestRunCompileHonorsLexerAndParserReportOverrides(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	handled, code := Run([]string{"--no-rem-header", "--lexer-report", "--parser-report", dmxPath})
	if !handled || code != 0 {
		t.Fatalf("Run(--no-rem-header --lexer-report --parser-report %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
	}
	lexerContent, err := os.ReadFile(filepath.Join(dir, "programa_lexer.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToUpper(string(lexerContent)), "PRINT") {
		t.Fatalf("lexer report = %q, want it to contain %q", lexerContent, "PRINT")
	}
	parserContent, err := os.ReadFile(filepath.Join(dir, "programa_parser.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToUpper(string(parserContent)), "PRINT") {
		t.Fatalf("parser report = %q, want it to contain %q", parserContent, "PRINT")
	}
}

// TestRunCompileHonorsLabelReportOverride mirrors
// TestRunCompileHonorsLexerAndParserReportOverrides above, for the
// LABEL_REPORT flag Bloco 5, Fase 3c added - unlike every other
// report, this one is NOT a separate file: it shows up inline in the
// generated listing itself.
func TestRunCompileHonorsLabelReportOverride(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("goto {dest}\n{dest}\nprint 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	handled, code := Run([]string{"--no-rem-header", "--label-report", dmxPath})
	if !handled || code != 0 {
		t.Fatalf("Run(--no-rem-header --label-report %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
	}
	listing, err := os.ReadFile(filepath.Join(dir, "programa.amx"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(listing), "'>dest") || !strings.Contains(string(listing), "'<dest") {
		t.Fatalf("listing = %q, want it to contain both \"'>dest\" and \"'<dest\"", listing)
	}
}

// TestRunCompileHonorsVerboseLevelOverride mirrors
// TestRunCompileHonorsLabelReportOverride above, for the
// --verbose-level flag Bloco 5, Fase 4 added.
func TestRunCompileHonorsVerboseLevelOverride(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout := captureStdout(t, func() {
		handled, code := Run([]string{"--no-rem-header", "--verbose-level", "4", dmxPath})
		if !handled || code != 0 {
			t.Fatalf("Run(--no-rem-header --verbose-level 4 %s): handled=%v code=%d, want true/0", dmxPath, handled, code)
		}
	})
	if !strings.Contains(stdout, "Basic Dignified: MSX") || !strings.Contains(stdout, "Loading file:") {
		t.Fatalf("stdout = %q, want it to contain the level 3/4 progress messages", stdout)
	}
}

// captureStdout redirects os.Stdout for the duration of fn, returning
// everything written to it - needed here since runCompile's own
// "Convertido: ..." success message (and, since Bloco 5 Fase 4, the
// VERBOSE_LEVEL progress cascade) writes to os.Stdout directly.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = old

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestRunCompileRejectsAnInvalidOverrideBeforeTouchingAnyFile(t *testing.T) {
	handled, code := Run([]string{"--initial-line", "not-a-number", "programa.dmx"})
	if !handled || code != 1 {
		t.Fatalf("Run(--initial-line not-a-number ...): handled=%v code=%d, want true/1", handled, code)
	}
}
