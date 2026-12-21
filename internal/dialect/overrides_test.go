package dialect

import (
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
