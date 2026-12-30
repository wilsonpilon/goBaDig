package msx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// CompileToBinary runs the complete MSX conversion chain in one call:
// core.Run's Dignified→Classic text pipeline (Lex/Parse/Generate),
// then Tokenize encodes that already-numbered Classic listing into
// the tokenized binary .bmx format - mirrors the original engine's
// own two-stage flow (badig.py's dignified(), which saves the
// generated Classic text, then msx/tokenizer_interface.py's Tokenizer
// reads it back and runs MSXBatoken.Main().execute() on it), done
// here directly in memory instead of round-tripping through disk,
// since nothing about the original's split is a real behavioral
// requirement - just how its CLI-oriented, file-based stages happen
// to be wired.
func CompileToBinary(ctx *core.CompileContext, platform core.Platform) ([]byte, error) {
	result, err := core.Run(ctx, platform)
	if err != nil {
		return nil, err
	}
	return Tokenize(result.Code)
}

// DefaultCompileSettings mirrors badig.py's own real defaults
// (support/badig_settings.py: line_start=10, line_step=10,
// rem_header=True, tab_lenght=4) - the first real caller to need
// them, now that CompileFile is a genuine end-user entry point.
// core.CompileSettings's own zero-value deliberately differs
// (RemHeader false) only because no caller existed yet to decide a
// real default one way or the other; this is that decision.
func DefaultCompileSettings() *core.CompileSettings {
	return &core.CompileSettings{
		LineStart: 10,
		LineStep:  10,
		RemHeader: true,
		TabLength: 4,
	}
}

// CompileFile reads a Dignified MSX source file (dmxPath), runs it
// through the full conversion chain (core.Run, then Tokenize) and
// writes both outputs next to dmxPath, under its own base name:
// amxPath (the numbered Classic text listing) and bmxPath (the
// tokenized binary) - mirrors badig.py's own dignified() end to end
// for the first time (ver OUTLINE.md: every piece this chains
// together - core.Run, Tokenize, core.LoadLines - already existed
// and was validated on its own; this is the first real "do it to an
// actual file on disk" entry point that ties them together).
//
// settings may be nil, in which case DefaultCompileSettings is used -
// every caller so far (the CLI, below) passes nil, since there is no
// real flag/option wiring yet to resolve a different value from.
//
// The Classic listing is written with CRLF line endings: badig.py's
// own generate() always appends a bare "\n" per line (badig.py:1811,
// self.des.newline_str_n - "\r" on non-Windows, but this project is
// developed and validated on Windows throughout), and IO.save_file
// opens its output in Python's text mode ('w'), which on Windows
// translates every "\n" it writes into "\r\n" - confirmed against
// real output from this project's own reference badig.py runs on
// this machine.
// parser, when nil, gets a plain NewParser() - every CONVERT_PRINT/
// STRIP_THEN_GOTO/TRANSLATE_UNICODE-aware caller (OUTLINE.md, Bloco 5,
// Fase 1) builds its own via NewParser() plus the 3 exported fields,
// resolved from internal/config's Store.MSXParserOptions.
//
// reports, when non-nil (OUTLINE.md, Bloco 5, Fase 3), asks
// core.RunWithReports to also write/print VARIABLE_REPORT/LINE_REPORT
// (and, Fase 3b onward, the rest) next to amxPath/bmxPath - nil keeps
// today's behavior (core.Run, no reports) exactly.
func CompileFile(dmxPath string, settings *core.CompileSettings, parser *Parser, reports *core.ReportSettings) (amxPath, bmxPath string, err error) {
	amxPath, bmxPath, resolved, err := compileFile(dmxPath, settings, parser, reports)
	if err != nil || !resolved.EmRun {
		return amxPath, bmxPath, err
	}
	// EM_RUN: like the original, open the emulator once the conversion
	// is done. `execute` (BuildTestDisk) goes through compileFile
	// instead and launches on its own, so the emulator never opens twice.
	media := bmxPath
	if !isROM(bmxPath) {
		if bmxPath == "" {
			return amxPath, bmxPath, fmt.Errorf("EM_RUN needs the tokenized program, but TK_TOKENIZE=false skipped it")
		}
		if media, err = packTestDisk(dmxPath, bmxPath); err != nil {
			return amxPath, bmxPath, err
		}
	}
	return amxPath, bmxPath, RunInEmulatorWith(media, emulatorOptions(resolved))
}

// compileFile is CompileFile without EM_RUN; it also returns the
// settings as the source's remtags left them.
func compileFile(dmxPath string, settings *core.CompileSettings, parser *Parser, reports *core.ReportSettings) (amxPath, bmxPath string, resolved *core.CompileSettings, err error) {
	if settings == nil {
		settings = DefaultCompileSettings()
	}
	if parser == nil {
		parser = NewParser()
	}

	// VERBOSE_LEVEL's own level 3/4 progress messages (badig.py:1942-
	// 1947/2038, dignified()'s own start/load/save - the 3 level-5
	// Lexing/Parsing/Generating messages live inside RunWithReports
	// itself, since they're about the Lex/Parse/Generate pipeline, not
	// about this file's own load/save). A fresh *core.Logger here
	// behaves identically to the one RunWithReports builds internally
	// from the same reports - Logger carries no state beyond Level/
	// Writer, so 2 instances at the same level are interchangeable.
	logLevel := 0
	if reports != nil {
		logLevel = reports.VerboseLevel
	}
	logger := core.NewLogger(logLevel)
	logger.Log(3, "Basic Dignified: %s", Description.SysInfo().Name)
	logger.Log(3, "Converting: %s", filepath.Base(dmxPath))
	logger.Log(4, "Loading file: %s", dmxPath)

	absPath, err := filepath.Abs(dmxPath)
	if err != nil {
		return "", "", nil, fmt.Errorf("resolve path %s: %w", dmxPath, err)
	}
	lines, err := core.LoadLines(absPath, settings.TabLength)
	if err != nil {
		return "", "", nil, fmt.Errorf("load %s: %w", dmxPath, err)
	}

	// Remtags are the last config layer; ApplySourceRemtags works on a
	// copy so they never leak into the caller's (possibly shared)
	// *CompileSettings.
	settings, err = core.ApplySourceRemtags(settings, lines, logger, remtagGroups...)
	if err != nil {
		return "", "", nil, err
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
	platform := core.Platform{Description: Description, Lexer: Lexer{}, Parser: parser}

	// EXPORT_FILE redirects every output (listing, binary, reports) to
	// its own base name; without it they sit next to the source.
	amxPath = core.ExportPath(dmxPath, settings.ExportFile, ".amx")
	base := strings.TrimSuffix(amxPath, filepath.Ext(amxPath))
	bmxPath = base + ".bmx"

	result, err := core.RunWithReports(ctx, platform, base, reports)
	if err != nil {
		return "", "", nil, fmt.Errorf("compile %s: %w", dmxPath, err)
	}

	if settings.Bas2Rom {
		amxPath, romPath, err := compileBas2Rom(amxPath, bmxPath, result.Code, settings, logger)
		return amxPath, romPath, settings, err
	}

	logger.Log(4, "Saving file: %s", amxPath)
	if err := writeListing(amxPath, result.Code); err != nil {
		return "", "", nil, err
	}
	// TK_TOKENIZE=false (the only way to opt out - the original's
	// default is the opposite, but this port has always produced the
	// binary) stops at the listing.
	if settings.Tokenize != nil && !*settings.Tokenize {
		_ = os.Remove(bmxPath)
		return amxPath, "", settings, nil
	}
	tokenized, err := Tokenize(result.Code)
	if err != nil {
		return "", "", nil, fmt.Errorf("tokenize %s: %w", dmxPath, err)
	}
	if err := os.WriteFile(bmxPath, tokenized, 0o644); err != nil {
		return "", "", nil, fmt.Errorf("write %s: %w", bmxPath, err)
	}
	// TK_LIST: a .lmx listing alongside the binary, same base name.
	if settings.ListWidth != 0 {
		lmxPath := base + ".lmx"
		listing, err := MakeListing(result.Code, settings.ListWidth, filepath.Base(amxPath))
		if err != nil {
			return "", "", nil, fmt.Errorf("list %s: %w", dmxPath, err)
		}
		if err := os.WriteFile(lmxPath, []byte(listing), 0o644); err != nil {
			return "", "", nil, fmt.Errorf("write %s: %w", lmxPath, err)
		}
	}
	// TK_DEL_ASCII: the binary is the product, the listing is not kept.
	if settings.DeleteAscii {
		if err := os.Remove(amxPath); err != nil {
			return "", "", nil, fmt.Errorf("delete %s: %w", amxPath, err)
		}
	}
	return amxPath, bmxPath, settings, nil
}

// writeListing saves the Classic listing with CRLF line endings (ver
// CompileFile's doc comment).
func writeListing(path string, code []string) error {
	content := strings.Join(code, "\r\n") + "\r\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// compileBas2Rom is compileFile's tail for "##BB:BAS2ROM=true": the
// numbered listing is written as the only generated file (no .bmx -
// msxbas2rom reads ASCII, and a stale .bmx from an earlier non-BAS2ROM
// build is removed so nothing mistakes it for current output), then
// handed to the external msxbas2rom. The returned "binary" path is the
// ROM. The listing is kept on disk even when msxbas2rom fails, so the
// "<file>.amx:N: ERROR" lines it reports can be checked against it
// (TK_DEL_ASCII only deletes it after a successful build).
func compileBas2Rom(amxPath, bmxPath string, code []string, settings *core.CompileSettings, logger *core.Logger) (string, string, error) {
	logger.Log(4, "Saving file: %s", amxPath)
	if err := writeListing(amxPath, code); err != nil {
		return "", "", err
	}
	_ = os.Remove(bmxPath)

	configured := settings.Bas2RomPath
	if configured == "" {
		configured = persistedBas2RomPath()
	}
	exe, err := ResolveBas2RomPath(configured)
	if err != nil {
		return amxPath, "", err
	}
	logger.Log(3, "MSXBAS2ROM: %s", exe)
	romPath, output, err := CompileBas2Rom(amxPath, exe, settings.Bas2RomArgs)
	if err != nil {
		return amxPath, "", err
	}
	logger.Log(4, "%s", output)
	if settings.DeleteAscii {
		if err := os.Remove(amxPath); err != nil {
			return amxPath, romPath, fmt.Errorf("delete %s: %w", amxPath, err)
		}
	}
	return amxPath, romPath, nil
}


// DignifyFile reads a numbered Classic MSX listing (amxPath) and
// writes its Dignified equivalent next to it, under the same base
// name with a ".dmx" extension - the reverse direction of CompileFile
// (badig/msx/msxbader.py's own CLI, ported as Dignify above).
//
// Overwrites an existing destination silently, same as every other
// write in this package (CompileFile included) - the Python CLI
// instead appends "_dig" to the name when source and destination
// would collide, not relevant here since amxPath's own extension
// always differs from ".dmx".
//
// Writes CRLF line endings - same reasoning as this file's own
// CompileFile amxPath writer above: msxbader.py's own save_file opens
// its destination in plain text mode with NO newline override (unlike
// the ZX81 DignifieR's own save_file, which explicitly overrides to
// newline='\n' - confirmed by reading both; two different writers in
// the Python originals, each kept as it is), so on Windows every "\n"
// Dignify produces is translated to "\r\n".
func DignifyFile(amxPath string) (dmxPath string, err error) {
	source, err := os.ReadFile(amxPath)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", amxPath, err)
	}
	result, err := Dignify(string(source))
	if err != nil {
		return "", fmt.Errorf("dignify %s: %w", amxPath, err)
	}
	base := strings.TrimSuffix(amxPath, filepath.Ext(amxPath))
	dmxPath = base + ".dmx"
	content := strings.ReplaceAll(result, "\n", "\r\n")
	if err := os.WriteFile(dmxPath, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", dmxPath, err)
	}
	return dmxPath, nil
}
