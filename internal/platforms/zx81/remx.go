package zx81

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// remxEntry is one `remx <line>,<count>[,<byte>]` directive, extracted
// from the Dignified source before it ever reaches the Lexer/Parser -
// mirrors the (number, text) pairs preprocess()/postprocess() pass
// around the rest of the pipeline in badig_zx81.py.
type remxEntry struct {
	Number     int
	Payload    string
	SourceLine int
}

// bareRemxRe finds a case-insensitive "remx" word anywhere in a line,
// boundary-checked on both sides below - used only to catch a
// misplaced `remx` (not alone on its own source line) with a clear
// error instead of letting it silently reach the Lexer as an ordinary
// identifier (what it did before this file existed: `remx 0,256,"0"`
// was misread as a long-variable-name assignment and mangled into
// garbage like `let z0,256,"0"` - found testing examples/zx81/
// mcode-ok.dzx for real against the v2.3.0 build).
var bareRemxRe = regexp.MustCompile(`(?i)remx`)

func isRemxIdentChar(b byte) bool {
	return isAlpha(b) || isDigit(b) || b == '_' || b == '$'
}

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

// byteText is the readable text for one ZX81 character code inside a
// remx REM payload - mirrors _byte_text in badig_zx81.py: a digit/
// letter code renders as that literal character (so the normal REM
// text encoder, tokenizer.go's own characterCode, re-derives the same
// code from it), anything else falls back to a raw `\{XX}` byte
// escape (zx81's own Dignified-level "inject one byte verbatim"
// syntax, already supported anywhere a REM can appear).
func byteText(code byte) string {
	switch {
	case code >= 28 && code <= 37:
		return string(rune(code + 20))
	case code >= 38 && code <= 63:
		return strings.ToUpper(string(rune(code + 59)))
	default:
		return fmt.Sprintf(`\{%02X}`, code)
	}
}

// extractRemxLines removes every standalone `remx <line>,<count>
// [,<byte>]` directive from lines (blanking that line in place - a
// blank line is already a normal no-op, docs/BASIC_DIGNIFIED.md,
// seção 2), returning one remxEntry per directive found, in source
// order. Mirrors preprocess() in badig_zx81.py, reusing parseRemx
// (tokenizer.go) - the very same argument grammar the classic-ASCII
// `remx` prefix already uses, since badig_zx81.py's own parse_remx is
// shared by both preprocess() and the tokenizer.
func extractRemxLines(lines []core.Line) ([]core.Line, []remxEntry, error) {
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
		number, count, code, err := parseRemx(rest, line.Number)
		if err != nil {
			return nil, nil, err
		}
		entries = append(entries, remxEntry{
			Number:     number,
			Payload:    strings.Repeat(byteText(code), count),
			SourceLine: line.Number,
		})
		out[i].Text = ""
	}

	for _, line := range out {
		if findMisplacedRemx(line.Text) {
			return nil, nil, &TokenizeError{Line: line.Number, Message: "remx must be alone on a source line"}
		}
	}

	return out, entries, nil
}

// insertRemxLines splices each remxEntry's own numbered REM text into
// code (the already-numbered Classic listing core.RunWithReports
// produced) at its absolute line number, erroring on a collision with
// a line the normal program already uses - mirrors postprocess() in
// badig_zx81.py.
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
			return nil, fmt.Errorf("remx: generated line %q has no leading number", text)
		}
		used[number] = true
		lines = append(lines, numberedLine{number, text})
	}

	for _, entry := range entries {
		if used[entry.Number] {
			return nil, &TokenizeError{Line: entry.SourceLine, Message: fmt.Sprintf(
				"remx line %d is already used by the program; choose another line number", entry.Number)}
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
