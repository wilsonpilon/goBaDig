package core

// CompileSettings is the fully-resolved result of the layered config
// decided in OUTLINE.md, seção 6, item 7: SQLite global < SQLite
// projeto < flags de CLI < remtags no código-fonte. Resolving those
// layers for real is deferred (see OUTLINE.md, Bloco 1, Fase 4) - this
// type exists now only so CompileContext and Platform.Settings have
// something concrete to work with; fields grow as each layer is
// actually implemented.
type CompileSettings struct {
	LineStart int // primeira linha numerada (Python default: 10)
	LineStep  int // passo de numeração (Python default: 10)

	// RemHeader mirrors self.stg.rem_header (support/badig_settings.py:46,
	// default True in Python; a plain -rh CLI flag toggles it off,
	// support/badig_settings.py:432) - whether pass4Numbering inserts
	// the 2-line "Converted by goBaDig 2026" REM header
	// (insert_rem_header, badig.py:1289-1303/1643-1645).
	//
	// Deliberately NOT defaulting to true here the way Python does:
	// Go's own zero-value for a bool is false, and no CLI wiring
	// exists yet to pass an explicit value either way - flipping the
	// zero-value to "header on by default" would silently start
	// generating a header for every existing CompileSettings{...}
	// literal in this codebase's own tests, none of which opts in
	// today. Whenever real CLI wiring exists, IT decides the true
	// default (matching Python's), not this struct's zero-value.
	RemHeader bool

	// TabLength mirrors self.stg.tab_lenght (support/badig_settings.py:58,
	// default 4) - how many columns a TAB advances to when
	// core.LoadLines expands it (support/helper.py's IO.load_file:
	// `line.expandtabs(tab_lenght)`, badig.py:88). Zero (Go's own
	// zero-value) means "don't expand" here, same reasoning as
	// RemHeader above - no CLI wiring exists yet to supply Python's
	// own default, so callers that care pass it explicitly.
	TabLength int

	// StripSpaces mirrors self.stg.strip_spaces (support/
	// badig_settings.py:47, default False) - whether Generate's
	// reserved-keyword padding (generalSpaces, pipeline.go) collapses
	// to "" instead of a single space. False is also Python's own
	// default, so no special zero-value reasoning is needed here
	// (unlike RemHeader above).
	StripSpaces bool

	// CapitalizeAll mirrors self.stg.capitalise_all (support/
	// badig_settings.py:48, default False) - whether pass5CapitalizeAll
	// (pipeline.go) uppercases every non-literal token's string value
	// after the platform's own Pass 5 hook runs. Also defaults to
	// False in Python, same as StripSpaces above.
	CapitalizeAll bool

	// LabelReport mirrors self.stg.label_report (support/
	// badig_settings.py, default False) - whether Generate appends a
	// trailing comment to a generated line naming every label/
	// function it declares or references (recordLabelReport/
	// Description.LabelReportSeparator, pipeline.go/contract.go).
	// Unlike LINE_REPORT/VARIABLE_REPORT (Bloco 5, Fase 3a - diagnostic
	// FILES, core.ReportSettings), this changes Generate's own
	// rendered text, same category as StripSpaces/CapitalizeAll above -
	// hence living here, not in ReportSettings. Also defaults to False
	// in Python, same reasoning as StripSpaces/CapitalizeAll.
	LabelReport bool
}
