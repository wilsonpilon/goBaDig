package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

func TestParseCompileOverridesReadsEveryFlag(t *testing.T) {
	args := []string{
		"programa.dmx",
		"--initial-line", "100",
		"--line-increment", "20",
		"--tab-size", "2",
		"--no-rem-header",
		"--translate-unicode",
		"--convert-print", "print",
		"--strip-then-goto", "t",
		"--strip-spaces",
		"--capitalize-all",
		"--variable-report",
		"--line-report",
		"--print-reports-to-console",
		"--lexer-report",
		"--parser-report",
		"--label-report",
		"--verbose-level", "5",
	}
	o, err := parseCompileOverrides(args)
	if err != nil {
		t.Fatalf("parseCompileOverrides: %v", err)
	}
	if o.initialLine == nil || *o.initialLine != 100 {
		t.Fatalf("initialLine = %v, want 100", o.initialLine)
	}
	if o.lineIncrement == nil || *o.lineIncrement != 20 {
		t.Fatalf("lineIncrement = %v, want 20", o.lineIncrement)
	}
	if o.tabSize == nil || *o.tabSize != 2 {
		t.Fatalf("tabSize = %v, want 2", o.tabSize)
	}
	if o.remHeader == nil || *o.remHeader != false {
		t.Fatalf("remHeader = %v, want false", o.remHeader)
	}
	if o.translateUnicode == nil || *o.translateUnicode != true {
		t.Fatalf("translateUnicode = %v, want true", o.translateUnicode)
	}
	if o.convertPrint == nil || *o.convertPrint != "PRINT" {
		t.Fatalf("convertPrint = %v, want PRINT", o.convertPrint)
	}
	if o.stripThenGoto == nil || *o.stripThenGoto != "T" {
		t.Fatalf("stripThenGoto = %v, want T", o.stripThenGoto)
	}
	if o.stripSpaces == nil || *o.stripSpaces != true {
		t.Fatalf("stripSpaces = %v, want true", o.stripSpaces)
	}
	if o.capitalizeAll == nil || *o.capitalizeAll != true {
		t.Fatalf("capitalizeAll = %v, want true", o.capitalizeAll)
	}
	if o.variableReport == nil || *o.variableReport != true {
		t.Fatalf("variableReport = %v, want true", o.variableReport)
	}
	if o.lineReport == nil || *o.lineReport != true {
		t.Fatalf("lineReport = %v, want true", o.lineReport)
	}
	if o.printReportsToConsole == nil || *o.printReportsToConsole != true {
		t.Fatalf("printReportsToConsole = %v, want true", o.printReportsToConsole)
	}
	if o.lexerReport == nil || *o.lexerReport != true {
		t.Fatalf("lexerReport = %v, want true", o.lexerReport)
	}
	if o.parserReport == nil || *o.parserReport != true {
		t.Fatalf("parserReport = %v, want true", o.parserReport)
	}
	if o.labelReport == nil || *o.labelReport != true {
		t.Fatalf("labelReport = %v, want true", o.labelReport)
	}
	if o.verboseLevel == nil || *o.verboseLevel != 5 {
		t.Fatalf("verboseLevel = %v, want 5", o.verboseLevel)
	}
}

func TestParseCompileOverridesLeavesEverythingNilWhenNoFlagIsPresent(t *testing.T) {
	o, err := parseCompileOverrides([]string{"programa.dmx"})
	if err != nil {
		t.Fatalf("parseCompileOverrides: %v", err)
	}
	if o.initialLine != nil || o.lineIncrement != nil || o.tabSize != nil ||
		o.remHeader != nil || o.translateUnicode != nil ||
		o.convertPrint != nil || o.stripThenGoto != nil ||
		o.stripSpaces != nil || o.capitalizeAll != nil ||
		o.variableReport != nil || o.lineReport != nil || o.printReportsToConsole != nil ||
		o.lexerReport != nil || o.parserReport != nil || o.labelReport != nil ||
		o.verboseLevel != nil {
		t.Fatalf("parseCompileOverrides(no flags) = %+v, want every field nil", o)
	}
}

func TestParseCompileOverridesRejectsANonIntegerValue(t *testing.T) {
	if _, err := parseCompileOverrides([]string{"--initial-line", "abc"}); err == nil {
		t.Fatal("parseCompileOverrides(--initial-line abc): want error, got nil")
	}
}

func TestParseCompileOverridesRejectsAnUnknownConvertPrintValue(t *testing.T) {
	if _, err := parseCompileOverrides([]string{"--convert-print", "nope"}); err == nil {
		t.Fatal("parseCompileOverrides(--convert-print nope): want error, got nil")
	}
}

func TestParseCompileOverridesRejectsAnUnknownStripThenGotoValue(t *testing.T) {
	if _, err := parseCompileOverrides([]string{"--strip-then-goto", "nope"}); err == nil {
		t.Fatal("parseCompileOverrides(--strip-then-goto nope): want error, got nil")
	}
}

func TestStripCompileOverrideFlagsRemovesFlagsAndTheirValuesOnly(t *testing.T) {
	args := []string{"--initial-line", "100", "programa.dmx", "--no-rem-header"}
	got := stripCompileOverrideFlags(args)
	want := []string{"programa.dmx"}
	if len(got) != len(want) || got[0] != want[0] {
		t.Fatalf("stripCompileOverrideFlags(%v) = %v, want %v", args, got, want)
	}
}

func TestCompileOverridesApplyToOnlyTouchesPresentFields(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10, TabLength: 4, RemHeader: true}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	line := 500
	remHeader := false
	o := compileOverrides{initialLine: &line, remHeader: &remHeader}
	o.applyTo(settings, parser, reports)

	if settings.LineStart != 500 {
		t.Fatalf("LineStart = %d, want 500", settings.LineStart)
	}
	if settings.RemHeader {
		t.Fatal("RemHeader = true, want false")
	}
	// Untouched fields keep their original values.
	if settings.LineStep != 10 || settings.TabLength != 4 {
		t.Fatalf("settings = %+v, want LineStep/TabLength unchanged", settings)
	}
	if parser.Translate || parser.ConvertPrint != "" || parser.StripThenGoto != "" {
		t.Fatalf("parser = %+v, want every field left at its zero value", parser)
	}
	if settings.StripSpaces || settings.CapitalizeAll {
		t.Fatalf("settings = %+v, want StripSpaces/CapitalizeAll left at their zero value", settings)
	}
	if reports.Variable || reports.Line || reports.PrintToConsole {
		t.Fatalf("reports = %+v, want every field left at its zero value", reports)
	}
}

func TestCompileOverridesApplyToSetsStripSpacesAndCapitalizeAll(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	stripSpaces, capitalizeAll := true, true
	o := compileOverrides{stripSpaces: &stripSpaces, capitalizeAll: &capitalizeAll}
	o.applyTo(settings, parser, reports)

	if !settings.StripSpaces || !settings.CapitalizeAll {
		t.Fatalf("settings = %+v, want both StripSpaces and CapitalizeAll true", settings)
	}
}

func TestCompileOverridesApplyToSetsVariableLineAndPrintReports(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	variableReport, lineReport, printToConsole := true, true, true
	o := compileOverrides{variableReport: &variableReport, lineReport: &lineReport, printReportsToConsole: &printToConsole}
	o.applyTo(settings, parser, reports)

	if !reports.Variable || !reports.Line || !reports.PrintToConsole {
		t.Fatalf("reports = %+v, want all 3 true", reports)
	}
}

func TestCompileOverridesApplyToSetsLexerAndParserReports(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	lexerReport, parserReport := true, true
	o := compileOverrides{lexerReport: &lexerReport, parserReport: &parserReport}
	o.applyTo(settings, parser, reports)

	if !reports.Lexer || !reports.Parser {
		t.Fatalf("reports = %+v, want both Lexer and Parser true", reports)
	}
}

func TestCompileOverridesApplyToSetsLabelReport(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	labelReport := true
	o := compileOverrides{labelReport: &labelReport}
	o.applyTo(settings, parser, reports)

	if !settings.LabelReport {
		t.Fatalf("settings = %+v, want LabelReport true", settings)
	}
}

func TestCompileOverridesApplyToSetsVerboseLevel(t *testing.T) {
	settings := &core.CompileSettings{LineStart: 10, LineStep: 10}
	parser := msx.NewParser()
	reports := &core.ReportSettings{}

	level := 5
	o := compileOverrides{verboseLevel: &level}
	o.applyTo(settings, parser, reports)

	if reports.VerboseLevel != 5 {
		t.Fatalf("reports.VerboseLevel = %d, want 5", reports.VerboseLevel)
	}
}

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
