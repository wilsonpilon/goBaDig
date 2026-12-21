package dialect

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

// compileOverrides holds optional one-shot overrides for the compile
// settings the persisted options store already resolves (OUTLINE.md,
// Bloco 5, Fase 1) - a nil field means "keep whatever the store
// already has", so applyTo only ever touches the fields the user
// actually passed a flag for.
//
// Lives in this package (not cli) so the ARGUMENTS remtag, which
// carries the very same flags inside a source file, works for every
// caller of CompileByExtension - ver ApplyArgumentsRemtag.
type compileOverrides struct {
	initialLine, lineIncrement, tabSize, verboseLevel       *int
	remHeader, translateUnicode, stripSpaces, capitalizeAll *bool
	variableReport, lineReport, printReportsToConsole       *bool
	lexerReport, parserReport, labelReport                  *bool
	convertPrint, stripThenGoto                             *string
}

// CompileOverrides is the exported face of compileOverrides, for the
// CLI's own flag handling.
type CompileOverrides = compileOverrides

// ParseCompileOverrides reads every compile-override flag in args.
func ParseCompileOverrides(args []string) (CompileOverrides, error) {
	return parseCompileOverrides(args)
}

// StripCompileOverrideFlags removes every override flag (and its
// value) from args.
func StripCompileOverrideFlags(args []string) []string {
	return stripCompileOverrideFlags(args)
}

// ApplyTo overwrites settings/parser/reports with the overrides
// present, for this one compile only.
func (o compileOverrides) ApplyTo(settings *core.CompileSettings, parser *msx.Parser, reports *core.ReportSettings) {
	o.applyTo(settings, parser, reports)
}

// applyTo overwrites settings/parser/reports' own fields with
// whichever overrides are present, for this one compile only -
// callers resolve settings/parser/reports from the persisted store
// FIRST (dialect.ResolveCompileInputs), then call this, then compile;
// nothing here ever writes back to the store.
func (o compileOverrides) applyTo(settings *core.CompileSettings, parser *msx.Parser, reports *core.ReportSettings) {
	if o.initialLine != nil {
		settings.LineStart = *o.initialLine
	}
	if o.lineIncrement != nil {
		settings.LineStep = *o.lineIncrement
	}
	if o.tabSize != nil {
		settings.TabLength = *o.tabSize
	}
	if o.remHeader != nil {
		settings.RemHeader = *o.remHeader
	}
	if o.translateUnicode != nil {
		parser.Translate = *o.translateUnicode
	}
	if o.stripSpaces != nil {
		settings.StripSpaces = *o.stripSpaces
	}
	if o.capitalizeAll != nil {
		settings.CapitalizeAll = *o.capitalizeAll
	}
	if o.convertPrint != nil {
		parser.ConvertPrint = *o.convertPrint
	}
	if o.stripThenGoto != nil {
		parser.StripThenGoto = *o.stripThenGoto
	}
	if o.variableReport != nil {
		reports.Variable = *o.variableReport
	}
	if o.lineReport != nil {
		reports.Line = *o.lineReport
	}
	if o.printReportsToConsole != nil {
		reports.PrintToConsole = *o.printReportsToConsole
	}
	if o.lexerReport != nil {
		reports.Lexer = *o.lexerReport
	}
	if o.parserReport != nil {
		reports.Parser = *o.parserReport
	}
	if o.labelReport != nil {
		settings.LabelReport = *o.labelReport
	}
	if o.verboseLevel != nil {
		reports.VerboseLevel = *o.verboseLevel
	}
}

// compileOverrideValueFlags are every override flag that takes its
// own value argument - checked by stripCompileOverrideFlags below so
// compileFileArg's "the one remaining non-dash token is the file"
// scan never mistakes one of these values for the file (same concern
// --emulator's own stripEmulatorFlag already solves, ver its doc
// comment).
var compileOverrideValueFlags = []string{
	"--initial-line", "--line-increment", "--tab-size",
	"--convert-print", "--strip-then-goto", "--verbose-level",
}

// compileOverrideBoolFlags are every override flag that takes no
// value (its mere presence sets the override) - these need no
// stripping of a following token, since compileFileArg already skips
// anything starting with "-" on its own.
var compileOverrideBoolFlags = []string{
	"--rem-header", "--no-rem-header", "--translate-unicode",
	"--strip-spaces", "--capitalize-all",
	"--variable-report", "--line-report", "--print-reports-to-console",
	"--lexer-report", "--parser-report", "--label-report",
}

// stripCompileOverrideFlags removes every compileOverrideValueFlags
// entry AND its following value, plus every bare
// compileOverrideBoolFlags entry, from args.
func stripCompileOverrideFlags(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if slices.Contains(compileOverrideValueFlags, args[i]) {
			i++ // also skip its own value, if any
			continue
		}
		if slices.Contains(compileOverrideBoolFlags, args[i]) {
			continue
		}
		out = append(out, args[i])
	}
	return out
}

// parseCompileOverrides reads every compile-override flag present in
// args (the ORIGINAL, unstripped args - mirrors emulatorArg running
// before stripEmulatorFlag). An invalid value (a non-integer for
// --initial-line, an unrecognized word for --convert-print, etc.)
// is the one error path - the flag just being absent never is.
func parseCompileOverrides(args []string) (compileOverrides, error) {
	var o compileOverrides
	var err error

	if o.initialLine, err = intFlagArg(args, "--initial-line"); err != nil {
		return o, err
	}
	if o.lineIncrement, err = intFlagArg(args, "--line-increment"); err != nil {
		return o, err
	}
	if o.tabSize, err = intFlagArg(args, "--tab-size"); err != nil {
		return o, err
	}
	if o.verboseLevel, err = intFlagArg(args, "--verbose-level"); err != nil {
		return o, err
	}

	if slices.Contains(args, "--rem-header") {
		v := true
		o.remHeader = &v
	}
	if slices.Contains(args, "--no-rem-header") {
		v := false
		o.remHeader = &v
	}
	if slices.Contains(args, "--translate-unicode") {
		v := true
		o.translateUnicode = &v
	}
	if slices.Contains(args, "--strip-spaces") {
		v := true
		o.stripSpaces = &v
	}
	if slices.Contains(args, "--capitalize-all") {
		v := true
		o.capitalizeAll = &v
	}
	if slices.Contains(args, "--variable-report") {
		v := true
		o.variableReport = &v
	}
	if slices.Contains(args, "--line-report") {
		v := true
		o.lineReport = &v
	}
	if slices.Contains(args, "--print-reports-to-console") {
		v := true
		o.printReportsToConsole = &v
	}
	if slices.Contains(args, "--lexer-report") {
		v := true
		o.lexerReport = &v
	}
	if slices.Contains(args, "--parser-report") {
		v := true
		o.parserReport = &v
	}
	if slices.Contains(args, "--label-report") {
		v := true
		o.labelReport = &v
	}

	if raw, ok := stringFlagArg(args, "--convert-print"); ok {
		v, err := normalizeConvertPrint(raw)
		if err != nil {
			return o, err
		}
		o.convertPrint = &v
	}
	if raw, ok := stringFlagArg(args, "--strip-then-goto"); ok {
		v, err := normalizeStripThenGoto(raw)
		if err != nil {
			return o, err
		}
		o.stripThenGoto = &v
	}

	return o, nil
}

// stringFlagArg finds the value right after flag in args, if present -
// same shape as emulatorArg/manTopicArg/incFileArg.
func stringFlagArg(args []string, flag string) (string, bool) {
	for i, a := range args {
		if a == flag {
			if i+1 < len(args) {
				return args[i+1], true
			}
			return "", true
		}
	}
	return "", false
}

func intFlagArg(args []string, flag string) (*int, error) {
	raw, ok := stringFlagArg(args, flag)
	if !ok {
		return nil, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("%s espera um número inteiro, recebeu %q", flag, raw)
	}
	return &n, nil
}

// normalizeConvertPrint/normalizeStripThenGoto translate the flag's
// own user-facing vocabulary into the raw values msx.Parser's
// ConvertPrint/StripThenGoto fields expect (ver
// internal/platforms/msx/parser.go's own doc comment on each) - the
// same translation internal/config's Store.MSXParserOptions already
// does for the persisted CONVERT_PRINT/STRIP_THEN_GOTO enum values,
// kept here as its own small table since the flag's vocabulary
// ("print") reads better at the command line than the catalog's
// ("TO_PRINT").
func normalizeConvertPrint(raw string) (string, error) {
	switch strings.ToLower(raw) {
	case "?":
		return "?", nil
	case "print":
		return "PRINT", nil
	default:
		return "", fmt.Errorf(`--convert-print espera "?" ou "print", recebeu %q`, raw)
	}
}

func normalizeStripThenGoto(raw string) (string, error) {
	switch strings.ToLower(raw) {
	case "t", "then":
		return "T", nil
	case "g", "goto":
		return "G", nil
	default:
		return "", fmt.Errorf(`--strip-then-goto espera "t" ou "g", recebeu %q`, raw)
	}
}
