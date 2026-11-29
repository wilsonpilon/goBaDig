package msx

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// parseLines lexes and parses (passes 1-5, gated the same way
// core.Parse always gates 4/5 to the main file) a small Dignified MSX
// program, returning the final token stream.
func parseLines(t *testing.T, lines ...string) ([]core.Token, *core.CompileContext) {
	t.Helper()
	source := make([]core.Line, 0, len(lines)+1)
	source = append(source, core.Line{Number: 0, Text: "PROGRAM", File: "test"})
	for i, l := range lines {
		source = append(source, core.Line{Number: i + 1, Text: l, File: "test.dmx"})
	}
	ctx := &core.CompileContext{
		Source:       source,
		Settings:     &core.CompileSettings{LineStart: 10, LineStep: 10},
		Symbols:      core.NewSymbolTables(),
		IncludeStack: []string{"test.dmx"},
	}
	platform := core.Platform{Description: Description, Lexer: Lexer{}, Parser: NewParser()}

	tokens, err := core.Lex(ctx, platform)
	if err != nil {
		t.Fatalf("core.Lex(%v): %v", lines, err)
	}
	tokens, err = core.Parse(ctx, tokens, platform)
	if err != nil {
		t.Fatalf("core.Parse(%v): %v", lines, err)
	}
	return tokens, ctx
}

// renamedValues returns the (possibly renamed) Value of every
// identifier-shaped token left in the stream, skipping structural
// tokens (including the line numbers core Pass 4 now inserts - these
// tests are about variable renaming/Pass 5, not numbering, which has
// its own tests in internal/core/pipeline_test.go), in source order.
func renamedValues(tokens []core.Token) []string {
	var out []string
	for _, tok := range tokens {
		switch tok.Kind {
		case core.KindProgram, core.KindNewline, core.KindEOF, core.KindLineNumber:
			continue
		}
		out = append(out, tok.String())
	}
	return out
}

// parseLinesWithParser is parseLines, but letting the caller pass a
// pre-configured *Parser (set ConvertPrint/StripThenGoto/Translate
// before calling) instead of always getting NewParser()'s defaults.
func parseLinesWithParser(t *testing.T, parser *Parser, lines ...string) []core.Token {
	t.Helper()
	source := make([]core.Line, 0, len(lines)+1)
	source = append(source, core.Line{Number: 0, Text: "PROGRAM", File: "test"})
	for i, l := range lines {
		source = append(source, core.Line{Number: i + 1, Text: l, File: "test.dmx"})
	}
	ctx := &core.CompileContext{
		Source:       source,
		Settings:     &core.CompileSettings{LineStart: 10, LineStep: 10},
		Symbols:      core.NewSymbolTables(),
		IncludeStack: []string{"test.dmx"},
	}
	platform := core.Platform{Description: Description, Lexer: Lexer{}, Parser: parser}

	tokens, err := core.Lex(ctx, platform)
	if err != nil {
		t.Fatalf("core.Lex(%v): %v", lines, err)
	}
	tokens, err = core.Parse(ctx, tokens, platform)
	if err != nil {
		t.Fatalf("core.Parse(%v): %v", lines, err)
	}
	return tokens
}

func TestParseRenamesLongVariableToDescendingAlias(t *testing.T) {
	tokens, _ := parseLines(t, "print counter")
	got := renamedValues(tokens)
	want := []string{"print", "zz"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseReusesTheSameAliasForARepeatedLongName(t *testing.T) {
	tokens, _ := parseLines(t, "counter=counter+1")
	got := renamedValues(tokens)
	// Both occurrences of "counter" must get the SAME alias:
	// [alias, "=", alias, "+", "1"].
	if len(got) != 5 || got[0] != got[2] {
		t.Fatalf("got %v, want [alias = alias + 1] with both aliases equal", got)
	}
}

func TestParseGivesDifferentLongNamesDifferentDescendingAliases(t *testing.T) {
	tokens, _ := parseLines(t, "print first", "print second")
	got := renamedValues(tokens)
	want := []string{"print", "zz", "print", "zy"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v (descending from zz)", got, want)
	}
}

func TestParseLeavesAnAlreadyShortNameUnchangedAndReservesIt(t *testing.T) {
	tokens, ctx := parseLines(t, "print ab")
	got := renamedValues(tokens)
	want := []string{"print", "ab"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !ctx.Symbols.HardShortVars["ab"] {
		t.Fatal("short name \"ab\" was not reserved in HardShortVars")
	}
}

func TestParseKeepsATildePrefixedNameVerbatimAndDropsTheTilde(t *testing.T) {
	tokens, ctx := parseLines(t, "print ~longname")
	got := renamedValues(tokens)
	want := []string{"print", "longname"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v (no \"~\" token, name untouched)", got, want)
	}
	if !ctx.Symbols.HardLongVars["longname@test.dmx"] {
		t.Fatal("\"longname\" was not registered in HardLongVars")
	}
}

// TestEndToEndLexParseGenerateRenamesVariables is the full pipeline
// (Lex -> Parse -> Generate), on a small but real Dignified MSX
// program - not just Lex+Parse like the tests above. It's the actual
// proof that Bloco 1's "v1" interfaces and Bloco 2's MSX Description/
// Lexer/Parser fit together end to end, same spirit as the fake-
// platform test in internal/core/pipeline_test.go, now with real
// vocabulary instead of a stand-in.
func TestEndToEndLexParseGenerateRenamesVariables(t *testing.T) {
	ctx, platform := contextPlatform(t, "counter=0", "print counter", "print ~kept")
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 zz=0", "20 print zz", "30 print kept"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndCallShorthandExcludesIdentifierFromRenaming confirms
// badig_msx.py's own pass_1 (570-587): a Dignified `_` not at the end
// of a line is MSX's CALL shorthand ("_myroutine" == "CALL
// myroutine"), and the identifier right after it must NOT be renamed
// to its 2-letter alias - even though the SAME name, used again
// elsewhere WITHOUT a preceding `_`, still gets renamed normally.
// Confirmed empirically against a real python badig.py run
// (/tmp/badig_test/mini_call2.dmx): "_myroutine" / "myroutine=5" /
// "print myroutine" -> "10 _myroutine" / "20 zz=5" / "30 print zz".
func TestEndToEndCallShorthandExcludesIdentifierFromRenaming(t *testing.T) {
	ctx, platform := contextPlatform(t, "_myroutine", "myroutine=5", "print myroutine")
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 _myroutine", "20 zz=5", "30 print zz"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndCallShorthandAtEndOfLineStillFusesLines confirms the
// OTHER use of the same `_` token (immediately followed by a NEWLINE)
// is left completely alone by Pass1 - it must still be the Dignified
// line-continuation separator, fused away by core's own
// pass3Includes, never mistaken for CALL shorthand just because it's
// also a lone `_`.
func TestEndToEndCallShorthandAtEndOfLineStillFusesLines(t *testing.T) {
	ctx, platform := contextPlatform(t, `print "a" _`, `print "b"`)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{`10 print "a" print "b"`}
	if len(result.Code) != len(want) || result.Code[0] != want[0] {
		t.Fatalf("got %v, want %v", result.Code, want)
	}
}

func TestPass5ExpandsCompoundAssignment(t *testing.T) {
	tokens := parseLinesWithParser(t, NewParser(), "ab+=5")
	got := renamedValues(tokens)
	want := []string{"ab", "=", "ab", "+", "5"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPass5ExpandsIncrementWithTrailingOne(t *testing.T) {
	tokens := parseLinesWithParser(t, NewParser(), "ab++")
	got := renamedValues(tokens)
	want := []string{"ab", "=", "ab", "+", "1"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPass5ReplacesTrueAndFalse(t *testing.T) {
	tokens := parseLinesWithParser(t, NewParser(), "print true", "print false")
	got := renamedValues(tokens)
	want := []string{"print", "-", "1", "print", "0"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPass5ConvertsPrintToQuestionMark(t *testing.T) {
	parser := NewParser()
	parser.ConvertPrint = "?"
	tokens := parseLinesWithParser(t, parser, "print ab")
	got := renamedValues(tokens)
	want := []string{"?", "ab"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPass5ConvertsQuestionMarkToPrint(t *testing.T) {
	parser := NewParser()
	parser.ConvertPrint = "p"
	tokens := parseLinesWithParser(t, parser, "? ab")
	got := renamedValues(tokens)
	want := []string{"print", "ab"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPass5StripsThenBeforeGoto(t *testing.T) {
	parser := NewParser()
	parser.StripThenGoto = "T"
	tokens := parseLinesWithParser(t, parser, "if ab=1 then goto 100")
	got := renamedValues(tokens)
	want := []string{"if", "ab", "=", "1", "goto", "100"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v (no \"then\")", got, want)
	}
}

func TestPass5StripsGotoAfterThen(t *testing.T) {
	parser := NewParser()
	parser.StripThenGoto = "G"
	tokens := parseLinesWithParser(t, parser, "if ab=1 then goto 100")
	got := renamedValues(tokens)
	want := []string{"if", "ab", "=", "1", "then", "100"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v (no \"goto\")", got, want)
	}
}

func TestPass5TranslatesUnicodeInsideAString(t *testing.T) {
	parser := NewParser()
	parser.Translate = true
	tokens := parseLinesWithParser(t, parser, `print "☺"`)
	got := renamedValues(tokens)
	want := []string{"print", `"A"`}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestEndToEndLabelAndVariableRenamingCoexist confirms core's new
// label resolution/line numbering (ver internal/core/pipeline_test.go
// for the mechanism's own tests, not repeated here) and MSX's
// existing variable renaming don't interfere with each other when
// they run in the same compile.
func TestEndToEndLabelAndVariableRenamingCoexist(t *testing.T) {
	ctx, platform := contextPlatform(t, "goto {dest}", "{dest}", "print longvar")
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 goto 20", "20 print zz"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndLoopLabelAndVariableRenamingCoexist is
// TestEndToEndLabelAndVariableRenamingCoexist but for a loop label
// (core's own mechanism tests are in internal/core/pipeline_test.go)
// - confirms the implicit goto a loop's closing `}` emits doesn't
// interfere with MSX's variable renaming either.
func TestEndToEndLoopLabelAndVariableRenamingCoexist(t *testing.T) {
	ctx, platform := contextPlatform(t, "keys{", "print longvar", "}")
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 print zz", "20 goto 10"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndDefineLabelAndVariableRenamingCoexist confirms a
// DEFINE's content can itself hold a label reference (real example:
// badig/examples/msx/CGK173.dmx's `pauseKEY`/`pauseANY` defines do
// exactly this with `{@}`) and that core's DEFINE expansion (Pass 1)
// runs early enough for the spliced-in `{here}` to still be resolved
// correctly by Pass 2/4, together with MSX's own variable renaming.
func TestEndToEndDefineLabelAndVariableRenamingCoexist(t *testing.T) {
	ctx, platform := contextPlatform(t,
		"define [chk][if a=0 then{here}]",
		"[chk]",
		"{here}",
		"print longvar",
	)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 if a=0 then 20", "20 print zz"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndFuncRetAndVariableRenamingCoexist confirms a FUNC's
// parameter/default (just an ordinary identifier at Pass 1 time, when
// FUNC/RET are parsed) still gets renamed like any other long
// variable once Pass 3/4 run afterward - both in the function's own
// body AND in the assignment a call site's expansion inserts.
func TestEndToEndFuncRetAndVariableRenamingCoexist(t *testing.T) {
	ctx, platform := contextPlatform(t,
		"func .f(longvar=longvar)",
		"print longvar",
		"ret",
		".f(5)",
	)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	// No wasted blank line before "print zz" - the function
	// definition's own marker (KindFunctionDefinition) is now
	// collapsed the same way a label is (pass3Includes' own
	// collapsesNewline, achado da rodada de fusão de linha pelo ":"):
	// the function's first real statement attaches directly to the
	// line number that would otherwise have gone to waste.
	want := []string{"10 print zz", "20 return", "30 zz=5:gosub 10"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndDeclareForcesAnExplicitAliasAndVariableRenamingCoexist
// confirms MSX's EXISTING Pass 3/4 (get_hard_variable/
// process_variable - no changes needed for DECLARE at all) correctly
// consult the Declares table core Pass 1's DECLARE (badig.py's
// get_declares) writes straight into: the declared variable gets
// EXACTLY the given alias, and the auto-allocator still works
// normally (and doesn't collide with it) for everything else.
func TestEndToEndDeclareForcesAnExplicitAliasAndVariableRenamingCoexist(t *testing.T) {
	ctx, platform := contextPlatform(t,
		"declare longvar:zq",
		"print longvar",
		"print othervar",
	)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 print zq", "20 print zz"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

func TestEndToEndToggleRemCoexistsWithMSXsOwnHashSymbol(t *testing.T) {
	ctx, platform := contextPlatform(t,
		"print #1,1",
		"#a",
		"print 999",
		"#a",
		"print 2",
	)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 print #1,1", "20 print 2"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v) - the lexer's lookahead for toggle-rem tags must not disturb MSX's own \"#\" file-channel symbol", i, result.Code[i], want[i], result.Code)
		}
	}
}

func TestEndToEndIncludeMergesARealFileFromDiskAndSharesVariableAllocation(t *testing.T) {
	dir := t.TempDir()
	includedPath := filepath.Join(dir, "sub.dmx")
	if err := os.WriteFile(includedPath, []byte("declare longvar:zq\nprint longvar\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	source := []core.Line{
		{Number: 0, Text: "PROGRAM", File: "test"},
		{Number: 1, Text: "print 1", File: "test.dmx"},
		{Number: 2, Text: `include "sub.dmx"`, File: "test.dmx"},
		{Number: 3, Text: "print othervar", File: "test.dmx"},
	}
	ctx := &core.CompileContext{
		Source:       source,
		Settings:     &core.CompileSettings{LineStart: 10, LineStep: 10},
		Symbols:      core.NewSymbolTables(),
		IncludeStack: []string{filepath.Join(dir, "test.dmx")},
		LoadFile:     func(p string) ([]core.Line, error) { return core.LoadLines(p, 4) },
	}
	platform := core.Platform{Description: Description, Lexer: Lexer{}, Parser: NewParser()}

	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 print 1", "20 print zq", "30 print zz"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v) - a real file read from disk via core.LoadLines must splice in, numbered only by the main file, with its own DECLARE visible to the main file's own variable allocation", i, result.Code[i], want[i], result.Code)
		}
	}
}

func TestEndToEndDignifiedCommentsCoexistWithMSXsOwnHashAndQuote(t *testing.T) {
	ctx, platform := contextPlatform(t,
		"'' ",
		"CHANGE GRAPH KIT",
		"v1.7.1",
		"",
		"Copyright (C) 1984-2023 - Fred Rique (farique)",
		"''",
		"###",
		"	MSX Basic Dignified version",
		"###",
		"",
		"## Sublime Build settings",
		"##BB:export_file=",
		`print "x" ' a normal trailing classic comment`,
		"print #1",
	)
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	// The "''" block (lines 2-7) becomes 5 real classic comment lines
	// (one per line in between, including the blank one); the "###"
	// block (8-10) and the two "##"/"##BB:" lines vanish without a
	// trace; "'" and "#" keep working normally outside those cases -
	// confirmed used for real this way in badig/examples/msx/CGK173.dmx's
	// own header.
	want := []string{
		"10 'CHANGE GRAPH KIT",
		"20 'v1.7.1",
		"30 '",
		"40 'Copyright (C) 1984-2023 - Fred Rique (farique)",
		// No space between the closing quote and "'" here - neither
		// is a reserved keyword, so Generate's real spacing rules
		// (ver pipeline.go's own Generate doc comment) don't insert
		// one; this matches the original's own behavior exactly
		// (purely value-based spacing), not a bug in this port.
		`50 print "x"' a normal trailing classic comment`,
		"60 print #1",
	}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndCapitalizeAllSkipsStringsAndComments covers Bloco 5,
// Fase 2 (OUTLINE.md): a real MSX compile with CAPITALIZE_ALL on
// uppercases a lowercase reserved word, but leaves a quoted string
// literal AND a REM comment's text (including the word "rem" itself -
// confirmed reading get_lit_line, the whole thing is ONE literal token
// in the original too, ver Description.LiteralTokenKinds' own doc
// comment) completely untouched.
func TestEndToEndCapitalizeAllSkipsStringsAndComments(t *testing.T) {
	ctx, platform := contextPlatform(t, `print "hello"`, "rem a Comment")
	ctx.Settings.CapitalizeAll = true
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{`10 PRINT "hello"`, "20 rem a Comment"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndStripSpacesRemovesGeneratesOwnPadding covers Bloco 5,
// Fase 2 (OUTLINE.md): a real MSX compile with STRIP_SPACES on glues
// the line together with no separators at all, including the line
// number's own otherwise-unconditional trailing space.
func TestEndToEndStripSpacesRemovesGeneratesOwnPadding(t *testing.T) {
	ctx, platform := contextPlatform(t, "print 1")
	ctx.Settings.StripSpaces = true
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10print1"}
	if strings.Join(result.Code, "|") != strings.Join(want, "|") {
		t.Fatalf("Code = %v, want %v", result.Code, want)
	}
}

// TestEndToEndRunWithReportsWritesVariableAndLineReports covers Bloco
// 5, Fase 3a (OUTLINE.md): a real MSX compile with VARIABLE_REPORT/
// LINE_REPORT on writes both files, with the REAL allocator's own
// renaming ("counter" -> "zz") showing up in the variables report.
func TestEndToEndRunWithReportsWritesVariableAndLineReports(t *testing.T) {
	ctx, platform := contextPlatform(t, "counter=0", "print counter")
	base := filepath.Join(t.TempDir(), "programa")

	result, err := core.RunWithReports(ctx, platform, base, &core.ReportSettings{Variable: true, Line: true})
	if err != nil {
		t.Fatalf("core.RunWithReports: %v", err)
	}
	if got := result.VariableMap["counter@test.dmx"]; got != "zz" {
		t.Fatalf("VariableMap[counter@test.dmx] = %q, want %q", got, "zz")
	}

	varContent, err := os.ReadFile(base + "_variables.txt")
	if err != nil {
		t.Fatalf("read variables report: %v", err)
	}
	if !strings.Contains(string(varContent), "zz:counter") {
		t.Fatalf("variables report = %q, want it to contain %q", varContent, "zz:counter")
	}

	lineContent, err := os.ReadFile(base + "_lines.txt")
	if err != nil {
		t.Fatalf("read lines report: %v", err)
	}
	if !strings.Contains(string(lineContent), "10 - 1") {
		t.Fatalf("lines report = %q, want it to contain %q", lineContent, "10 - 1")
	}
}

// TestEndToEndRunWithReportsWritesLexerAndParserReports covers Bloco
// 5, Fase 3b (OUTLINE.md): a real MSX compile with LEXER_REPORT/
// PARSER_REPORT on writes both dumps.
func TestEndToEndRunWithReportsWritesLexerAndParserReports(t *testing.T) {
	ctx, platform := contextPlatform(t, "print 1")
	base := filepath.Join(t.TempDir(), "programa")

	if _, err := core.RunWithReports(ctx, platform, base, &core.ReportSettings{Lexer: true, Parser: true}); err != nil {
		t.Fatalf("core.RunWithReports: %v", err)
	}

	lexerContent, err := os.ReadFile(base + "_lexer.txt")
	if err != nil {
		t.Fatalf("read lexer report: %v", err)
	}
	if !strings.Contains(strings.ToUpper(string(lexerContent)), "PRINT") {
		t.Fatalf("lexer report = %q, want it to contain %q", lexerContent, "PRINT")
	}

	parserContent, err := os.ReadFile(base + "_parser.txt")
	if err != nil {
		t.Fatalf("read parser report: %v", err)
	}
	if !strings.Contains(strings.ToUpper(string(parserContent)), "PRINT") {
		t.Fatalf("parser report = %q, want it to contain %q", parserContent, "PRINT")
	}
}

// TestEndToEndLabelReportAnnotatesLoopLabelLines covers Bloco 5, Fase
// 3c (OUTLINE.md): a real MSX compile with LABEL_REPORT on appends
// MSX's own separator (" '") to each line referencing a label - same
// source as TestEndToEndLoopLabelAndVariableRenamingCoexist above.
func TestEndToEndLabelReportAnnotatesLoopLabelLines(t *testing.T) {
	ctx, platform := contextPlatform(t, "keys{", "print longvar", "}")
	ctx.Settings.LabelReport = true
	result, err := core.Run(ctx, platform)
	if err != nil {
		t.Fatalf("core.Run: %v", err)
	}
	want := []string{"10 print zz '<keys", "20 goto 10 '>keys"}
	if len(result.Code) != len(want) {
		t.Fatalf("got %d lines %v, want %d lines %v", len(result.Code), result.Code, len(want), want)
	}
	for i := range want {
		if result.Code[i] != want[i] {
			t.Fatalf("line %d = %q, want %q (full: %v)", i, result.Code[i], want[i], result.Code)
		}
	}
}

// TestEndToEndCompileFileLogsProgressWhenVerboseLevelIsHighEnough
// covers Bloco 5, Fase 4 (OUTLINE.md): mirrors dignified()'s own
// level 3/4 progress messages (badig.py:1942-1947/2038) - "Basic
// Dignified: MSX"/"Converting: ..."/"Loading file: ..."/"Saving
// file: ...", logged by CompileFile itself (ver its own doc comment -
// the level-5 Lex/Parse/Generate timing lives inside
// core.RunWithReports instead, already covered in
// internal/core/report_test.go).
func TestEndToEndCompileFileLogsProgressWhenVerboseLevelIsHighEnough(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "programa.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	stdout := captureStdout(t, func() {
		if _, _, err := CompileFile(dmxPath, nil, nil, &core.ReportSettings{VerboseLevel: 4}); err != nil {
			t.Fatalf("CompileFile: %v", err)
		}
	})
	for _, want := range []string{"Basic Dignified: MSX", "Converting: programa.dmx", "Loading file:", "Saving file:"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want it to contain %q", stdout, want)
		}
	}
}

// captureStdout redirects os.Stdout for the duration of fn, returning
// everything written to it - same helper internal/core/report_test.go
// already has, needed here too since this package's own end-to-end
// test exercises CompileFile's real stdout logging directly.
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

func TestParseFailsUsingTildeOnAnAlreadyShortName(t *testing.T) {
	_, err := core.Run(contextPlatform(t, "print ~ab"))
	if err == nil {
		t.Fatal("expected a fatal error using ~ on a 2-letter name, got none")
	}
}

// get_hard_variable also fatally rejects re-using `~` on a name
// already present in Declares - but Declares is only ever populated
// by Pass 4 (which always runs strictly after Pass 3 finishes for
// every token) or by an explicit `declare` statement, which isn't
// implemented yet (core-level Dignified instruction handling, out of
// scope this round - see OUTLINE.md, Bloco 2). That branch is ported
// faithfully in parser.go for when `declare` lands, but isn't
// reachable from this round's actual capability, so it has no test
// here - a misleading "reaches this code" test would be worse than
// none.

// contextPlatform builds the (ctx, platform) pair core.Run wants,
// same shape as parseLines above but exposed separately for tests
// that need to call core.Run directly instead of just core.Lex+core.Parse.
func contextPlatform(t *testing.T, lines ...string) (*core.CompileContext, core.Platform) {
	t.Helper()
	source := make([]core.Line, 0, len(lines)+1)
	source = append(source, core.Line{Number: 0, Text: "PROGRAM", File: "test"})
	for i, l := range lines {
		source = append(source, core.Line{Number: i + 1, Text: l, File: "test.dmx"})
	}
	ctx := &core.CompileContext{
		Source:       source,
		Settings:     &core.CompileSettings{LineStart: 10, LineStep: 10},
		Symbols:      core.NewSymbolTables(),
		IncludeStack: []string{"test.dmx"},
	}
	return ctx, core.Platform{Description: Description, Lexer: Lexer{}, Parser: NewParser()}
}
