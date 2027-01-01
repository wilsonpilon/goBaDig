package zxspectrum

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// DefaultCompileSettings mirrors badig.py's own real defaults
// (support/badig_settings.py: line_start=10, line_step=10,
// rem_header=True, tab_lenght=4) - same values as MSX/ZX81's own
// DefaultCompileSettings, since these are shared, dialect-agnostic
// settings, not Spectrum-specific ones.
func DefaultCompileSettings() *core.CompileSettings {
	return &core.CompileSettings{
		LineStart: 10,
		LineStep:  10,
		RemHeader: true,
		TabLength: 4,
	}
}

// CompileFile reads a Dignified ZX Spectrum source file (dzsPath),
// runs it through the full conversion chain (core.Run, then Tokenize,
// then MakeTap) and writes both outputs next to dzsPath, under its
// own base name: azsPath (the numbered Classic text listing) and
// tapPath (the tokenized .tap tape image) - mirrors msx.CompileFile/
// zx81.CompileFile, Spectrum's own extensions (Description.SysInfo)
// and tokenizer/tape packaging swapped in.
//
// The 48K model is the default; "##BB:SP_MODEL=128" targets the 128K
// tokens (SPECTRUM/PLAY) - the emulator profile used by EM_RUN/`execute`
// is still the 48K one (ver OUTLINE.md, Bloco 4).
//
// settings may be nil, in which case DefaultCompileSettings is used.
// The source's own remtags (EXPORT_FILE, TK_*, SP_MODEL, EM_*) are
// applied on top, and EM_RUN opens EightyOne after the conversion.
//
// reports, when non-nil (OUTLINE.md, Bloco 5, Fase 3), asks
// core.RunWithReports to also write/print VARIABLE_REPORT/LINE_REPORT
// (and, Fase 3b onward, the rest) next to azsPath/tapPath - nil keeps
// today's behavior (core.Run, no reports) exactly.
//
// The Classic listing is written with CRLF line endings - same
// reasoning as msx.CompileFile's own doc comment (badig.py's
// generate() always appends a bare "\n", and IO.save_file's Python
// text-mode write translates that to "\r\n" on Windows, confirmed
// against real badig.py output on this machine).
func CompileFile(dzsPath string, settings *core.CompileSettings, reports *core.ReportSettings) (azsPath, tapPath string, err error) {
	azsPath, tapPath, resolved, err := compileFile(dzsPath, settings, reports)
	if err != nil {
		return azsPath, tapPath, err
	}
	if !resolved.EmRun {
		return azsPath, tapPath, nil
	}
	// EM_RUN: open EightyOne once the conversion is done (`execute`
	// goes through compileFile and launches on its own). Like the
	// original, running needs the tape, so TK_TOKENIZE=false conflicts.
	if tapPath == "" {
		return azsPath, tapPath, fmt.Errorf("EM_RUN requires tokenization; TK_TOKENIZE=False conflicts with it")
	}
	return azsPath, tapPath, RunInEmulatorWith(tapPath, resolved.EmPath, resolved.EmSetting)
}

// BuildForRun is CompileFile for `execute`: same outputs, but it never
// opens the emulator itself (the caller launches the backend the user
// picked), and it fails when TK_TOKENIZE=false left nothing to run.
func BuildForRun(dzsPath string) (azsPath, tapPath string, err error) {
	azsPath, tapPath, _, err = compileFile(dzsPath, nil, nil)
	if err == nil && tapPath == "" {
		err = fmt.Errorf("%s: nothing to run - TK_TOKENIZE=false skipped the tape", dzsPath)
	}
	return azsPath, tapPath, err
}

// remtagGroups mirrors zxspectrum/tokenizer_interface.py's,
// emulator_interface.py's and badig_zxspectrum.py's remtags.
var remtagGroups = []core.RemtagGroup{
	{Program: "Spectrum", Tags: []core.Remtag{
		{Name: "SP_MODEL", Help: "Target 48K or 128K Spectrum ROM tokens.", Metavar: "48 or 128"},
	}},
	{Program: "Spectrum output", Tags: []core.Remtag{
		{Name: "TK_TOKENIZE", Help: "Generate Spectrum tapes or snapshots.", Metavar: "True or false"},
		{Name: "TK_NAME", Help: "Name stored in the tape header.", Metavar: "1-10 ASCII characters"},
		{Name: "TK_FORMAT", Help: "Tape/snapshot format to generate.", Metavar: "tap, tzx, both, z80, sna, all"},
		{Name: "TK_AUTORUN", Help: "BASIC autorun line (-1 disables).", Metavar: "-1 or 0-9999"},
	}},
	{Program: "EightyOne", Tags: []core.Remtag{
		{Name: "EM_RUN", Help: "Open EightyOne and load the tape or snapshot.", Metavar: "True or false"},
		{Name: "EM_PATH", Help: "Path to EightyOne.exe.", Metavar: "Executable"},
		{Name: "EM_SETTING", Help: "Spectrum INI to copy for this session.", Metavar: "INI file"},
	}},
}

// compileFile is CompileFile without EM_RUN; it also returns the
// settings as the source's remtags left them.
func compileFile(dzsPath string, settings *core.CompileSettings, reports *core.ReportSettings) (azsPath, tapPath string, resolved *core.CompileSettings, err error) {
	if settings == nil {
		settings = DefaultCompileSettings()
	}

	// VERBOSE_LEVEL's own level 3/4 progress messages - ver
	// msx.CompileFile's own doc comment for the full reasoning (same
	// pattern, ZX Spectrum's own Description/dzsPath swapped in).
	logLevel := 0
	if reports != nil {
		logLevel = reports.VerboseLevel
	}
	logger := core.NewLogger(logLevel)
	logger.Log(3, "Basic Dignified: %s", Description.SysInfo().Name)
	logger.Log(3, "Converting: %s", filepath.Base(dzsPath))
	logger.Log(4, "Loading file: %s", dzsPath)

	absPath, err := filepath.Abs(dzsPath)
	if err != nil {
		return "", "", nil, fmt.Errorf("resolve path %s: %w", dzsPath, err)
	}
	lines, err := core.LoadLines(absPath, settings.TabLength)
	if err != nil {
		return "", "", nil, fmt.Errorf("load %s: %w", dzsPath, err)
	}

	settings, err = core.ApplySourceRemtags(settings, lines, logger, remtagGroups...)
	if err != nil {
		return "", "", nil, err
	}
	model := settings.SpectrumModel
	if model == "" {
		model = "48"
	}
	formats, err := tapeFormats(settings.TapeFormat)
	if err != nil {
		return "", "", nil, err
	}
	if model == "128" && settings.EmRun {
		logger.Log(2, "SP_MODEL=128: the emulator profile is still the 48K one")
	}
	if model == "128" && (slices.Contains(formats, ".z80") || slices.Contains(formats, ".sna")) {
		return "", "", nil, fmt.Errorf("TK_FORMAT=%s snapshots are 48K-only; SP_MODEL=128 is not supported", settings.TapeFormat)
	}

	lines, remxEntries, err := extractRemxLines(lines, model)
	if err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzsPath, err)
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
	azsPath = core.ExportPath(dzsPath, settings.ExportFile, ".azs")
	base := strings.TrimSuffix(azsPath, filepath.Ext(azsPath))

	result, err := core.RunWithReports(ctx, platform, base, reports)
	if err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzsPath, err)
	}
	if result.Code, err = insertRemxLines(result.Code, remxEntries); err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dzsPath, err)
	}

	logger.Log(4, "Saving file: %s", azsPath)
	azsContent := strings.Join(result.Code, "\r\n") + "\r\n"
	if err := os.WriteFile(azsPath, []byte(azsContent), 0o644); err != nil {
		return "", "", nil, fmt.Errorf("write %s: %w", azsPath, err)
	}
	// TK_TOKENIZE=false stops at the listing.
	if settings.Tokenize != nil && !*settings.Tokenize {
		return azsPath, "", settings, nil
	}
	program, err := Tokenize(strings.Join(result.Code, "\n"), model)
	if err != nil {
		return "", "", nil, fmt.Errorf("tokenize %s: %w", dzsPath, err)
	}

	name := settings.TapeName
	if name == "" {
		name = tapeName(base)
	}
	// TK_AUTORUN: unset or -1 = no autorun. Like the original, an
	// EM_RUN with no explicit TK_AUTORUN autoruns line 0, so the
	// emulator actually starts the program.
	var autorun *int
	switch {
	case settings.AutorunLine != nil && *settings.AutorunLine >= 0:
		autorun = settings.AutorunLine
	case settings.AutorunLine == nil && settings.EmRun:
		zero := 0
		autorun = &zero
	}

	tap, err := MakeTap(program, name, autorun)
	if err != nil {
		return "", "", nil, fmt.Errorf("package %s: %w", dzsPath, err)
	}
	tapes := map[string][]byte{".tap": tap}
	if slices.Contains(formats, ".tzx") {
		if tapes[".tzx"], err = MakeTzx(program, name, autorun); err != nil {
			return "", "", nil, fmt.Errorf("package %s: %w", dzsPath, err)
		}
	}
	if slices.Contains(formats, ".z80") {
		if tapes[".z80"], err = MakeZ80(program); err != nil {
			return "", "", nil, fmt.Errorf("package %s: %w", dzsPath, err)
		}
	}
	if slices.Contains(formats, ".sna") {
		if tapes[".sna"], err = MakeSNA(program); err != nil {
			return "", "", nil, fmt.Errorf("package %s: %w", dzsPath, err)
		}
	}
	for _, ext := range formats {
		path := base + ext
		if tapPath == "" {
			tapPath = path
		}
		if err := os.WriteFile(path, tapes[ext], 0o644); err != nil {
			return "", "", nil, fmt.Errorf("write %s: %w", path, err)
		}
	}
	// TK_DEL_ASCII: the tape is the product, the listing is not kept.
	if settings.DeleteAscii {
		if err := os.Remove(azsPath); err != nil {
			return "", "", nil, fmt.Errorf("delete %s: %w", azsPath, err)
		}
	}
	return azsPath, tapPath, settings, nil
}

// tapeFormats turns TK_FORMAT into the output extensions to write
// (empty = tap). z80/sna are native snapshots (see snapshot.go) - no
// external engine, no Python, needed for them.
func tapeFormats(format string) ([]string, error) {
	switch format {
	case "", "tap":
		return []string{".tap"}, nil
	case "tzx":
		return []string{".tzx"}, nil
	case "both":
		return []string{".tap", ".tzx"}, nil
	case "z80":
		return []string{".z80"}, nil
	case "sna":
		return []string{".sna"}, nil
	case "all":
		return []string{".tap", ".tzx", ".z80", ".sna"}, nil
	}
	return nil, fmt.Errorf("TK_FORMAT=%s is not a supported format (tap, tzx, both, z80, sna, all)", format)
}

// DignifyFile reads a numbered Classic ZX Spectrum listing (azsPath)
// and writes its Dignified equivalent next to it, under the same base
// name with a ".dzs" extension - the reverse direction of CompileFile
// (badig/zxspectrum/dignifier.py's own CLI, ported as Dignify above).
//
// Always lowercase/48K (dignifier.py's own factory defaults) - no
// caller exposes -tl/--sp_model yet; see OUTLINE.md, Bloco 4, for the
// scope note.
//
// Two deliberate divergences from the Python CLI, both documented in
// docs/releases/v1.65.0.md: this overwrites an existing destination
// silently, same as every other write in this package (CompileFile
// included) - the Python refuses unless --force; and this reads/
// writes raw bytes with no encoding/newline translation at all - same
// as CompileFile's own tapPath, but UNLIKE CompileFile's own azsPath
// (which deliberately writes "\r\n", mirroring the forward path's own
// text-mode write). That asymmetry mirrors the Python original
// exactly: dignifier.py's own write_output (tokenizer_interface.py:38)
// opens its temp file in binary mode, with no newline translation,
// while the FORWARD path's own IO.save_file opens in text mode - two
// different writers in the original, each kept as it is.
func DignifyFile(azsPath string) (dzsPath string, err error) {
	source, err := os.ReadFile(azsPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", azsPath, err)
	}
	result, err := Dignify(string(source), true, "48")
	if err != nil {
		return "", fmt.Errorf("dignify %s: %w", azsPath, err)
	}
	base := strings.TrimSuffix(azsPath, filepath.Ext(azsPath))
	dzsPath = base + ".dzs"
	if err := os.WriteFile(dzsPath, []byte(result), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", dzsPath, err)
	}
	return dzsPath, nil
}

// tapeName derives a .tap header name from a source file's own base
// name (no directory, no extension) - mirrors the original's own
// TK_NAME default ("nome do arquivo truncado em 10 chars", per the
// research this round started from): MakeTap requires 1..10 printable
// ASCII characters, so anything longer is simply truncated.
func tapeName(base string) string {
	name := filepath.Base(base)
	if len(name) > 10 {
		name = name[:10]
	}
	return name
}
