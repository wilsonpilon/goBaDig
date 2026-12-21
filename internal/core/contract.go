package core

import "slices"

// Description exposes a dialect's vocabulary and basic identity.
//
// In the original engine this is, in practice, a single giant regex
// alternation (classic_groups | dignified_groups | main_groups),
// where EVERY GROUP A Description CONTRIBUTES HAS SIGNIFICANT ORDER
// (OUTLINE.md, seção 3.5: "ordem das alternativas importa"). The hand
// written scanner this interface drives (see Lex, in pipeline.go)
// consults ORDERED vocabulary rules, not unordered sets - validated
// for real against the MSX platform (internal/platforms/msx) in this
// round, after an earlier round only validated it against a fake one.
type Description interface {
	SysInfo() SystemInfo
	// QuoteChar is the character that opens and closes a string
	// literal (`"` for MSX; a dialect could in principle use another
	// one) - core.Lex's generic string-literal fallback uses this
	// instead of each platform reimplementing string scanning itself.
	QuoteChar() byte
	// StatementSeparator is the classic statement separator (`:` for
	// MSX, c_instsp_str in badig_msx.py) - core Pass 2's loop-label
	// closing `}` (badig.py's get_loop_label_return) uses this to
	// splice an implicit jump onto whatever statement already shares
	// its line, since different dialects could use a different
	// character.
	StatementSeparator() string
	// LoopBackInstruction is the instruction word a loop label's
	// closing `}` (and a matching `exit`) use to jump ("goto" for MSX,
	// c_loop_back in badig_msx.py).
	LoopBackInstruction() string
	// CommentChar is the classic alternate-REM character (`'` for MSX,
	// c_altrem in badig_msx.py) - core Pass 1's RET (badig.py's
	// get_func_ret) uses this to tell "ret" with no return variables,
	// immediately followed by a comment, apart from "ret" followed by
	// an actual variable list.
	CommentChar() string
	// AssignmentOperator is the classic assignment symbol (`=` for
	// MSX, c_equal in badig_msx.py) - core Pass 2's function-call
	// expansion (badig.py's replace_func_calls) uses this to build the
	// synthetic `param = value` assignments a call generates.
	AssignmentOperator() string
	// FunctionCallInstruction is the instruction a Dignified function
	// call expands into ("gosub" for MSX, c_func_call in
	// badig_msx.py).
	FunctionCallInstruction() string
	// FunctionReturnInstruction is the instruction a Dignified `ret`
	// expands into ("return" for MSX, c_func_ret in badig_msx.py).
	FunctionReturnInstruction() string
	// FunctionCallBoundaryWords are the reserved words that stop
	// replace_func_calls' backward scan (looking for a call's
	// receiving-variable list, `a, b = .name()`) from scanning past
	// where a statement clearly began (c_func_stop_kw in
	// badig_msx.py - MSX builds this from vocabulary core.Description
	// doesn't otherwise expose as one list, so each platform assembles
	// its own).
	FunctionCallBoundaryWords() []string
	// VariableAliasLength is how many characters a variable alias has
	// (2 for MSX, c_var_valid_chars in badig_msx.py) - core Pass 1's
	// DECLARE (badig.py's get_declares) uses this to decide whether a
	// bare `DECLARE name` (no explicit alias) reserves name itself as
	// an already-short variable or keeps it verbatim as a long one,
	// and to validate an explicit `DECLARE name:alias`'s alias length.
	VariableAliasLength() int
	// ReservedKeywords are every word DECLARE (badig.py's
	// get_declares) rejects as a variable name (c_reserved_kw in
	// badig_msx.py - note this is a DIFFERENT, larger list than
	// FunctionCallBoundaryWords' c_func_stop_kw: it also includes
	// operators and "DATA"). Also used by Generate's real
	// reserved-keyword spacing (pipeline.go).
	ReservedKeywords() []string
	// CompoundSymbols are the punctuation values Generate's spacing
	// rules never pad a reserved keyword against (c_symb_comp in
	// badig_msx.py: every classic symbol EXCEPT `#` - removed on
	// purpose in the original, so "PRINT #1" still gets a space after
	// PRINT - plus `:` and `_`).
	CompoundSymbols() []string
	// LiteralTokenKinds are the Kinds the CAPITALIZE_ALL setting must
	// never touch (c_lit_toks in badig_msx.py/badig_zxspectrum.py: a
	// quoted string literal and REM/alt-REM comment text - every
	// platform's own implementation returns just these 2, ver each
	// package's own doc comment for why a naive 3rd/4th entry some of
	// them list in Python doesn't actually port over), consulted by the
	// core-level Pass 5 capitalize step (pass5CapitalizeAll,
	// pipeline.go) that mirrors pass_5's own `self.tk.tok not in
	// self.des.c_lit_toks` check (badig.py:1784-1786).
	LiteralTokenKinds() []TokenKind
	// LabelReportSeparator is the text LABEL_REPORT's trailing
	// annotation is glued onto a generated Classic line with
	// (c_lab_rep_rem in each platform's own Description) - CONFIRMED
	// DIFFERENT per platform, not a shared constant: MSX `" '"`
	// (badig_msx.py:121, its own alt-REM shortcut), ZX81 `" REM"`
	// (badig_zx81.py:169 - no "'" shortcut there, needs the full
	// keyword), ZX Spectrum `" : REM "` (badig_zxspectrum.py:75 - needs
	// an explicit `:` to open a new statement first, plus a trailing
	// space before the annotation itself). Consulted by Generate's own
	// label-report step (pipeline.go) - ver CompileSettings.LabelReport
	// for what the annotation itself contains.
	LabelReportSeparator() string
}

// ContextualVocabulary is an optional extension of Description for a
// dialect whose reserved words depend on the compile in progress (MSX
// with the "##BB:BAS2ROM=true" remtag adds MSXBAS2ROM's keywords). The
// extra words behave exactly like ReservedKeywords/
// FunctionCallBoundaryWords entries, but only for that compile.
type ContextualVocabulary interface {
	ExtraReservedKeywords(ctx *CompileContext) []string
}

// reservedKeywords is Description.ReservedKeywords plus any
// ContextualVocabulary extras.
func reservedKeywords(ctx *CompileContext, d Description) []string {
	return slices.Concat(d.ReservedKeywords(), extraKeywords(ctx, d))
}

// boundaryKeywords is Description.FunctionCallBoundaryWords plus any
// ContextualVocabulary extras.
func boundaryKeywords(ctx *CompileContext, d Description) []string {
	return slices.Concat(d.FunctionCallBoundaryWords(), extraKeywords(ctx, d))
}

func extraKeywords(ctx *CompileContext, d Description) []string {
	if cv, ok := d.(ContextualVocabulary); ok {
		return cv.ExtraReservedKeywords(ctx)
	}
	return nil
}

// SystemInfo is a dialect's name and on-disk file extensions -
// mirrors sysinfo() in the original engine.
type SystemInfo struct {
	Name         string
	DignifiedExt string // ex.: ".dmx"
	ClassicExt   string // ex.: ".amx"
	BinaryExt    string // ex.: ".bmx"
}

// Lexer classifies whatever sits at the current scanning position.
//
// v0 of this interface (Bloco 1) handed the platform a single
// whitespace-delimited "word" candidate, mirroring the original
// engine's `self.clc.lexing()` fallback hook. Validating it against a
// real platform (MSX, this round) showed that doesn't work: numeric
// literals with a dialect-specific exponent suffix (MSX's `c_numdec`:
// optional `.`, optional `(D|E)(+|-)digits`, optional `%!#`) and
// compound symbols with no surrounding whitespace (`x+=5`) both need
// multi-character lookahead a generic word-splitter can't provide -
// exactly the same reason the Batoken tokenizer (internal/platforms/
// msx/tokenizer.go) hands its scanners the whole remaining line
// instead of a pre-cut word. Lex now does the same.
type Lexer interface {
	// Init runs once before scanning starts.
	Init(ctx *CompileContext)
	// Lex tries to classify whatever is at the start of remaining. If
	// it recognizes something, it returns how many characters it
	// consumed (consumed > 0) and ok=true, plus zero or more tokens -
	// zero lets a platform consume and discard text that produces no
	// token of its own (e.g. a separator its own handling already
	// absorbed), and more than one lets it handle something like an
	// MSX `DATA` statement's comma-separated items in a single call,
	// instead of forcing one token per call the way v0 of this
	// interface (Bloco 1) did. ok=false means "nothing dialect-specific
	// starts here" - the driver then tries its own generic fallbacks
	// (a Dignified identifier, a quoted string) before giving up and
	// emitting one raw character, mirroring the original engine's
	// priority: dialect keywords are checked before the shared
	// Dignified identifier pattern (confirmed by the combined-regex
	// ordering "classic_groups | dignified_groups | main_groups |
	// d_idnttp" - identifiers, d_idnttp, come last). A non-nil error is
	// fatal and aborts the whole pipeline immediately (see Diagnostic).
	//
	// atLineStart is true exactly when nothing else has been emitted
	// yet for the CURRENT physical source line (core.Lex's own
	// atOutputLineStart-style lookback, computed once per call since
	// the platform otherwise has no way to know) - needed because a
	// platform's own single-character comment/symbol conventions can
	// collide with Dignified-shared syntax that only means something
	// at the start of a line (MSX's own "'" REM vs. the Dignified
	// "''"/"###" comment-block markers, badig_dignified.py's
	// C_O_BREM/D_O_EREM - ver pipeline.go's own doc comment on where
	// core handles those).
	Lex(ctx *CompileContext, remaining string, atLineStart bool) (consumed int, tokens []Token, ok bool, err error)
}

// Parser has one method per pass, called by the core pipeline driver
// for every token in that pass - the fallback "else" branch of each
// pass_N in the original engine (e.g. `self.clc.pass_1()`).
//
// Resumo de cada pass (confirmado lendo badig.py, docstrings + corpo):
//
//	Pass1    preparação: toggle de rem, instruções Dignified
//	         (DEFINE/DECLARE/KEEP/FUNC/RET/EXIT/INCLUDE/ENDIF), expande defines
//	Pass2    registra fluxo: resolve chamadas de função e labels
//	Pass3    adiciona/remove: expande includes, blocos de rem, remove
//	         newlines excedentes, junta linhas/strings
//	Pass4    (só arquivo principal) aplica fluxo: troca labels por
//	         linhas, numera, insere header
//	Pass5    (só arquivo principal) alterações classic-specific, capitalização
//	Generate produz a listagem classic final
//
// Nenhuma dessas responsabilidades de nível "core" (DEFINE/INCLUDE/
// numeração/etc.) está implementada ainda - ver OUTLINE.md, Bloco 1,
// Fase 3: o driver de hoje só chama Pass1..5/Generate por token, sem
// nenhum processamento Dignified próprio ainda.
//
// Each method gets the pass's whole INPUT token slice plus the index
// of the one it must classify this call - not just that one token in
// isolation, as v0 of this interface (Bloco 1) did. MSX's real Pass 3
// (Bloco 2) needed to look at the PREVIOUS token to detect the
// Dignified "keep long name" symbol (`~`) immediately before an
// identifier (badig_msx.py's get_hard_variable checks
// `self.par.last_tok()`) - a single-token hook can't do that. Still
// just classifies the one token at tokens[index] and returns a
// HookAction for it; it just gets to look at tokens[index-1]/[index+1]/
// etc. too, for context, without needing to retroactively change a
// decision already made about a neighbor.
//
// On Replace, a method returns []Token (not Token, v2 of this
// interface, Bloco 2) - MSX's real Pass 5 needed to expand ONE input
// token into several (`x+=5` -> `=`, `x`, `+`, badig_msx.py's pass_5),
// which a single-Token Replace can't express. 0 tokens behaves like
// Skip, 1 like the old single-Token Replace; several is the new case.
type Parser interface {
	Pass1(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	Pass2(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	Pass3(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	Pass4(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	Pass5(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	Generate(ctx *CompileContext, tokens []Token, index int) (HookAction, []Token, error)
	// BuiltinDefines lets a platform pre-register DEFINE-like macros
	// before Pass 1 ever looks at real source - mirrors
	// badig_msx.py's Parser.initialization(), called unconditionally
	// at the start of EVERY Parser instance (main file and every
	// INCLUDEd file alike, since each gets its own Parser). MSX's own
	// "[?](x,y)" shorthand for "locate x,y:?" is the only one found
	// so far - the user never writes "DEFINE [?][...]" themselves,
	// it's just always there. Return nil if the platform has none.
	BuiltinDefines() map[string]BuiltinDefine
}

// BuiltinDefine is one macro a Parser's BuiltinDefines pre-registers
// - mirrors defineEntry's own two fields (content/defaultVar) without
// exposing that private type: Content is the replacement token
// sequence (at most one KindDefinePlaceholder marker in it);
// DefaultVar is what substitutes the placeholder when a call gives no
// explicit argument (nil if the macro takes none).
type BuiltinDefine struct {
	Content    []Token
	DefaultVar []Token
	// Expand, if non-nil, replaces the whole call-expansion mechanism
	// for this one define: instead of splicing the call's resolved
	// argument tokens (its own explicit `(...)` args, or DefaultVar if
	// called bare) at Content's single placeholder marker, it is
	// called with those same resolved tokens directly, and its return
	// value becomes the call's ENTIRE expansion - Content/DefaultVar
	// are unused when this is set. Added for ZX81's "[?](row,col)"
	// PRINT AT macro (badig_zx81.py's own Parser.replace_print_at),
	// which needs to split its arguments on a top-level comma and
	// default EACH ONE independently to "0" - MSX's own simpler
	// "[?](x,y)" macro, which just pastes whatever raw tokens it's
	// given verbatim at a single placeholder, doesn't need this and
	// leaves Expand nil. ctx is the same *CompileContext pass1Dignified
	// already has in scope - added for MSX's "[INCBLOAD]("file.asm")"
	// macro, which needs ctx.IncludeStack[0] to resolve the referenced
	// .asm's path the same way INCLUDE itself does (ver resolveInclude);
	// ZX81's own printAtExpand ignores it. The error return is also new
	// for INCBLOAD's sake (a missing .bin/unresolvable address is a real
	// compile-time failure, unlike ZX81's purely syntactic macro, which
	// never fails and always returns nil here) - propagated verbatim by
	// expandDefineCall, same as every other failure in that function.
	Expand func(ctx *CompileContext, args []Token) ([]Token, error)
}

// Settings holds dialect-specific config, applied after the shared
// CompileSettings is already resolved - mirrors `c_stg.properties(self)`
// in the original engine's Settings.init(): the platform reads
// already-resolved shared values and computes its own derived config.
type Settings interface {
	Apply(shared *CompileSettings) error
}

// GenerateResult is the 3-tuple generate() returns in the original
// engine: the final classic listing, the variable-substitution map
// (relatório -var) and the Dignified<->Classic line correspondence
// (relatório -lnr).
type GenerateResult struct {
	Code        []string
	VariableMap map[string]string
	LineReport  []LineCorrespondence
}

// LineCorrespondence maps one Dignified source line to the Classic
// line(s) it generated.
type LineCorrespondence struct {
	DignifiedLine int
	ClassicLine   int
}
