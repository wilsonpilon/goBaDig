package zx81

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Ported from badig/zx81/zx81bader.py - a standalone tool with its
// OWN shallow element scanner (ELEMENTS, tokenize()), never sharing
// code with tokenizer_zx81.py/this package's own Tokenize (unlike the
// ZX Spectrum DignifieR, which reuses its platform's forward-path
// tokenizer internals directly). Reading the Python in full was the
// only way to find this out, so Dignify below is self-contained by
// necessity, not by choice.
//
// Hardcoded to zx81bader.py's own factory defaults, same scope
// decision as the ZX Spectrum DignifieR (see OUTLINE.md, Bloco 3):
// conv_lower=True, keep_spcs=False, conv_printat=True,
// format_label="is" (indent lines once any label appears, blank line
// before each label), format_rems="" (REM lines kept as-is),
// unravel_if="" (IF lines never broken on THEN), rename_vars=""
// (no renaming) - none of -tl/-ks/-cp/-fl/-fr/-ut/-rv are exposed by
// any goBaDig interface yet.

// instrKeywords/functKeywords/jumpKeywords mirror zx81bader.py's own
// instr/funct/branc module-level lists exactly (order doesn't matter
// here - only membership).
var instrKeywords = map[string]bool{
	"COPY": true, "RETURN": true, "CLEAR": true, "UNPLOT": true, "CLS": true,
	"IF": true, "RANDOMIZE": true, "RAND": true, "SAVE": true, "RUN": true,
	"PLOT": true, "PRINT": true, "POKE": true, "NEXT": true, "PAUSE": true,
	"LET": true, "LIST": true, "LOAD": true, "INPUT": true, "GOSUB": true,
	"GOTO": true, "FOR": true, "REM": true, "DIM": true, "CONTINUE": true,
	"CONT": true, "SCROLL": true, "NEW": true, "FAST": true, "SLOW": true,
	"STOP": true, "LLIST": true, "LPRINT": true, "STEP": true, "TO": true,
	"THEN": true, "AND": true, "OR": true, "NOT": true,
}

var functKeywords = map[string]bool{
	"CHR$": true, "STR$": true, "INKEY$": true, "USR": true, "PEEK": true,
	"ABS": true, "SGN": true, "SQR": true, "INT": true, "EXP": true,
	"LN": true, "ATN": true, "ACS": true, "ASN": true, "TAN": true,
	"COS": true, "SIN": true, "LEN": true, "VAL": true, "CODE": true,
	"TAB": true, "AT": true, "PI": true, "RND": true,
}

var jumpKeywordsZX81 = map[string]bool{
	"GOTO": true, "GOSUB": true, "RUN": true, "LIST": true, "LLIST": true,
}

// dignifyLineRe mirrors zx81bader.py's own LINE (allows, and discards,
// leading whitespace before the line number - unlike the Spectrum
// port's lineRe, there is no required separating space: "\s?" is
// optional, so e.g. "10REM x" is still a valid line).
var dignifyLineRe = regexp.MustCompile(`^\s*(\d+)\s?(.*)$`)

// elementToken is this file's own shallow scan unit - kind is one of
// "hex"/"str"/"num"/"word"/"kw"/"fn"/"rem"/"spc"/"op"/"label"/
// "define"/"comment", mirroring the (kind, text) pairs zx81bader.py's
// own tokenize()/ELEMENTS produce and later mutate in place.
type elementToken struct {
	kind  string
	value string
}

// alnumKinds mirrors ALNUM in zx81bader.py - the kinds needs_space
// treats as "solid" (needing a separating space before a keyword/
// function or after one, so two adjacent solid tokens never fuse into
// a different token when re-rendered).
var alnumKinds = map[string]bool{
	"num": true, "word": true, "kw": true, "fn": true, "str": true,
	"label": true, "define": true,
}

// isDecimalLiteralZX81 mirrors Python's str.isdigit(): true only for
// a nonempty run of ASCII digits - the float/exponent number shapes
// matchNumber can also produce ("3.14", "1E5") are NOT safely
// renumberable jump targets, same reasoning as the Spectrum port's
// own isDecimalLiteral.
func isDecimalLiteralZX81(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func isSpaceByteZX81(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n' || b == '\v' || b == '\f'
}

func isLetterZX81(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isDigitZX81(b byte) bool {
	return b >= '0' && b <= '9'
}

func hasPrefixFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// matchNumber mirrors ELEMENTS' own num alternative:
// (?:\d+\.?\d*|\.\d+)(?:[Ee][+-]?\d+)?. Returns p itself (no match)
// when nothing numeric starts at p.
func matchNumber(body string, p int) int {
	i := p
	matched := false
	if i < len(body) && isDigitZX81(body[i]) {
		for i < len(body) && isDigitZX81(body[i]) {
			i++
		}
		matched = true
		if i < len(body) && body[i] == '.' {
			i++
			for i < len(body) && isDigitZX81(body[i]) {
				i++
			}
		}
	} else if i < len(body) && body[i] == '.' && i+1 < len(body) && isDigitZX81(body[i+1]) {
		i++
		for i < len(body) && isDigitZX81(body[i]) {
			i++
		}
		matched = true
	}
	if !matched {
		return p
	}
	if i < len(body) && (body[i] == 'E' || body[i] == 'e') {
		k := i + 1
		if k < len(body) && (body[k] == '+' || body[k] == '-') {
			k++
		}
		if k < len(body) && isDigitZX81(body[k]) {
			for k < len(body) && isDigitZX81(body[k]) {
				k++
			}
			return k
		}
	}
	return i
}

// matchGoKeyword mirrors ELEMENTS' own
// "GO\s*TO(?![A-Z0-9$])|GO\s*SUB(?![A-Z0-9$])" alternative: GO,
// optional whitespace, then TO or SUB, case-insensitively, rejected if
// immediately followed by another identifier character (so "GOTOX"
// stays one identifier, not "GOTO"+"X").
func matchGoKeyword(body string, p int) (int, bool) {
	if !hasPrefixFold(body[p:], "GO") {
		return 0, false
	}
	i := p + 2
	for i < len(body) && isSpaceByteZX81(body[i]) {
		i++
	}
	tryEnd := func(end int) (int, bool) {
		if end < len(body) {
			c := body[end]
			if isLetterZX81(c) || isDigitZX81(c) || c == '$' {
				return 0, false
			}
		}
		return end, true
	}
	if hasPrefixFold(body[i:], "TO") {
		if end, ok := tryEnd(i + 2); ok {
			return end, true
		}
	}
	if hasPrefixFold(body[i:], "SUB") {
		if end, ok := tryEnd(i + 3); ok {
			return end, true
		}
	}
	return 0, false
}

// matchIdent mirrors ELEMENTS' own plain-identifier alternative:
// [A-Za-z][A-Za-z0-9]*\$?
func matchIdent(body string, p int) int {
	if p >= len(body) || !isLetterZX81(body[p]) {
		return p
	}
	i := p + 1
	for i < len(body) && (isLetterZX81(body[i]) || isDigitZX81(body[i])) {
		i++
	}
	if i < len(body) && body[i] == '$' {
		i++
	}
	return i
}

// matchElement scans one ELEMENTS-equivalent token at body[p:],
// trying each alternative in the SAME order as the Python regex's own
// alternation (hex, str, num, word, spc, op) - order matters, since
// e.g. a leading digit must be claimed by "num" before "op"'s
// catch-all single-char rule ever gets a chance.
func matchElement(body string, p int) (kind, text string, next int) {
	if p+4 < len(body) && body[p] == '\\' && body[p+1] == '{' &&
		isHexDigit(body[p+2]) && isHexDigit(body[p+3]) && body[p+4] == '}' {
		return "hex", body[p : p+5], p + 5
	}
	if body[p] == '"' {
		q := p + 1
		for q < len(body) {
			if q+1 < len(body) && body[q] == '"' && body[q+1] == '"' {
				q += 2
				continue
			}
			if body[q] == '\\' && q+1 < len(body) {
				q += 2
				continue
			}
			if body[q] == '"' {
				break
			}
			q++
		}
		if q < len(body) && body[q] == '"' {
			q++
		}
		return "str", body[p:q], q
	}
	if end := matchNumber(body, p); end > p {
		return "num", body[p:end], end
	}
	if end, ok := matchGoKeyword(body, p); ok {
		return "word", body[p:end], end
	}
	if end := matchIdent(body, p); end > p {
		return "word", body[p:end], end
	}
	if isSpaceByteZX81(body[p]) {
		q := p
		for q < len(body) && isSpaceByteZX81(body[q]) {
			q++
		}
		return "spc", body[p:q], q
	}
	for _, op := range []string{"**", "<>", "<=", ">="} {
		if strings.HasPrefix(body[p:], op) {
			return "op", op, p + len(op)
		}
	}
	if body[p] == '\\' && p+2 < len(body) {
		return "op", body[p : p+3], p + 3
	}
	return "op", body[p : p+1], p + 1
}

// stripWhitespace removes every ASCII whitespace byte, mirroring
// re.sub(r'\s+', '', text) - used only to collapse "GO  TO"/"GO SUB"
// before the instr-keyword lookup.
func stripWhitespace(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if !isSpaceByteZX81(s[i]) {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// scanLineBody mirrors zx81bader.py's own tokenize(lnumber, body):
// repeatedly calls matchElement, then reclassifies a "word" into
// kw/fn/rem (REM consumes the rest of the line body verbatim and
// stops the scan, same as the Python's own break) or leaves it a
// plain variable/identifier - lowercasing every word-derived token
// (kw/fn/plain word alike; hex/str/num/spc/op are never touched,
// confirmed against the real tool's own output: a literal byte escape
// keeps whatever case it was written in).
func scanLineBody(body string) []elementToken {
	var tokens []elementToken
	p := 0
	for p < len(body) {
		kind, text, next := matchElement(body, p)
		if kind == "word" {
			upper := strings.ToUpper(stripWhitespace(text))
			if upper == "REM" {
				tokens = append(tokens, elementToken{"rem", "rem" + body[next:]})
				return tokens
			}
			switch {
			case instrKeywords[upper]:
				kind, text = "kw", upper
			case functKeywords[upper]:
				kind, text = "fn", upper
			}
			text = strings.ToLower(text)
		}
		tokens = append(tokens, elementToken{kind, text})
		p = next
	}
	return tokens
}

// codeAfter mirrors code_after: the index of the next non-"spc"
// element after i.
func codeAfter(tokens []elementToken, i int) int {
	i++
	for i < len(tokens) && tokens[i].kind == "spc" {
		i++
	}
	return i
}

// needsSpace mirrors needs_space exactly (keep_spcs is always false
// in this port, so render below never takes its "else if stg.ks"
// branch - the one case needs_space itself doesn't decide, a token
// touching a "hex" literal byte escape, is handled directly in render
// instead, same split the Python original uses).
func needsSpace(prev, cur elementToken) bool {
	switch {
	case prev.kind == "define":
		return true
	case prev.kind == "kw":
		return cur.value != "," && cur.value != ";" && cur.value != ")"
	case cur.kind == "kw" || cur.kind == "rem":
		return alnumKinds[prev.kind] || prev.value == ")"
	case prev.kind == "fn":
		return cur.kind == "num" || cur.kind == "word" || cur.kind == "fn" || cur.kind == "str" || cur.kind == "label"
	case cur.kind == "fn":
		return alnumKinds[prev.kind] || prev.value == ")"
	default:
		return (prev.kind == "num" || prev.kind == "word") && (cur.kind == "num" || cur.kind == "word")
	}
}

// render mirrors render(tokens): joins elements with the spacing the
// Dignified syntax/readability requires, dropping every original
// "spc" token except where a "hex" literal byte escape sits next to
// another element (where the Python keeps a single space if, and
// only if, one was originally there at all - "A space before \{7E}
// changes how the tokenizer stores a number", per its own comment).
func render(tokens []elementToken) string {
	var out strings.Builder
	var prev elementToken
	havePrev := false
	pending := ""
	for _, t := range tokens {
		if t.kind == "spc" {
			pending = t.value
			continue
		}
		if havePrev {
			if prev.kind == "hex" || t.kind == "hex" {
				if pending != "" {
					out.WriteByte(' ')
				}
			} else if needsSpace(prev, t) {
				out.WriteByte(' ')
			}
		}
		out.WriteString(t.value)
		prev = t
		havePrev = true
		pending = ""
	}
	return out.String()
}

// convertPrintAt mirrors convert_print_at: replaces "PRINT AT r,c;"
// with a single "define" token "[?](r,c)" - only the FIRST "AT" right
// after "PRINT", followed by exactly two comma-separated parts and a
// closing ";", qualifies; anything else (a "," where ";" was
// expected, a third part, no "AT" at all) leaves the tokens
// untouched.
func convertPrintAt(tokens []elementToken) []elementToken {
	var result []elementToken
	i := 0
	for i < len(tokens) {
		kind, text := tokens[i].kind, tokens[i].value
		j := codeAfter(tokens, i)
		if kind == "kw" && strings.ToUpper(text) == "PRINT" && j < len(tokens) &&
			tokens[j].kind == "fn" && strings.ToUpper(tokens[j].value) == "AT" {
			parts := [][]elementToken{nil}
			depth := 0
			j++
			for j < len(tokens) {
				partText := tokens[j].value
				if partText == "(" {
					depth++
				} else if partText == ")" {
					depth--
				} else if depth == 0 && partText == "," && len(parts) == 1 {
					parts = append(parts, nil)
					j++
					continue
				} else if depth == 0 && (partText == "," || partText == ";") {
					break
				}
				parts[len(parts)-1] = append(parts[len(parts)-1], tokens[j])
				j++
			}
			if j < len(tokens) && tokens[j].value == ";" && len(parts) == 2 {
				row := strings.TrimSpace(render(parts[0]))
				col := strings.TrimSpace(render(parts[1]))
				if row != "" && col != "" {
					result = append(result, elementToken{"define", fmt.Sprintf("[?](%s,%s)", row, col)})
					i = j + 1
					continue
				}
			}
		}
		result = append(result, tokens[i])
		i++
	}
	return result
}

// Dignify converts a numbered Classic ZX81 listing (as produced by
// CompileFile's own azxPath output, typed by hand, copied from a
// book/magazine, or exported by Go81's p2txt) into a Dignified
// source - ported from dignify()/assemble_dignified()
// (badig/zx81/zx81bader.py), cross-checked against the real tool's
// own output for both examples/zx81 files plus several synthetic
// cases built this session (multiple labels, a computed jump, a jump
// past the end of the program, a "#" comment line, a hex byte
// escape, GOTO's own line referencing itself).
//
// A line starting with "#" becomes a "##"-prefixed Dignified comment,
// unchanged otherwise, same as the Python. Removes line numbers,
// creates {l_N} labels only for the REAL jump destinations GOTO/
// GOSUB/RUN/LIST/LLIST actually use (resolving a target between lines
// to the next existing one, matching the ZX81 ROM; a target past the
// end of the program is kept as a label with no line to match it -
// the Python only warns, it never errors here, unlike the Spectrum
// port). A line whose own GOTO/GOSUB targets itself becomes the
// Dignified "jump to here" shorthand "{@}" instead of a label. A
// computed jump target (anything other than a single decimal literal)
// is left completely untouched - no renumbering-regularity concept
// exists for ZX81 the way it does for Spectrum, so this never errors
// either, only (per the Python) warns.
func Dignify(source string) (string, error) {
	type parsedLine struct {
		number    int
		isComment bool
		comment   string
		tokens    []elementToken
	}

	var lines []parsedLine
	prevLine := -1
	for _, raw := range strings.Split(source, "\n") {
		line := strings.TrimRight(raw, " \t\r\n\v\f")
		if strings.TrimSpace(line) == "" {
			continue
		}
		lstripped := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(lstripped, "#") {
			lines = append(lines, parsedLine{number: -1, isComment: true, comment: "##" + lstripped[1:]})
			continue
		}
		m := dignifyLineRe.FindStringSubmatch(line)
		if m == nil {
			if prevLine < 0 {
				return "", fmt.Errorf("missing a line number on the first non-blank line")
			}
			return "", tokenizeErrorf(prevLine, "missing a line number after this line")
		}
		number, err := strconv.Atoi(m[1])
		if err != nil {
			return "", tokenizeErrorf(prevLine, "invalid line number: %s", m[1])
		}
		if number <= prevLine {
			return "", tokenizeErrorf(number, "line number out of order (must be greater than %d)", prevLine)
		}
		prevLine = number
		lines = append(lines, parsedLine{number: number, tokens: scanLineBody(strings.TrimRight(m[2], " \t"))})
	}

	var numbers []int
	for _, l := range lines {
		if !l.isComment {
			numbers = append(numbers, l.number)
		}
	}

	labels := map[int]bool{}
	for li := range lines {
		if lines[li].isComment {
			continue
		}
		tokens := lines[li].tokens
		lnumber := lines[li].number
		for i, t := range tokens {
			if t.kind != "kw" || !jumpKeywordsZX81[strings.ToUpper(t.value)] {
				continue
			}
			j := codeAfter(tokens, i)
			if j >= len(tokens) {
				continue
			}
			if tokens[j].kind == "num" && isDecimalLiteralZX81(tokens[j].value) && codeAfter(tokens, j) >= len(tokens) {
				wanted, _ := strconv.Atoi(tokens[j].value)
				target := wanted
				found := false
				for _, n := range numbers {
					if n >= wanted {
						target = n
						found = true
						break
					}
				}
				_ = found // mirrors the Python: unmatched falls back to the literal wanted number
				if target == lnumber {
					tokens[j] = elementToken{"label", "{@}"}
				} else {
					labels[target] = true
					tokens[j] = elementToken{"label", fmt.Sprintf("{l_%d}", target)}
				}
			}
			// A non-literal (computed) jump target is left exactly as
			// it was scanned - the Python only warns here.
		}
	}

	var dignifiedCode []string
	labelIndent := ""
	for _, l := range lines {
		if l.isComment {
			dignifiedCode = append(dignifiedCode, l.comment)
			continue
		}
		if labels[l.number] {
			if len(dignifiedCode) > 0 {
				dignifiedCode = append(dignifiedCode, "")
			}
			labelIndent = "\t"
			dignifiedCode = append(dignifiedCode, fmt.Sprintf("{l_%d}", l.number))
		}
		tokens := convertPrintAt(l.tokens)
		text := render(tokens)
		if text == "" {
			dignifiedCode = append(dignifiedCode, "")
			continue
		}
		dignifiedCode = append(dignifiedCode, labelIndent+text)
	}

	return strings.Join(dignifiedCode, "\n") + "\n", nil
}
