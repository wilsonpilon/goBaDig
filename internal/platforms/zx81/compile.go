package zx81

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// DefaultCompileSettings mirrors badig.py's own real defaults
// (support/badig_settings.py: line_start=10, line_step=10,
// rem_header=True, tab_lenght=4) - same values as MSX's own
// DefaultCompileSettings (internal/platforms/msx/compile.go), since
// these are shared, dialect-agnostic settings, not ZX81-specific
// ones.
func DefaultCompileSettings() *core.CompileSettings {
	return &core.CompileSettings{
		LineStart: 10,
		LineStep:  10,
		RemHeader: true,
		TabLength: 4,
	}
}

// CompileFile reads a Dignified ZX81 source file (dzxPath), runs it
// through the full conversion chain (core.Run, then Tokenize) and
// writes both outputs next to dzxPath, under its own base name:
// azxPath (the numbered Classic text listing) and pPath (the
// tokenized ".p" memory image) - mirrors msx.CompileFile exactly
// (internal/platforms/msx/compile.go), ZX81's own extensions
// (Description.SysInfo) and tokenizer swapped in.
//
// settings may be nil, in which case DefaultCompileSettings is used.
//
// reports, when non-nil (OUTLINE.md, Bloco 5, Fase 3), asks
// core.RunWithReports to also write/print VARIABLE_REPORT/LINE_REPORT
// (and, Fase 3b onward, the rest) next to azxPath/pPath - nil keeps
// today's behavior (core.Run, no reports) exactly.
//
// The Classic listing is written with CRLF line endings - same
// reasoning as msx.CompileFile's own doc comment (badig.py's
// generate() always appends a bare "\n", and IO.save_file's Python
// text-mode write translates that to "\r\n" on Windows, confirmed
// against real badig.py output on this machine).
func CompileFile(dzxPath string, settings *core.CompileSettings, reports *core.ReportSettings) (azxPath, pPath string, err error) {
	azxPath, pPath, resolved, err := compileFile(dzxPath, settings, reports)
	if err != nil || !resolved.EmRun {
		return azxPath, pPath, err
	}
	// EM_RUN: open EightyOne once the conversion is done (`execute`
	// goes through compileFile and launches on its own).
	if pPath == "" {
		return azxPath, pPath, fmt.Errorf("EM_RUN needs the tokenized program, but TK_TOKENIZE=false skipped it")
	}
	return azxPath, pPath, RunInEmulator(pPath)
}

// BuildForRun is CompileFile for `execute`: same outputs, but it never
// opens the emulator itself (the caller launches the backend the user
// picked), and it fails when TK_TOKENIZE=false left nothing to run.
func BuildForRun(dzxPath string) (azxPath, pPath string, err error) {
	azxPath, pPath, _, err = compileFile(dzxPath, nil, nil)
	if err == nil && pPath == "" {
		err = fmt.Errorf("%s: nothing to run - TK_TOKENIZE=false skipped the tokenized program", dzxPath)
	}
	return azxPath, pPath, err
}

// remtagGroups mirrors zx81/tokenizer_interface.py's and
// emulator_interface.py's Expose().remtags.
var remtagGroups = []core.RemtagGroup{
	{Program: "ZX81 tokenizer", Tags: []core.Remtag{
		{Name: "TK_TOKENIZE", Help: "Generate a tokenized .P file.", Metavar: "True or false"},
		{Name: "TK_DEL_ASCII", Help: "Delete the .AZX file after tokenizing.", Metavar: "True or false"},
	}},
	{Program: "EightyOne", Tags: []core.Remtag{
		{Name: "EM_RUN", Help: "Open EightyOne with the tokenized program.", Metavar: "True or false"},
	}},
}

// compileFile is CompileFile without EM_RUN; it also returns the
// settings as the source's remtags left them.
func compileFile(dzxPath string, settings *core.CompileSettings, reports *core.ReportSettings) (azxPath, pPath string, resolved *core.CompileSettings, err error) {
	if settings == nil {
		settings = DefaultCompileSettings()
	}

	// VERBOSE_LEVEL's own level 3/4 progress messages - ver
	// msx.CompileFile's own doc comment for the full reasoning (same
	// pattern, ZX81's own Description/dzxPath swapped in).
	logLevel := 0
	if reports != nil {
		logLevel = reports.VerboseLevel
	}
	logger := core.NewLogger(logLevel)
	logger.Log(3, "Basic Dignified: %s", Description.SysInfo().Name)
	logger.Log(3, "Converting: %s", filepath.Base(dzxPath))
	logger.Log(4, "Loading file: %s", dzxPath)

	absPath, err := filepath.Abs(dzxPath)
	if err != nil {
		return "", "", nil, fmt.Errorf("resolve path %s: %w", dzxPath, err)
	}
	lines, err := core.LoadLines(absPath, settings.TabLength)
	if err != nil {
		return "", "", nil, fmt.Errorf("load %s: %w", dzxPath, err)
	}

	settings, err = core.ApplySourceRemtags(settings, lines, logger, remtagGroups...)
	if err != nil {
		return "", "", nil, err
	}

	lines, remxEntries, err := extractRemxLines(lines)
	if err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzxPath, err)
	}

	ctx := &core.CompileContext{
		Source:       lines,
		Settings:     settings,
		Symbols:      core.NewSymbolTables(),
		IncludeStack: []string{absPath},
		LoadFile: func(p string) ([]core.Line, error) {
			return core.LoadLines(p, settings.TabLength)
		},
	}
	platform := core.Platform{Description: Description, Lexer: Lexer{}, Parser: NewParser()}

	// EXPORT_FILE redirects every output to its own base name.
	azxPath = core.ExportPath(dzxPath, settings.ExportFile, ".azx")
	base := strings.TrimSuffix(azxPath, filepath.Ext(azxPath))
	pPath = base + ".p"

	result, err := core.RunWithReports(ctx, platform, base, reports)
	if err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzxPath, err)
	}
	if result.Code, err = insertRemxLines(result.Code, remxEntries); err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzxPath, err)
	}

	logger.Log(4, "Saving file: %s", azxPath)
	azxContent := strings.Join(result.Code, "\r\n") + "\r\n"
	if err := os.WriteFile(azxPath, []byte(azxContent), 0o644); err != nil {
		return "", "", nil, fmt.Errorf("write %s: %w", azxPath, err)
	}
	// TK_TOKENIZE=false stops at the listing.
	if settings.Tokenize != nil && !*settings.Tokenize {
		_ = os.Remove(pPath)
		return azxPath, "", settings, nil
	}
	tokenized, err := Tokenize(result.Code)
	if err != nil {
		return "", "", nil, fmt.Errorf("tokenize %s: %w", dzxPath, err)
	}
	if err := os.WriteFile(pPath, tokenized, 0o644); err != nil {
		return "", "", nil, fmt.Errorf("write %s: %w", pPath, err)
	}
	// TK_DEL_ASCII: the .p is the product, the listing is not kept.
	if settings.DeleteAscii {
		if err := os.Remove(azxPath); err != nil {
			return "", "", nil, fmt.Errorf("delete %s: %w", azxPath, err)
		}
	}
	return azxPath, pPath, settings, nil
}

// DignifyFile reads a numbered Classic ZX81 listing (azxPath) and
// writes its Dignified equivalent next to it, under the same base
// name with a ".dzx" extension - the reverse direction of CompileFile
// (badig/zx81/zx81bader.py's own CLI, ported as Dignify above).
//
// Overwrites an existing destination silently, same as every other
// write in this package (CompileFile included) - the Python CLI
// instead appends "_dig" to the name when source and destination
// would collide, since it never takes an explicit output path from
// goBaDig's own callers to begin with (not relevant here: azxPath's
// own extension always differs from ".dzx", so the two paths can
// never collide in the first place).
//
// Writes a bare "\n" line ending (not "\r\n") - mirrors
// zx81bader.py's own save_file, which opens with newline='\n'
// explicitly, overriding Python's platform-default text-mode
// translation. That is the opposite of azxPath's own "\r\n" above
// (mirroring IO.save_file's own platform-default text-mode write) -
// two different writers in the Python original, each kept as it is.
func DignifyFile(azxPath string) (dzxPath string, err error) {
	source, err := os.ReadFile(azxPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", azxPath, err)
	}
	result, err := Dignify(string(source))
	if err != nil {
		return "", fmt.Errorf("dignify %s: %w", azxPath, err)
	}
	base := strings.TrimSuffix(azxPath, filepath.Ext(azxPath))
	dzxPath = base + ".dzx"
	if err := os.WriteFile(dzxPath, []byte(result), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", dzxPath, err)
	}
	return dzxPath, nil
}
