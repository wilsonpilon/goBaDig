package core

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// ReportSettings controls the diagnostic reports that run ALONGSIDE a
// compile without changing the generated Classic code itself - unlike
// LABEL_REPORT (a CompileSettings field: it changes Generate's own
// rendered text, ver CompileSettings' own doc comment), these 2
// (Fase 3a of Bloco 5; Lexer/Parser dumps follow in Fase 3b) each
// become their own file (or print to console, PrintToConsole) next to
// the main compiled output - mirrors badig.py's own var_report/
// line_report settings plus the shared print_report toggle.
//
// A nil *ReportSettings (passed to RunWithReports) means "no reports
// at all", behaving exactly like plain Run.
type ReportSettings struct {
	Variable bool
	Line     bool

	// PrintToConsole mirrors PRINT_REPORTS_TO_CONSOLE (badig.py's
	// print_report) - when set, every report this struct asks for
	// prints to stdout instead of writing "<basePath>_<kind>.txt".
	PrintToConsole bool
}

// RunWithReports is Run (Lex -> Parse -> Generate), plus writing or
// printing whichever reports is asks for - basePath is the compiled
// file's own path without its extension (same "base" every platform's
// CompileFile already computes for its own .amx/.bmx-equivalent
// outputs), reused here as "<basePath>_<kind>.txt"'s own prefix.
//
// VariableMap/LineReport are populated on the returned GenerateResult
// UNCONDITIONALLY (ver Generate's own doc comment) - reports only
// decides whether a REPORT FILE gets written from them, never whether
// they get computed at all.
func RunWithReports(ctx *CompileContext, platform Platform, basePath string, reports *ReportSettings) (GenerateResult, error) {
	tokens, err := Lex(ctx, platform)
	if err != nil {
		return GenerateResult{}, err
	}
	tokens, err = Parse(ctx, tokens, platform)
	if err != nil {
		return GenerateResult{}, err
	}
	result, err := Generate(ctx, tokens, platform)
	if err != nil {
		return GenerateResult{}, err
	}
	if reports == nil {
		return result, nil
	}

	if reports.Variable {
		if err := writeReport(basePath, "variables", formatVariableReport(result.VariableMap), reports.PrintToConsole); err != nil {
			return GenerateResult{}, err
		}
	}
	if reports.Line {
		if err := writeReport(basePath, "lines", formatLineReport(result.LineReport), reports.PrintToConsole); err != nil {
			return GenerateResult{}, err
		}
	}
	return result, nil
}

// formatVariableReport mirrors the VARIABLE_REPORT line shape
// (badig.py:2015-2022): "{alias}:{longName}" - alias FIRST, the
// original's own order, confirmed reading `f'{v[1]}:{v[0].split("@")
// [0]}'` - sorted by (alias, longName) DESCENDING (`reverse=True`
// there). variableMap keys are "longName@file" (ver SymbolTables.
// Declares' own doc comment); the file suffix is dropped here, same
// as the original's own `.split("@")[0]`.
func formatVariableReport(variableMap map[string]string) []string {
	type entry struct{ alias, long string }
	entries := make([]entry, 0, len(variableMap))
	for key, alias := range variableMap {
		long, _, _ := strings.Cut(key, "@")
		entries = append(entries, entry{alias: alias, long: long})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].alias != entries[j].alias {
			return entries[i].alias > entries[j].alias
		}
		return entries[i].long > entries[j].long
	})
	lines := make([]string, len(entries))
	for i, e := range entries {
		lines[i] = fmt.Sprintf("%s:%s", e.alias, e.long)
	}
	return lines
}

// formatLineReport mirrors the LINE_REPORT line shape
// (badig.py:2024-2032): "{classicLine} - {dignifiedLine}", or
// "{classicLine} - Auto generated" when the Dignified line is 0 (the
// synthetic PROGRAM/header position, ver pass4Numbering's own doc
// comments on both the real NEWLINE case and the REM header's manual
// entries). Unlike the original (which pops its own first entry,
// `report_list.pop(0)`, badig.py:2032): badig.py's own lex() inserts
// a synthetic NEWLINE right after PROGRAM (badig.py:418-419, already
// confirmed in a previous round - ver OUTLINE.md's INCLUDE "Achado -
// limites exatos da mesclagem"), which its line_report collection
// counts as a bogus first entry; core.Lex here never inserts that
// synthetic NEWLINE to begin with, so there is nothing to pop.
func formatLineReport(lineReport []LineCorrespondence) []string {
	lines := make([]string, len(lineReport))
	for i, l := range lineReport {
		dignified := fmt.Sprintf("%d", l.DignifiedLine)
		if l.DignifiedLine == 0 {
			dignified = "Auto generated"
		}
		lines[i] = fmt.Sprintf("%d - %s", l.ClassicLine, dignified)
	}
	return lines
}

// writeReport prints lines to stdout (printToConsole) or saves them to
// "<basePath>_<kind>.txt" with CRLF line endings - same convention
// every platform's own CompileFile already uses for its main .amx/
// .p/.azs-equivalent output (ver each package's own CompileFile doc
// comment). Deliberately NOT byte-for-byte equivalent to
// report_output's own Python formatting (header text, "\r"-only
// newlines) - nothing consumes these files programmatically, they're
// human debug dumps, so a clear Go-idiomatic shape is enough; the
// DATA each one reports (badig.py:1881-1894) is what's replicated.
func writeReport(basePath, kind string, lines []string, printToConsole bool) error {
	if printToConsole {
		for _, l := range lines {
			fmt.Println(l)
		}
		return nil
	}
	path := basePath + "_" + kind + ".txt"
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\r\n") + "\r\n"
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
