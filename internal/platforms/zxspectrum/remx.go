package zxspectrum

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// remxArgsRe mirrors REMX_ARGS (tokenizer_zxspectrum.py:62-63):
// "<line>,<count>[,<byte or quoted character>]", anchored here since
// Go's regexp has no .fullmatch - callers already hand it a trimmed
// whole line, same as Python's own .fullmatch(arguments) call.
var remxArgsRe = regexp.MustCompile(`^\s*([0-9]+)\s*,\s*([0-9]+)\s*(?:,\s*([0-9]+|"(?:[^"]|"")*"|'[^']*'))?\s*$`)

const maxRemxCount = 65532

// remxEntry is one `REMX <line>,<count>[,<byte or quoted character>]`
// directive, extracted from the Dignified source before it ever
// reaches the Lexer/Parser.
type remxEntry struct {
	Number     int
	Payload    string
	SourceLine int
}

func isRemxIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') || b == '_' || b == '$'
}

// bareRemxRe/findMisplacedRemx mirror the same-named helpers in
// internal/platforms/zx81/remx.go - ver that file's own doc comment
// for why this safety net exists (a REMX that is not alone on its own
// source line must error clearly, never fall through silently).
// Spectrum's own Lexer/Parser already catch this case too (parser.go,
// Pass1) since "REMX" stays a recognized KindInstruction word here -
// this just gives a clearer, earlier message pinpointing the exact
// source line.
var bareRemxRe = regexp.MustCompile(`(?i)remx`)

func findMisplacedRemx(text string) bool {
	if i := strings.Index(text, "##"); i >= 0 {
		text = text[:i] // "##" removes the rest of the line unconditionally
	}
	idx := 0
	for {
		loc := bareRemxRe.FindStringIndex(text[idx:])
		if loc == nil {
			return false
		}
		start, end := idx+loc[0], idx+loc[1]
		beforeOK := start == 0 || !isRemxIdentChar(text[start-1])
		afterOK := end == len(text) || !isRemxIdentChar(text[end])
		if beforeOK && afterOK {
			return true
		}
		idx = end
	}
}

// parseRemxArgs parses one REMX directive's arguments, returning the
// absolute target line number, the byte count to reserve, and the
// fill byte - mirrors parse_remx's own argument handling
// (tokenizer_zxspectrum.py:246-271), minus the character-rendering
// half (remxByteText, below) which parse_remx does inline but this
// port keeps separate to mirror insertRemxLines' own repeat-by-count
// step (zx81/remx.go does the same split).
func parseRemxArgs(arguments, model string) (number, count int, code byte, err error) {
	m := remxArgsRe.FindStringSubmatch(arguments)
	if m == nil {
		return 0, 0, 0, fmt.Errorf("REMX expects <line>,<count>[,<byte or quoted character>]")
	}
	number, err = strconv.Atoi(m[1])
	if err != nil || number < 1 || number > 9999 {
		return 0, 0, 0, fmt.Errorf("REMX line must be within 1..9999")
	}
	count, err = strconv.Atoi(m[2])
	if err != nil || count < 1 || count > maxRemxCount {
		return 0, 0, 0, fmt.Errorf("REMX count must be within 1..%d", maxRemxCount)
	}

	fill := m[3]
	switch {
	case fill == "":
		code = '0'
	case fill[0] == '"' || fill[0] == '\'':
		inner := fill[1 : len(fill)-1]
		if fill[0] == '"' {
			inner = strings.ReplaceAll(inner, `""`, `"`)
		}
		encoded, encErr := EncodeText(inner, true, model)
		if encErr != nil {
			return 0, 0, 0, encErr
		}
		if len(encoded) != 1 {
			return 0, 0, 0, fmt.Errorf("REMX fill must encode exactly one character")
		}
		code = encoded[0]
	default:
		v, convErr := strconv.Atoi(fill)
		if convErr != nil || v > 255 {
			return 0, 0, 0, fmt.Errorf("REMX byte must be within 0..255")
		}
		code = byte(v)
	}
	return number, count, code, nil
}

// remxByteText is the readable text for one Spectrum byte inside a
// REMX REM payload, mirroring parse_remx's own character-rendering
// block (tokenizer_zxspectrum.py:272-284) - whatever this returns
// round-trips through the normal REM-body encoder (EncodeText) back
// to the exact same byte, the same way zx81's own byteText does.
func remxByteText(code byte, model string) string {
	switch {
	case code == 92:
		return `\\`
	case code == 37:
		return `%%`
	case code == 96:
		return "£"
	case code == 127:
		return "©"
	case code >= 32 && code <= 126:
		return string(rune(code))
	case code >= 128 && code <= 164 &&
		!(model == "128" && (code == model128Tokens["SPECTRUM"] || code == model128Tokens["PLAY"])):
		return fmt.Sprintf(`\%02X`, code)
	default:
		return fmt.Sprintf(`\{%02X}`, code)
	}
}

// extractRemxLines removes every standalone `REMX <line>,<count>
// [,<byte or quoted character>]` directive from lines (blanking that
// line in place - a blank line is already a normal no-op), returning
// one remxEntry per directive found, in source order. Mirrors how
// badig_zxspectrum.py's own Lexer/Parser intercept "REMX" (Z_REMX) -
// this port does the same job as plain text, before the Lexer/Parser
// ever run, the same strategy zx81/remx.go uses (ver that file's own
// doc comment for the full reasoning - both dialects end up with the
// identical "absolute line, independent of normal numbering" result,
// regardless of which pipeline stage intercepts the directive).
func extractRemxLines(lines []core.Line, model string) ([]core.Line, []remxEntry, error) {
	var entries []remxEntry
	out := make([]core.Line, len(lines))
	copy(out, lines)

	for i, line := range out {
		trimmed := strings.TrimSpace(line.Text)
		if len(trimmed) < 4 || !strings.EqualFold(trimmed[:4], "remx") {
			continue
		}
		if len(trimmed) > 4 && isRemxIdentChar(trimmed[4]) {
			continue // e.g. "remxfoo" - not the directive, an ordinary word
		}
		rest := strings.TrimSpace(trimmed[4:])
		number, count, code, err := parseRemxArgs(rest, model)
		if err != nil {
			return nil, nil, fmt.Errorf("line %d: %w", line.Number, err)
		}
		entries = append(entries, remxEntry{
			Number:     number,
			Payload:    strings.Repeat(remxByteText(code, model), count),
			SourceLine: line.Number,
		})
		out[i].Text = ""
	}

	for _, line := range out {
		if findMisplacedRemx(line.Text) {
			return nil, nil, fmt.Errorf("line %d: REMX must be alone on a source line", line.Number)
		}
	}

	return out, entries, nil
}

// insertRemxLines splices each remxEntry's own numbered REM text into
// code (the already-numbered Classic listing core.RunWithReports
// produced) at its absolute line number, erroring on a collision with
// a line the normal program already uses - identical to zx81's own
// insertRemxLines (ver that file's doc comment); kept as a separate
// copy rather than a shared helper since remxEntry is a different,
// package-local type in each platform package.
func insertRemxLines(code []string, entries []remxEntry) ([]string, error) {
	if len(entries) == 0 {
		return code, nil
	}

	type numberedLine struct {
		number int
		text   string
	}
	lines := make([]numberedLine, 0, len(code)+len(entries))
	used := map[int]bool{}
	for _, text := range code {
		n, _, _ := strings.Cut(text, " ")
		number, err := strconv.Atoi(n)
		if err != nil {
			return nil, fmt.Errorf("REMX: generated line %q has no leading number", text)
		}
		used[number] = true
		lines = append(lines, numberedLine{number, text})
	}

	for _, entry := range entries {
		if used[entry.Number] {
			return nil, fmt.Errorf("line %d: REMX line %d is already used by the program; choose another line number",
				entry.SourceLine, entry.Number)
		}
		used[entry.Number] = true
		lines = append(lines, numberedLine{entry.Number, fmt.Sprintf("%d REM %s", entry.Number, entry.Payload)})
	}

	sort.Slice(lines, func(i, j int) bool { return lines[i].number < lines[j].number })
	result := make([]string, len(lines))
	for i, l := range lines {
		result[i] = l.text
	}
	return result, nil
}
