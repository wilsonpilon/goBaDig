package config

import (
	"path/filepath"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/options"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestCompileSettingsSeedsAndReadsTheCatalogDefaults(t *testing.T) {
	store := openTestStore(t)

	settings, err := store.CompileSettings("")
	if err != nil {
		t.Fatalf("CompileSettings: %v", err)
	}
	if settings.LineStart != 10 || settings.LineStep != 10 || settings.TabLength != 4 || !settings.RemHeader {
		t.Fatalf("CompileSettings() = %+v, want the catalog defaults (10/10/4/true)", settings)
	}
	if settings.StripSpaces || settings.CapitalizeAll || settings.LabelReport {
		t.Fatalf("CompileSettings() = %+v, want StripSpaces/CapitalizeAll/LabelReport all false (catalog default)", settings)
	}
}

func TestCompileSettingsReflectsStripSpacesAndCapitalizeAll(t *testing.T) {
	store := openTestStore(t)

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "STRIP_SPACES", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "CAPITALIZE_ALL", "true"); err != nil {
		t.Fatal(err)
	}

	settings, err := store.CompileSettings("")
	if err != nil {
		t.Fatalf("CompileSettings: %v", err)
	}
	if !settings.StripSpaces || !settings.CapitalizeAll {
		t.Fatalf("CompileSettings() = %+v, want both StripSpaces and CapitalizeAll true", settings)
	}
}

func TestCompileSettingsReflectsLabelReport(t *testing.T) {
	store := openTestStore(t)

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "LABEL_REPORT", "true"); err != nil {
		t.Fatal(err)
	}

	settings, err := store.CompileSettings("")
	if err != nil {
		t.Fatalf("CompileSettings: %v", err)
	}
	if !settings.LabelReport {
		t.Fatalf("CompileSettings() = %+v, want LabelReport true", settings)
	}
}

func TestCompileSettingsReflectsAPersistedChange(t *testing.T) {
	store := openTestStore(t)

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "100"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "REM_HEADER", "false"); err != nil {
		t.Fatal(err)
	}

	settings, err := store.CompileSettings("")
	if err != nil {
		t.Fatalf("CompileSettings: %v", err)
	}
	if settings.LineStart != 100 {
		t.Fatalf("LineStart = %d, want 100", settings.LineStart)
	}
	if settings.RemHeader {
		t.Fatal("RemHeader = true, want false")
	}
}

func TestTranslateUnicodeDefaultsToFalse(t *testing.T) {
	store := openTestStore(t)
	translate, err := store.TranslateUnicode("")
	if err != nil {
		t.Fatalf("TranslateUnicode: %v", err)
	}
	if translate {
		t.Fatal("TranslateUnicode() = true, want the catalog default false")
	}
}

func TestReportSettingsDefaultsToAllFalse(t *testing.T) {
	store := openTestStore(t)
	reports, err := store.ReportSettings("")
	if err != nil {
		t.Fatalf("ReportSettings: %v", err)
	}
	if reports.Variable || reports.Line || reports.PrintToConsole || reports.Lexer || reports.Parser {
		t.Fatalf("ReportSettings() = %+v, want the catalog defaults (all false)", reports)
	}
	if reports.VerboseLevel != 3 {
		t.Fatalf("ReportSettings().VerboseLevel = %d, want the catalog default 3", reports.VerboseLevel)
	}
}

func TestReportSettingsReflectsAPersistedChange(t *testing.T) {
	store := openTestStore(t)

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "VARIABLE_REPORT", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "LINE_REPORT", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "PRINT_REPORTS_TO_CONSOLE", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "LEXER_REPORT", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "PARSER_REPORT", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "VERBOSE_LEVEL", "5"); err != nil {
		t.Fatal(err)
	}

	reports, err := store.ReportSettings("")
	if err != nil {
		t.Fatalf("ReportSettings: %v", err)
	}
	if !reports.Variable || !reports.Line || !reports.PrintToConsole || !reports.Lexer || !reports.Parser {
		t.Fatalf("ReportSettings() = %+v, want all 5 bools true", reports)
	}
	if reports.VerboseLevel != 5 {
		t.Fatalf("ReportSettings().VerboseLevel = %d, want 5", reports.VerboseLevel)
	}
}

func TestMSXParserOptionsTranslatesTheCatalogEnumsToTheParsersOwnCodes(t *testing.T) {
	store := openTestStore(t)

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "TRANSLATE_UNICODE", "true"); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureOptionDefaults(options.CategoryMSX, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryMSX, "CONVERT_PRINT", "TO_QUESTION_MARK"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryMSX, "STRIP_THEN_GOTO", "GOTO"); err != nil {
		t.Fatal(err)
	}

	translate, convertPrint, stripThenGoto, err := store.MSXParserOptions("")
	if err != nil {
		t.Fatalf("MSXParserOptions: %v", err)
	}
	if !translate {
		t.Fatal("translate = false, want true")
	}
	if convertPrint != "?" {
		t.Fatalf("convertPrint = %q, want %q", convertPrint, "?")
	}
	if stripThenGoto != "G" {
		t.Fatalf("stripThenGoto = %q, want %q", stripThenGoto, "G")
	}
}

func TestMSXParserOptionsDefaultsToNoneForBothEnums(t *testing.T) {
	store := openTestStore(t)
	translate, convertPrint, stripThenGoto, err := store.MSXParserOptions("")
	if err != nil {
		t.Fatalf("MSXParserOptions: %v", err)
	}
	if translate || convertPrint != "" || stripThenGoto != "" {
		t.Fatalf("MSXParserOptions() = (%v, %q, %q), want (false, \"\", \"\")", translate, convertPrint, stripThenGoto)
	}
}
