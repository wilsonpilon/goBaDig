package msx

import (
	"regexp"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// Token kinds produced by the MSX Lexer. These classify Dignified
// source text (badig_msx.py's Description/classic_groups) - a
// different, earlier stage than the already-ported Batoken tokenizer
// (tokenizer.go), which encodes already-generated Classic ASCII text
// into bytes. A KindNumber token here just carries the matched text
// (e.g. "3.14"); nothing is byte-encoded until the tokenizer runs,
// much later in the pipeline.
const (
	KindOperator    core.TokenKind = "MSX_OPERATOR"
	KindSymbol      core.TokenKind = "MSX_SYMBOL"
	KindFunction    core.TokenKind = "MSX_FUNCTION"
	KindJump        core.TokenKind = "MSX_JUMP"
	KindInstruction core.TokenKind = "MSX_INSTRUCTION"
	KindNumber      core.TokenKind = "MSX_NUMBER"
	KindComment     core.TokenKind = "MSX_COMMENT"
	KindData        core.TokenKind = "MSX_DATA"
	KindSeparator   core.TokenKind = "MSX_SEPARATOR"
)

// Lexer implements core.Lexer for MSX.
//
// Deliberately out of scope this round (none exercised by the test
// below; all are real MSX features, not bugs, just not needed yet to
// validate the core.Lexer "v1" contract for real - see OUTLINE.md,
// Bloco 2):
//   - The "”" multi-line comment block (c_o_brem) - spans several
//     source lines, which needs its own state across Lex calls.
//   - DATA's comma-separated literal-item semantics (get_data_line in
//     the original engine) - "DATA" itself is recognized as its own
//     token kind, but its arguments are lexed by the normal rules
//     below instead of as raw literal text. Close enough to validate
//     the contract; the real echoing behavior is Parser-stage work.
//   - Unicode-to-ASCII glyph translation (c_replacements/c_original/
//     c_translat) - that is Parser Pass 5 work in the original engine,
//     not the Lexer's.
type Lexer struct{}

func (Lexer) Init(*core.CompileContext) {}

func (Lexer) Lex(ctx *core.CompileContext, remaining string, atLineStart bool) (int, []core.Token, bool, error) {
	if remaining == "" {
		return 0, nil, false, nil
	}

	// Extended (2-char) symbols MUST be checked before their
	// single-char prefixes, or e.g. "+=" would wrongly match "+" and
	// leave a dangling "=". (badig_msx.py's classic_groups lists
	// plain symbols before extended ones, but that is a single
	// whole-nugget-match regex, not prefix matching on raw text like
	// this port does - the two are not directly comparable; this
	// order is the one that is actually correct for prefix matching.)
	for _, s := range extendedSymbols {
		if strings.HasPrefix(remaining, s) {
			return len(s), one(KindSymbol, s), true, nil
		}
	}
	for _, s := range symbols {
		// "#" immediately followed by a letter is a shared Dignified
		// toggle-rem tag ("#a", "#none", "#all" - badig_dignified.py's
		// d_togrem), not MSX's own "#" symbol (file channel refs like
		// "#1" in PRINT/OPEN - confirmed used that way in
		// badig/examples/msx/CGK173.dmx). Refusing here lets core.Lex's
		// own shared fallback claim the whole "#word" instead; "#1"
		// etc. still falls through to the plain match right below.
		//
		// "#" immediately followed by ANOTHER "#" is ALSO always
		// refused, regardless of position: core.Lex's own fallback
		// decides whether it's "##" (a Dignified line comment, works
		// anywhere - badig_dignified.py's d_linrem) or "###" (a
		// Dignified comment BLOCK, only when alone at the start of a
		// line - d_o_rems), since only core knows atLineStart.
		if s == "#" && len(remaining) > 1 && (isLetter(remaining[1]) || remaining[1] == '#') {
			continue
		}
		if strings.HasPrefix(remaining, s) {
			return len(s), one(KindSymbol, s), true, nil
		}
	}

	switch remaining[0] {
	case '\'':
		// "''" at the start of a line is ALWAYS MSX's own classic
		// comment BLOCK opener (badig_dignified.py's C_O_BREM, "'"
		// doubled), regardless of what else is on that same line -
		// confirmed real content routinely shares the opening (and
		// closing) line with the marker in
		// badig/examples/msx/CGK173.dmx's own header. Refuse
		// unconditionally here so core.Lex's own block-comment
		// fallback (ver pipeline.go) decides the rest; every OTHER
		// "'"/"''" (mid-line) keeps today's plain behavior: the rest
		// of the line is one comment.
		if atLineStart && strings.HasPrefix(remaining, "''") {
			return 0, nil, false, nil
		}
		return len(remaining), one(KindComment, remaining), true, nil
	case ':':
		return 1, one(KindSeparator, ":"), true, nil
	case '?':
		return 1, one(KindInstruction, "?"), true, nil
	case '&':
		if n, tok, ok := scanBaseLiteral(remaining); ok {
			return n, []core.Token{tok}, true, nil
		}
	}

	if n, tok, ok := scanDecimalNumber(remaining); ok {
		return n, []core.Token{tok}, true, nil
	}

	if isLetter(remaining[0]) {
		if n, tok, ok := scanUSRLike(remaining); ok {
			return n, []core.Token{tok}, true, nil
		}

		word := scanKeywordCandidate(remaining)
		upper := strings.ToUpper(word)
		// scanKeywordCandidate stops at the first non-letter, so word
		// is only a COMPLETE token if what immediately follows isn't
		// itself a valid identifier-continuation character. Confirmed
		// two real bugs against badig/examples/msx/CGK173.dmx: "COPY"
		// is a real instruction, but "copy_VRAM" (an ordinary
		// identifier that happens to start with it) was being wrongly
		// split into the COPY instruction + a Dignified separator +
		// "VRAM"; "COLOR" is a real instruction too, but "color1"
		// (one of six ordinary numbered parameters,
		// ".set_color(color1=color1, ...)") was wrongly split into
		// COLOR + the number 1. Confirmed digits belong in this guard
		// too (reversing this function's own earlier doc comment,
		// which assumed otherwise without checking): badig_dignified.py's
		// join_commands wraps every keyword alternative in `^...$`
		// (badig.py:134-139), an EXACT match against the lexer's own
		// pre-segmented word candidate - "GOTO10" segments as ONE
		// candidate the same way "color1" does, so it would ALSO fail
		// `^GOTO$` and fall through to the identifier pattern in the
		// real engine, not split into GOTO+10 as this file assumed
		// before actually checking.
		if len(word) >= len(remaining) || !isIdentifierContinuation(remaining[len(word)]) {
			switch {
			case upper == "REM":
				return len(remaining), one(KindComment, remaining), true, nil
			case upper == "DATA":
				return len(word), one(KindData, word), true, nil
			case contains(operators, upper):
				return len(word), one(KindOperator, word), true, nil
			case contains(functionsDollar, upper), contains(functionsPlain, upper):
				return len(word), one(KindFunction, word), true, nil
			case contains(jumpKeywords, upper):
				return len(word), one(KindJump, word), true, nil
			case contains(instructions, upper):
				return len(word), one(KindInstruction, word), true, nil
			}
			// Checked last so MSXBAS2ROM's extra vocabulary never
			// changes how a word MSX-BASIC already knows is classified.
			if bas2romEnabled(ctx) {
				if kind, ok := bas2romKinds[upper]; ok {
					return len(word), one(kind, word), true, nil
				}
			}
		}
		// Not a keyword: let the driver's generic fallback take over.
		// It only recognizes a lowercase-starting run as a Dignified
		// identifier - an uppercase word that isn't a keyword falls
		// through all the way to a single raw character, same
		// tolerant behavior as the original engine's "character not
		// recognized" diagnostic path.
		return 0, nil, false, nil
	}

	return 0, nil, false, nil
}

func one(kind core.TokenKind, value string) []core.Token {
	return []core.Token{{Kind: kind, Value: value}}
}

func isLetter(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// isIdentifierContinuation reports whether c could extend an
// identifier that already started before it - used to reject a
// keyword-candidate match that's actually just a PREFIX of a longer
// identifier (ver scanKeywordCandidate's own caller and scanUSRLike).
// Includes digits (confirmed real: "color1" collided with the COLOR
// instruction the same way "copy_VRAM" collided with COPY - ver the
// caller's own doc comment for why "GOTO10" turned out not to be a
// real counter-example after all).
func isIdentifierContinuation(c byte) bool {
	return isLetter(c) || isDigit(c) || c == '_'
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// scanKeywordCandidate extracts a run of letters, plus one trailing
// "$" if present (so function names like "ATTR$" are captured whole).
// It does NOT itself consume trailing digits - USR/DEFUSR's own
// single device-number digit is handled separately by scanUSRLike -
// but the caller's own isIdentifierContinuation check (right after
// calling this) rejects the match entirely when a digit immediately
// follows anyway, so a word like "color1" still correctly falls
// through to the identifier pattern as one token, never split at the
// letter/digit boundary.
func scanKeywordCandidate(s string) string {
	i := 0
	for i < len(s) && isLetter(s[i]) {
		i++
	}
	if i < len(s) && s[i] == '$' {
		i++
	}
	return s[:i]
}

// scanUSRLike handles the two instructions/functions whose name may
// carry a single trailing device-number digit (badig_msx.py:38,52:
// `DEFUSR(\d)?`, `USR(\d)?`).
func scanUSRLike(remaining string) (int, core.Token, bool) {
	for base, kind := range map[string]core.TokenKind{"DEFUSR": KindInstruction, "USR": KindFunction} {
		if len(remaining) < len(base) || !strings.EqualFold(remaining[:len(base)], base) {
			continue
		}
		n := len(base)
		if n < len(remaining) && isDigit(remaining[n]) {
			n++
		}
		if n < len(remaining) && isIdentifierContinuation(remaining[n]) {
			continue
		}
		return n, core.Token{Kind: kind, Value: remaining[:n]}, true
	}
	return 0, core.Token{}, false
}

var (
	hexLiteralPattern    = regexp.MustCompile(`(?i)^&H[0-9a-f]+`)
	octLiteralPattern    = regexp.MustCompile(`(?i)^&O[0-7]+`)
	binLiteralPattern    = regexp.MustCompile(`(?i)^&B[01]+`)
	decimalNumberPattern = regexp.MustCompile(`(?i)^(\d*\.?)?\d+([de][+-]\d+)?[%#!]?`)
)

// scanBaseLiteral recognizes &H/&O/&B literals. Mirrors c_numhex/
// c_numoct/c_numbin (badig_msx.py:105-109) - at this Lexer stage it
// only needs to find the TEXT EXTENT; byte encoding (and the real
// &B-doesn't-actually-compute-anything discrepancy) is the Batoken
// tokenizer's job, already handled in tokenizer.go.
func scanBaseLiteral(remaining string) (int, core.Token, bool) {
	for _, re := range []*regexp.Regexp{hexLiteralPattern, octLiteralPattern, binLiteralPattern} {
		if m := re.FindString(remaining); m != "" {
			return len(m), core.Token{Kind: KindNumber, Value: m}, true
		}
	}
	return 0, core.Token{}, false
}

// scanDecimalNumber mirrors c_numdec (badig_msx.py:103): an optional
// integer part with an optional decimal point, a mandatory digit run,
// an optional D/E exponent, and an optional %/#/! type suffix.
func scanDecimalNumber(remaining string) (int, core.Token, bool) {
	m := decimalNumberPattern.FindString(remaining)
	if m == "" {
		return 0, core.Token{}, false
	}
	return len(m), core.Token{Kind: KindNumber, Value: m}, true
}
