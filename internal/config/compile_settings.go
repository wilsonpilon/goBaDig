package config

import (
	"fmt"
	"strconv"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

// getIntOption/getBoolOption read one already-defaulted option
// (EnsureOptionDefaults must have run first - same precondition every
// other GetOption caller already follows, ver console.go's
// loadOptions) and convert it to the Go type options.Validate already
// guarantees it parses as. A conversion error here would mean the
// stored value bypassed Validate somehow (a bug elsewhere, not a
// normal user-facing failure) - surfaced as a wrapped error instead of
// panicking, consistent with every other Store method. project ("" for
// none) is forwarded to ResolveOption, so a per-project override
// (internal/config/project_options.go) wins over the global value
// whenever one is set for that (project, category, key) - the only
// change from the pre-override version of these two helpers.
func (s *Store) getIntOption(project, category, key string) (int, error) {
	raw, err := s.ResolveOption(project, category, key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("option %s.%s: %w", category, key, err)
	}
	return n, nil
}

func (s *Store) getBoolOption(project, category, key string) (bool, error) {
	raw, err := s.ResolveOption(project, category, key)
	if err != nil {
		return false, err
	}
	return raw == "true", nil
}

// CompileSettings resolves the persisted options.CategoryCore values
// that core.CompileSettings already models (INITIAL_LINE/
// LINE_INCREMENT/TAB_SIZE/REM_HEADER) into a ready-to-use
// *core.CompileSettings - the first real "options catalog actually
// reaches a compile" wiring (OUTLINE.md, Bloco 5, Fase 1): every
// caller used to pass nil/a hardcoded default here, since no such
// resolution existed. Seeds defaults first (EnsureOptionDefaults, the
// same bootstrap loadOptions already does for SET/SETTINGS) so a
// never-touched store still resolves to the catalog's own defaults,
// not an error. project ("" for "no project in scope, global only")
// lets a saved project's own overrides (OUTLINE.md, Bloco 6, "override
// de opcao por projeto") win over the global value field by field -
// ver ResolveOption.
func (s *Store) CompileSettings(project string) (*core.CompileSettings, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return nil, err
	}
	lineStart, err := s.getIntOption(project, options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		return nil, err
	}
	lineStep, err := s.getIntOption(project, options.CategoryCore, "LINE_INCREMENT")
	if err != nil {
		return nil, err
	}
	tabLength, err := s.getIntOption(project, options.CategoryCore, "TAB_SIZE")
	if err != nil {
		return nil, err
	}
	remHeader, err := s.getBoolOption(project, options.CategoryCore, "REM_HEADER")
	if err != nil {
		return nil, err
	}
	stripSpaces, err := s.getBoolOption(project, options.CategoryCore, "STRIP_SPACES")
	if err != nil {
		return nil, err
	}
	capitalizeAll, err := s.getBoolOption(project, options.CategoryCore, "CAPITALIZE_ALL")
	if err != nil {
		return nil, err
	}
	labelReport, err := s.getBoolOption(project, options.CategoryCore, "LABEL_REPORT")
	if err != nil {
		return nil, err
	}
	if err := s.EnsureOptionDefaults(options.CategoryMSX, options.Catalog()); err != nil {
		return nil, err
	}
	bas2romPath, err := s.ResolveOption(project, options.CategoryMSX, "BAS2ROM_PATH")
	if err != nil {
		return nil, err
	}
	return &core.CompileSettings{
		LineStart:     lineStart,
		LineStep:      lineStep,
		TabLength:     tabLength,
		RemHeader:     remHeader,
		StripSpaces:   stripSpaces,
		CapitalizeAll: capitalizeAll,
		LabelReport:   labelReport,
		Bas2RomPath:   bas2romPath,
	}, nil
}

// ReportSettings resolves the persisted options.CategoryCore values
// core.ReportSettings models - LEXER_REPORT/PARSER_REPORT/
// VARIABLE_REPORT/LINE_REPORT plus the shared
// PRINT_REPORTS_TO_CONSOLE/VERBOSE_LEVEL toggles (Bloco 5, Fases
// 3a/3b/4). LABEL_REPORT is NOT here - it's a core.CompileSettings
// field instead (ver CompileSettings' own doc comment on why). project
// is the same per-project override scope CompileSettings takes - ver
// its own doc comment.
func (s *Store) ReportSettings(project string) (*core.ReportSettings, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return nil, err
	}
	lexer, err := s.getBoolOption(project, options.CategoryCore, "LEXER_REPORT")
	if err != nil {
		return nil, err
	}
	parser, err := s.getBoolOption(project, options.CategoryCore, "PARSER_REPORT")
	if err != nil {
		return nil, err
	}
	variable, err := s.getBoolOption(project, options.CategoryCore, "VARIABLE_REPORT")
	if err != nil {
		return nil, err
	}
	line, err := s.getBoolOption(project, options.CategoryCore, "LINE_REPORT")
	if err != nil {
		return nil, err
	}
	printToConsole, err := s.getBoolOption(project, options.CategoryCore, "PRINT_REPORTS_TO_CONSOLE")
	if err != nil {
		return nil, err
	}
	verboseLevel, err := s.getIntOption(project, options.CategoryCore, "VERBOSE_LEVEL")
	if err != nil {
		return nil, err
	}
	return &core.ReportSettings{
		Lexer:          lexer,
		Parser:         parser,
		Variable:       variable,
		Line:           line,
		PrintToConsole: printToConsole,
		VerboseLevel:   verboseLevel,
	}, nil
}

// TranslateUnicode resolves options.CategoryCore's TRANSLATE_UNICODE -
// shared across all 3 platforms in the catalog, but, today, only
// msx.Parser.Translate actually acts on it (ver ResolveMSXParser
// below); ZX81/ZXSpectrum have no equivalent ported yet (OUTLINE.md,
// Bloco 5, Fase 1's own notes). project is the same per-project
// override scope CompileSettings takes - ver its own doc comment.
func (s *Store) TranslateUnicode(project string) (bool, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return false, err
	}
	return s.getBoolOption(project, options.CategoryCore, "TRANSLATE_UNICODE")
}

// MSXParserOptions resolves options.CategoryMSX's CONVERT_PRINT/
// STRIP_THEN_GOTO plus the shared TRANSLATE_UNICODE (above) into the
// raw values msx.Parser's own fields expect (ver
// internal/platforms/msx/parser.go's own doc comment for each field) -
// the catalog stores descriptive enum names ("TO_QUESTION_MARK"), not
// the Parser's own short internal codes ("?"), so this is a straight
// translation table between the two, not a parse. project is the same
// per-project override scope CompileSettings takes - ver its own doc
// comment.
func (s *Store) MSXParserOptions(project string) (translate bool, convertPrint, stripThenGoto string, err error) {
	translate, err = s.TranslateUnicode(project)
	if err != nil {
		return false, "", "", err
	}
	if err = s.EnsureOptionDefaults(options.CategoryMSX, options.Catalog()); err != nil {
		return false, "", "", err
	}

	convertPrintRaw, err := s.ResolveOption(project, options.CategoryMSX, "CONVERT_PRINT")
	if err != nil {
		return false, "", "", err
	}
	switch convertPrintRaw {
	case "TO_QUESTION_MARK":
		convertPrint = "?"
	case "TO_PRINT":
		convertPrint = "PRINT"
	default: // "NONE"
		convertPrint = ""
	}

	stripThenGotoRaw, err := s.ResolveOption(project, options.CategoryMSX, "STRIP_THEN_GOTO")
	if err != nil {
		return false, "", "", err
	}
	switch stripThenGotoRaw {
	case "THEN":
		stripThenGoto = "T"
	case "GOTO":
		stripThenGoto = "G"
	default: // "NONE"
		stripThenGoto = ""
	}

	return translate, convertPrint, stripThenGoto, nil
}
