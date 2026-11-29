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
// panicking, consistent with every other Store method.
func (s *Store) getIntOption(category, key string) (int, error) {
	raw, err := s.GetOption(category, key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("option %s.%s: %w", category, key, err)
	}
	return n, nil
}

func (s *Store) getBoolOption(category, key string) (bool, error) {
	raw, err := s.GetOption(category, key)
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
// not an error.
func (s *Store) CompileSettings() (*core.CompileSettings, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return nil, err
	}
	lineStart, err := s.getIntOption(options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		return nil, err
	}
	lineStep, err := s.getIntOption(options.CategoryCore, "LINE_INCREMENT")
	if err != nil {
		return nil, err
	}
	tabLength, err := s.getIntOption(options.CategoryCore, "TAB_SIZE")
	if err != nil {
		return nil, err
	}
	remHeader, err := s.getBoolOption(options.CategoryCore, "REM_HEADER")
	if err != nil {
		return nil, err
	}
	stripSpaces, err := s.getBoolOption(options.CategoryCore, "STRIP_SPACES")
	if err != nil {
		return nil, err
	}
	capitalizeAll, err := s.getBoolOption(options.CategoryCore, "CAPITALIZE_ALL")
	if err != nil {
		return nil, err
	}
	labelReport, err := s.getBoolOption(options.CategoryCore, "LABEL_REPORT")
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
	}, nil
}

// ReportSettings resolves the persisted options.CategoryCore values
// core.ReportSettings models - LEXER_REPORT/PARSER_REPORT/
// VARIABLE_REPORT/LINE_REPORT plus the shared
// PRINT_REPORTS_TO_CONSOLE/VERBOSE_LEVEL toggles (Bloco 5, Fases
// 3a/3b/4). LABEL_REPORT is NOT here - it's a core.CompileSettings
// field instead (ver CompileSettings' own doc comment on why).
func (s *Store) ReportSettings() (*core.ReportSettings, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return nil, err
	}
	lexer, err := s.getBoolOption(options.CategoryCore, "LEXER_REPORT")
	if err != nil {
		return nil, err
	}
	parser, err := s.getBoolOption(options.CategoryCore, "PARSER_REPORT")
	if err != nil {
		return nil, err
	}
	variable, err := s.getBoolOption(options.CategoryCore, "VARIABLE_REPORT")
	if err != nil {
		return nil, err
	}
	line, err := s.getBoolOption(options.CategoryCore, "LINE_REPORT")
	if err != nil {
		return nil, err
	}
	printToConsole, err := s.getBoolOption(options.CategoryCore, "PRINT_REPORTS_TO_CONSOLE")
	if err != nil {
		return nil, err
	}
	verboseLevel, err := s.getIntOption(options.CategoryCore, "VERBOSE_LEVEL")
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
// Bloco 5, Fase 1's own notes).
func (s *Store) TranslateUnicode() (bool, error) {
	if err := s.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		return false, err
	}
	return s.getBoolOption(options.CategoryCore, "TRANSLATE_UNICODE")
}

// MSXParserOptions resolves options.CategoryMSX's CONVERT_PRINT/
// STRIP_THEN_GOTO plus the shared TRANSLATE_UNICODE (above) into the
// raw values msx.Parser's own fields expect (ver
// internal/platforms/msx/parser.go's own doc comment for each field) -
// the catalog stores descriptive enum names ("TO_QUESTION_MARK"), not
// the Parser's own short internal codes ("?"), so this is a straight
// translation table between the two, not a parse.
func (s *Store) MSXParserOptions() (translate bool, convertPrint, stripThenGoto string, err error) {
	translate, err = s.TranslateUnicode()
	if err != nil {
		return false, "", "", err
	}
	if err = s.EnsureOptionDefaults(options.CategoryMSX, options.Catalog()); err != nil {
		return false, "", "", err
	}

	convertPrintRaw, err := s.GetOption(options.CategoryMSX, "CONVERT_PRINT")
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

	stripThenGotoRaw, err := s.GetOption(options.CategoryMSX, "STRIP_THEN_GOTO")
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
