package msx

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Ported from badig/msx/msxbader.py - by far the largest and most
// intricate of the project's 3 DignifieRs (654 lines of Python,
// OUTLINE.md weight A vs M for the other two), because its element
// scanner leans on regex LOOKAHEAD ((?=...)) at several points that
// Go's RE2 engine cannot express at all - so, unlike the ZX Spectrum
// DignifieR (which reuses its platform's forward-path tokenizer
// internals) and even the ZX81 one (whose own scanner, while
// standalone, needed no lookahead), this file hand-rolls its own
// scanner from scratch, one match-attempt at a time, replicating each
// lookahead as an ordinary (non-consuming) check instead.
//
// Hardcoded to msxbader.py's own factory defaults (see OUTLINE.md,
// Bloco 2): conv_lower=True, keep_spcs=False, format_label="is"
// (blank line before EVERY label, even the program's very first line
// - confirmed empirically there is NO guard against an empty-so-far
// output here, unlike the ZX81/Spectrum ports), format_rems=""
// (REM/' lines kept as-is, no removal/reindent/move-to-end),
// unravel_if="" (IF/THEN/ELSE never split on their own), unravel_for=
// "f" (FOR/NEXT DO unravel - this is the one platform of the 3 where
// a real default is "on", so the colon-splitting machinery cannot be
// skipped the way it was for ZX81/Spectrum), unravel_colons="c"
// (colon-triggered splits, when they happen, carry the colon to the
// START of the next line rather than indenting under it - confirmed
// this means do_lines' own per-split indent/indent_acc counter never
// moves, since that only happens under the "i"/"w" variants; dropped
// entirely from this port, kept only as the always-"" unravel check
// below for documentation). conv_locprt=True is NOT implemented here
// even though it is the real tool's own default: its only
// implementation in msxbader.py (the LOCATE/PRINT -> "[?](r,c)"
// conversion, mirroring the ZX81/Spectrum ports' own convert_print_at)
// is entirely commented out in the shipped source (msxbader.py:423-
// 434) - confirmed by reading it - so despite the flag and its CLI
// switch (-cp) existing, the real tool never actually performs this
// conversion either; nothing to port.
//
// A second, deliberate divergence from the ZX81/Spectrum DignifieRs:
// MSX's own dignify() does NOT resolve a branch target that falls
// between two real line numbers to the next existing one (no ROM/
// interpreter renumbering concept here at all) - it takes whatever
// integer literal followed a branch keyword (GOTO/GOSUB/RUN/RESTORE/
// LIST/LLIST/RENUM/DELETE/AUTO/ERL/RESUME/THEN/ELSE) completely
// literally, wrapping it as "{l_N}" (or "{@}" for a self-reference)
// whether or not N is ever a real line number in the program -
// confirmed against the real CGK173.amx golden vector, whose own
// "ON ERROR GOTO 0" (line 0 never exists - lines start at 10) comes
// out as a dangling "{l_0}", with only a non-fatal warning on stderr
// (check_labels, not ported here - it has no effect on the output
// under format_rems="", only a show_log call this project's other 2
// DignifieR ports also don't replicate).
var msxDigInstr = []string{
	"AND", "BASE", "BEEP", "BLOAD", "BSAVE", "CALL", "CIRCLE", "CLEAR",
	"CLOAD", "CLOSE", "CLS", "CMD", "COLOR", "CONT", "COPY", "CSAVE",
	"CSRLIN", "DATA", "DEF", "DEFDBL", "DEFINT", "DEFSNG", "DEFSTR", "DIM",
	"DRAW", "DSKI", "END", "EQV", "ERASE", "ERR", "ERROR", "FIELD", "FILES",
	"FN", "FOR", "GET", "IF", "INPUT", "INTERVAL", "IMP", "IPL", "KILL",
	"LET", "LFILES", "LINE", "LOAD", "LOCATE", "LPRINT", "LSET", "MAX",
	"MERGE", "MOD", "MOTOR", "NAME", "NEW", "NEXT", "NOT", "OFF", "ON",
	"OPEN", "OR", "OUT", "OUTPUT", "PAINT", "POINT", "POKE", "PRESET",
	"PRINT", "PSET", "PUT", "READ", "REM", "RSET", "SAVE", "SCREEN", "SET",
	"SOUND", "STEP", "STOP", "SWAP", "TIME", "TO", "TROFF", "TRON", "USING",
	"VPOKE", "WAIT", "WIDTH", "XOR", "?", "'",
}

var msxDigFunct = []string{
	"ABS", "ASC", "ATN", "ATTR$", "BIN$", "CDBL", "CHR$", "CINT",
	"COS", "CSNG", "CVD", "CVI", "CVS", "DSKF", "DSKO$", "EOF", "EXP",
	"FIX", "FPOS", "FRE", "HEX$", "INKEY$", "INP", "INPUT$", "INSTR",
	"INT", "KEY", "LEFT$", "LEN", "LOC", "LOF", "LOG", "LPOS", "MID$",
	"MKD$", "MKI$", "MKS$", "OCT$", "PAD", "PDL", "PEEK", "PLAY",
	"POS", "RIGHT$", "RND", "SGN", "SIN", "SPACE$", "SPC", "SPRITE$",
	"SPRITE", "SQR", "STICK", "STR$", "STRIG", "STRING$", "TAB",
	"TAN", "USR", "VAL", "VARPTR", "VDP", "VPEEK",
}

var msxDigBranc = []string{
	"AUTO", "DELETE", "ELSE", "ERL", "GOSUB", "GOTO", "LIST", "LLIST",
	"RENUM", "RESTORE", "RESUME", "RETURN", "RUN", "THEN",
}

var msxDigFunctSet = msxDigBuildSet(msxDigFunct)
var msxDigBrancSet = msxDigBuildSet(msxDigBranc)
var msxDigKeywordsSorted = msxDigBuildKeywordList()

func msxDigBuildSet(list []string) map[string]bool {
	set := make(map[string]bool, len(list))
	for _, s := range list {
		set[s] = true
	}
	return set
}

// msxDigBuildKeywordList mirrors
// "keywords = instr + funct + branc; keywords.sort(key=len,
// reverse=True)" - longest-first so a prefix collision (confirmed
// real ones exist: DEF/DEFINT, INT/INTERVAL, INP/INPUT, LOC/LOCATE,
// ERR/ERROR, OUT/OUTPUT, SPRITE/SPRITE$) always resolves to the
// longest keyword actually present at a position, exactly like the
// Python alternation (which tries alternatives in the order they're
// joined, and - having been length-sorted first - the longer one
// always appears, and therefore matches, before the shorter one could
// even be tried).
func msxDigBuildKeywordList() []string {
	all := make([]string, 0, len(msxDigInstr)+len(msxDigFunct)+len(msxDigBranc))
	all = append(all, msxDigInstr...)
	all = append(all, msxDigFunct...)
	all = append(all, msxDigBranc...)
	sort.SliceStable(all, func(i, j int) bool { return len(all[i]) > len(all[j]) })
	return all
}

// msxDigToken is this file's own shallow scan unit - kind is one of
// "lit"/"flo"/"int"/"key"/"var"/"glu"/"col"/"ret"/"spc"/"msc",
// mirroring the named groups of msxbader.py's own `elements` regex
// template (lit/flo/int/key/var/glu/col/ret/spc/msc).
type msxDigToken struct {
	kind string
	text string
}

// msxDigLitMode mirrors which of the 3 compiled variants of `elements`
// is "current" (match_elements/match_tendline/match_tendsect in the
// Python) - a per-call parameter here instead of a package-level
// compiled-regex swap, but with the exact same 3 shapes.
type msxDigLitMode int

const (
	msxDigLitDefault msxDigLitMode = iota // match_elements: a normal "..." string
	msxDigLitEndline                      // match_tendline: REM/' - rest of the line, verbatim
	msxDigLitEndsect                      // match_tendsect: DATA - up to the next unquoted ':' or end
)

func msxDigIsAlnum(c byte) bool { return isLetter(c) || isDigit(c) }

func msxDigIsSigil(c byte) bool {
	return c == '!' || c == '#' || c == '$' || c == '%'
}

func msxDigIsSpace(c byte) bool { return c == ' ' || c == '\t' }

func msxDigIsExpMarker(c byte) bool {
	return c == 'E' || c == 'e' || c == 'D' || c == 'd'
}

// msxDigHasKeywordAt reports whether some keyword starts at line[p:],
// case-insensitively - used both by the `var` scanner's own boundary
// check and by the number scanners' rejkwnum.
func msxDigHasKeywordAt(line string, p int) bool {
	if p >= len(line) {
		return false
	}
	_, ok := msxDigMatchKeyword(line, p)
	return ok
}

func msxDigMatchKeyword(line string, p int) (string, bool) {
	for _, kw := range msxDigKeywordsSorted {
		if hasUpperPrefix(line[p:], kw) {
			return line[p : p+len(kw)], true
		}
	}
	return "", false
}

// msxDigConsumeRejkwnum mirrors rejkwnum = ((?=keyw_list)|[EDed])? -
// an OPTIONAL group whose first alternative is a zero-width lookahead
// (so it never actually rejects anything; it only ever either consumes
// nothing, when a keyword starts right there, or consumes exactly one
// E/D/e/d exponent-marker character). The lookahead alternative is
// tried FIRST (confirmed against the real tool: "10END" still parses
// line number 10, not "10E", because the keyword lookahead for "END"
// wins before the E/D branch ever gets a chance).
func msxDigConsumeRejkwnum(line string, p int) int {
	if msxDigHasKeywordAt(line, p) {
		return p
	}
	if p < len(line) && msxDigIsExpMarker(line[p]) {
		return p + 1
	}
	return p
}

// msxDigMatchFlo mirrors flo = r'\d*\.\d+{rejkwnum}?[+-]?\d*'.
func msxDigMatchFlo(line string, p int) (string, int, bool) {
	i := p
	for i < len(line) && isDigit(line[i]) {
		i++
	}
	if i >= len(line) || line[i] != '.' {
		return "", p, false
	}
	i++
	fracStart := i
	for i < len(line) && isDigit(line[i]) {
		i++
	}
	if i == fracStart {
		return "", p, false
	}
	i = msxDigConsumeRejkwnum(line, i)
	if i < len(line) && (line[i] == '+' || line[i] == '-') {
		i++
	}
	for i < len(line) && isDigit(line[i]) {
		i++
	}
	return line[p:i], i, true
}

// msxDigMatchInt mirrors int = r'\d+{rejkwnum}?'.
func msxDigMatchInt(line string, p int) (string, int, bool) {
	i := p
	for i < len(line) && isDigit(line[i]) {
		i++
	}
	if i == p {
		return "", p, false
	}
	i = msxDigConsumeRejkwnum(line, i)
	return line[p:i], i, true
}

// msxDigMatchVar mirrors
// var = r'[a-z]({rejkwvar}|[a-z0-9]*?{rejkwvar})[!#$%]?' - a leading
// letter, then as many further letters/digits as it takes to reach a
// position where either a keyword starts or the run of alphanumerics
// simply ends, whichever comes first (confirmed real: "MAXFILES"
// matches only "MAX" here, since the keyword "MAX" starts immediately
// after the mandatory first letter - the non-greedy rejkwvar lookahead
// succeeds at the very first opportunity it gets), then an optional
// single trailing type sigil.
func msxDigMatchVar(line string, p int) (string, int, bool) {
	if p >= len(line) || !isLetter(line[p]) {
		return "", p, false
	}
	i := p + 1
	for {
		if msxDigHasKeywordAt(line, i) {
			break
		}
		if i >= len(line) || !msxDigIsAlnum(line[i]) {
			break
		}
		i++
	}
	if i < len(line) && msxDigIsSigil(line[i]) {
		i++
	}
	return line[p:i], i, true
}

// msxDigGlueOps mirrors forcetogt = r'(<=|>=|=<|=>|\)-\()' - matched
// as its own `glu` token so these specific sequences are never split
// apart by the later per-character forced-spacing rule around '-'.
var msxDigGlueOps = []string{")-(", "<=", ">=", "=<", "=>"}

func msxDigMatchGlue(line string, p int) (string, bool) {
	for _, op := range msxDigGlueOps {
		if strings.HasPrefix(line[p:], op) {
			return op, true
		}
	}
	return "", false
}

// msxDigMatchLit mirrors whichever of getstrings/to_endline/to_endsect
// is "current" for this one call.
func msxDigMatchLit(line string, p int, mode msxDigLitMode) (string, int, bool) {
	switch mode {
	case msxDigLitEndline:
		// to_endline = r'.*(?=\r)' - everything up to (not including)
		// the trailing \r sentinel dignify() always appends.
		end := strings.IndexByte(line[p:], '\r')
		if end < 0 {
			end = len(line) - p
		}
		return line[p : p+end], p + end, true
	case msxDigLitEndsect:
		// to_endsect = r'(("(?:[^"]*)(?:"|(?=\r)))?.*?)*?(?=\:|\r)' -
		// up to the next unquoted ':' or '\r', treating any quoted
		// span along the way as atomic (so a colon INSIDE a DATA
		// string literal never ends the segment early).
		i := p
		for i < len(line) {
			if line[i] == '"' {
				j := i + 1
				for j < len(line) && line[j] != '"' && line[j] != '\r' {
					j++
				}
				if j < len(line) && line[j] == '"' {
					j++
				}
				i = j
				continue
			}
			if line[i] == ':' || line[i] == '\r' {
				break
			}
			i++
		}
		return line[p:i], i, true
	default:
		// getstrings = r'"(?:[^"]*)((?:")|(?=\r))' - a normal quoted
		// string; if never closed, it extends to (not including) \r.
		if p >= len(line) || line[p] != '"' {
			return "", p, false
		}
		i := p + 1
		for i < len(line) && line[i] != '"' && line[i] != '\r' {
			i++
		}
		if i < len(line) && line[i] == '"' {
			i++
		}
		return line[p:i], i, true
	}
}

// msxDigMatchElement scans one `elements`-equivalent token at
// line[p:], trying each alternative in the SAME order as the Python
// regex's own alternation (lit, flo, int, key, var, glu, col, ret,
// spc, msc) - order matters: e.g. "key" must be tried before "var" for
// the keyword-prefix-of-identifier quirk (confirmed real: "totalcost"
// renders as "to tal cos t") to come out the same way it does in the
// real tool.
func msxDigMatchElement(line string, p int, mode msxDigLitMode) (msxDigToken, int) {
	if text, next, ok := msxDigMatchLit(line, p, mode); ok {
		return msxDigToken{"lit", text}, next
	}
	if text, next, ok := msxDigMatchFlo(line, p); ok {
		return msxDigToken{"flo", text}, next
	}
	if text, next, ok := msxDigMatchInt(line, p); ok {
		return msxDigToken{"int", text}, next
	}
	if text, ok := msxDigMatchKeyword(line, p); ok {
		return msxDigToken{"key", text}, p + len(text)
	}
	if text, next, ok := msxDigMatchVar(line, p); ok {
		return msxDigToken{"var", text}, next
	}
	if text, ok := msxDigMatchGlue(line, p); ok {
		return msxDigToken{"glu", text}, p + len(text)
	}
	if line[p] == ':' {
		return msxDigToken{"col", ":"}, p + 1
	}
	if line[p] == '\r' {
		return msxDigToken{"ret", "\r"}, p + 1
	}
	if msxDigIsSpace(line[p]) {
		q := p
		for q < len(line) && msxDigIsSpace(line[q]) {
			q++
		}
		return msxDigToken{"spc", line[p:q]}, q
	}
	return msxDigToken{"msc", line[p : p+1]}, p + 1
}

// msxDigMatchForNextVars mirrors
// get_fornv = r'(\s*\w*\s*,?\s*)*?(?=then|else|:|\r)' - the variable
// list NEXT may carry ("NEXT I", "NEXT I,J"), consumed greedily up to
// (not including) THEN/ELSE/':'/'\r': equivalent to the lazy regex
// here since every character it can ever consume (space, word
// character, comma) is otherwise meaningless at this position.
func msxDigMatchForNextVars(line string, p int) (string, int) {
	i := p
	for i < len(line) {
		rest := line[i:]
		if hasUpperPrefix(rest, "THEN") || hasUpperPrefix(rest, "ELSE") {
			break
		}
		c := line[i]
		if c == ':' || c == '\r' {
			break
		}
		if c == ' ' || c == '\t' || isLetter(c) || isDigit(c) || c == '_' || c == ',' {
			i++
			continue
		}
		break
	}
	return line[p:i], i
}

func msxDigCheckSpaceBefore(c byte) bool {
	if c == 0 {
		return false
	}
	return (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
		c == '{' || c == '}' || c == '"' || c == ')' || c == '$'
}

func msxDigCheckSpaceAfter(c byte, isFunctionKeyword bool) bool {
	if c == 0 {
		return false
	}
	if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '{' || c == '}' || c == '"' {
		return true
	}
	return c == '(' && !isFunctionKeyword
}

func msxDigIsStripChar(c byte) bool { return c == ',' || c == ':' }

func msxDigIsForceSpaceBefore(s string) bool {
	switch s {
	case "#", "+", "-", "*", "/", "^", "\\":
		return true
	}
	return false
}

func msxDigIsForceSpaceAfter(s string) bool {
	switch s {
	case "+", "-", "*", "/", "^", "\\":
		return true
	}
	return false
}

// msxDigForceSpace mirrors force_space exactly.
func msxDigForceSpace(match string, pMatch, nMatch byte) string {
	trimmed := strings.TrimSpace(match)
	if msxDigIsForceSpaceBefore(trimmed) && pMatch != ' ' {
		match = " " + match
	}
	if msxDigIsForceSpaceAfter(trimmed) && nMatch != ' ' {
		match += " "
	}
	return match
}

func msxDigSpc(b bool) string {
	if b {
		return " "
	}
	return ""
}

// msxDigLines mirrors do_lines(lnumber, line) - the core per-line
// state machine. line must already carry the trailing '\r' sentinel
// dignify() always appends (needed so the keyword/variable-boundary
// lookahead can always succeed even at the true end of the line's
// content). Returns the output segments for this one source line
// (dig_list, with its own dead indent dropped - see the package doc
// comment above) and the integer line numbers any branch keyword in
// it targeted (branch_l), later used to decide which lines become
// labels.
func msxDigLines(lnumber int, line string) ([]string, []int) {
	p := 0
	mode := msxDigLitDefault
	match := " "
	digLine := ""
	tempFor := 0
	unravel := false // 'i'/'w' never in unravel_colons = "c" (hardcoded)
	var digList []string
	var branchL []int
	keepCaps := false
	isBranching := false

	for p < len(line) {
		split := false
		carryMatch := false
		loneMatch := false

		var pMatch byte
		prevSpc := false
		if match != "" {
			pMatch = toUpperByte(match[len(match)-1])
			prevSpc = msxDigCheckSpaceBefore(pMatch)
		}

		tok, next := msxDigMatchElement(line, p, mode)
		p = next
		match = tok.text
		mode = msxDigLitDefault

		var nMatch byte
		if p < len(line) {
			nMatch = toUpperByte(line[p])
		}
		isFunctionKeyword := tok.kind == "key" && msxDigFunctSet[strings.ToUpper(match)]
		nextSpc := msxDigCheckSpaceAfter(nMatch, isFunctionKeyword)

		if tok.kind == "spc" {
			match = " "
			if msxDigIsStripChar(nMatch) || msxDigIsStripChar(pMatch) {
				match = ""
			}
		}

		if isBranching && !(match == "," || tok.kind == "int" || tok.kind == "spc") {
			isBranching = false
		}

		switch {
		case tok.kind == "key":
			upper := strings.ToUpper(match)
			match = upper
			if p < len(line) {
				switch upper {
				case "REM", "'":
					mode = msxDigLitEndline
				case "DATA":
					mode = msxDigLitEndsect
				case "FOR":
					tempFor++
					unravel = tempFor != 0
					if strings.TrimSpace(digLine) != "" && strings.TrimSpace(digLine) != ":" {
						split = true
						carryMatch = true
						if !strings.HasSuffix(strings.TrimRight(digLine, " \t"), ":") {
							digLine = strings.TrimRight(digLine, " \t") + " _"
						} else {
							digLine = digLine[:len(digLine)-1]
							match = ":" + upper
						}
					}
				case "NEXT":
					tempFor--
					unravel = tempFor != 0
					varsText, varsEnd := msxDigMatchForNextVars(line, p)
					match = strings.TrimRight(upper, " \t") + " " + strings.TrimSpace(varsText)
					p = varsEnd
					c := 0
					if strings.TrimSpace(digLine) != "" {
						c++
						carryMatch = true
						if !strings.HasSuffix(strings.TrimRight(digLine, " \t"), ":") {
							split = true
							digLine = strings.TrimRight(digLine, " \t") + " _"
						} else {
							digLine = digLine[:len(digLine)-1]
							match = ":" + match
						}
						split = true
						c++
						if !strings.HasPrefix(strings.TrimSpace(line[p:]), ":") {
							match = strings.TrimRight(match, " \t") + " _"
						}
					}
					if c == 2 {
						loneMatch = true
					}
				}
			}
			if msxDigBrancSet[upper] {
				isBranching = true
			}
			match = msxDigSpc(prevSpc) + match + msxDigSpc(nextSpc)
		case tok.kind == "int" && isBranching:
			if n, err := strconv.Atoi(strings.TrimSpace(match)); err == nil {
				if n == lnumber {
					match = "{@}"
				} else {
					branchL = append(branchL, n)
					match = fmt.Sprintf("{l_%d}", n)
				}
			}
		case tok.kind == "lit":
			keepCaps = true
		}

		if (unravel && tok.kind == "col") || tok.kind == "ret" {
			split = true
			carryMatch = true
		}

		if !keepCaps {
			match = strings.ToLower(match)
		}

		match = msxDigForceSpace(match, pMatch, nMatch)

		if !carryMatch {
			digLine += match
		}

		if split {
			digList = append(digList, strings.TrimLeft(digLine, " \t"))
			line = line[p:]
			p = 0
			digLine = ""
			if loneMatch {
				digList = append(digList, strings.TrimLeft(match, " \t"))
				match = ""
			}
			if carryMatch {
				digLine += match
			}
		}

		keepCaps = false
	}

	return digList, branchL
}

// msxDigDecodeLatin1 reinterprets s's raw bytes as latin1 codepoints
// (the identity mapping for 0x00-0xFF) and re-encodes them as proper
// UTF-8 - s need not be valid UTF-8 going in.
func msxDigDecodeLatin1(s string) string {
	runes := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		runes[i] = rune(s[i])
	}
	return string(runes)
}

func msxDigIsAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// Dignify converts a numbered Classic MSX listing (as produced by
// CompileFile's own amxPath output, typed by hand, copied from a book/
// magazine, or extracted from a real MSX disk/tape) into a Dignified
// source - ported from dignify()/assemble_dignified() (badig/msx/
// msxbader.py), cross-checked against the real tool's own output for
// examples/msx/CGK173.amx (the project's one real-world MSX listing)
// plus many synthetic cases built this session (nested FOR/NEXT,
// labels, self-jump, DATA/REM, the keyword-prefix-of-identifier quirk).
//
// Removes line numbers, creates "{l_N}" labels only for the lines a
// branch keyword (GOTO/GOSUB/RUN/RESTORE/LIST/LLIST/RENUM/DELETE/AUTO/
// ERL/RESUME/ON...GOTO/IF...THEN/...ELSE) actually targets, resolving
// a self-reference to the Dignified "{@}" shorthand - but, unlike the
// ZX81/Spectrum ports, NEVER resolving a target to the next existing
// line, and never erroring on one that doesn't exist at all (see the
// package doc comment above).
func Dignify(source string) (string, error) {
	type parsedLine struct {
		number   int
		segments []string
	}

	// source is treated as raw latin1-encoded bytes, mirroring
	// load_file's own `encoding='latin1'` (not plain ASCII/UTF-8 like
	// every other LoadFile-style reader in this project) - confirmed
	// necessary, not optional: examples/msx/CGK173.amx's own string
	// literals carry real high-byte box-drawing/accented characters,
	// and the real tool's save_file (default text mode - UTF-8 on
	// this machine's Python) re-encodes them, so a byte-for-byte
	// passthrough (what every OTHER LoadFile-style reader in this
	// project does) mismatches the golden vector on exactly those
	// bytes. Harmless no-op for plain ASCII input.
	source = msxDigDecodeLatin1(source)

	var lines []parsedLine
	prevLine := 0
	labels := map[int]bool{}

	for _, raw := range strings.Split(source, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if msxDigIsAllDigits(line) {
			continue
		}
		if !isDigit(line[0]) {
			return "", fmt.Errorf("BASIC line %d: missing a line number after this line", prevLine)
		}

		i := 0
		for i < len(line) && isDigit(line[i]) {
			i++
		}
		lnumber, err := strconv.Atoi(line[:i])
		if err != nil {
			return "", fmt.Errorf("invalid line number: %q", line[:i])
		}
		if lnumber <= prevLine {
			return "", fmt.Errorf("BASIC line %d: line number out of order (must be greater than %d)", lnumber, prevLine)
		}
		prevLine = lnumber

		body := strings.TrimSpace(line[i:]) + "\r"
		segments, branchTargets := msxDigLines(lnumber, body)
		for _, t := range branchTargets {
			labels[t] = true
		}
		lines = append(lines, parsedLine{number: lnumber, segments: segments})
	}

	var out []string
	labelIndent := ""
	for _, l := range lines {
		if labels[l.number] {
			out = append(out, "")
			labelIndent = "\t"
			out = append(out, fmt.Sprintf("{l_%d}", l.number))
		}
		for _, seg := range l.segments {
			out = append(out, labelIndent+seg)
		}
	}

	return strings.Join(out, "\n") + "\n", nil
}
