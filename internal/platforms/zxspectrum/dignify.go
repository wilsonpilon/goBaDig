package zxspectrum

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// jumpKeywords mirrors the tuple dignify() checks inline
// (dignifier.py:54-55): the keywords whose single numeric operand is
// a line destination to renumber into a {line_N} label. "LINE" is
// handled separately below (only a destination when it follows a
// SAVE statement - "SAVE ... LINE n").
var jumpKeywords = map[string]bool{
	"GO TO": true, "GOTO": true, "GO SUB": true, "GOSUB": true,
	"RUN": true, "RESTORE": true, "LIST": true, "LLIST": true,
}

// Dignify converts a numbered Classic ZX Spectrum listing (as produced
// by CompileFile's own azsPath output, typed by hand, copied from a
// book/magazine, or extracted from a real machine) into a Dignified
// source - ported from dignify() (badig/zxspectrum/dignifier.py:
// 17-99), read in full this session and cross-checked against the
// real tool's own output for every example in examples/zxspectrum
// (dignify_test.go's golden vectors).
//
// Static GO TO/GO SUB/RUN/RESTORE/LIST/LLIST destinations (and SAVE
// ... LINE) become {line_N} labels; a destination between existing
// lines resolves to the next line, matching the ROM. Regularly-spaced
// numbering keeps its original start/step in the generated
// "##BB:arguments" remtag; irregular numbering falls back to 1/1. A
// jump target that can't be reduced to a single decimal-literal line
// number is then rejected UNDER IRREGULAR NUMBERING (it would
// silently point to the wrong destination once the original numbers
// are discarded) but left untouched under regular numbering, since
// the original number there still resolves to the right place.
//
// Reuses the SAME pieces tokenizer.go already has for the forward
// (Classic text -> tokenized bytes) direction, exactly like
// dignifier.py imports straight from tokenizer_zxspectrum.py instead
// of re-implementing any of it: lineRe/splitLines (parsing numbered
// lines), sourceTokens (the shallow word/number/string/raw/symbol/rem
// scan), statements/model128Statements, and Tokenize itself (called
// here only to validate the input, discarding its own bytes - the
// exact role tokenize(source, model=model) plays at the top of the
// Python original).
func Dignify(source string, lowercase bool, model string) (string, error) {
	if _, err := Tokenize(source, model); err != nil {
		return "", err
	}

	type numberedLine struct {
		number int
		body   string
	}
	var lines []numberedLine
	for _, text := range splitLines(source) {
		if strings.TrimSpace(text) == "" {
			continue
		}
		m := lineRe.FindStringSubmatch(text)
		if m == nil {
			// Defensive only - Tokenize above already rejects any
			// non-blank line shaped differently than this, so this
			// branch can't actually be reached from real input.
			return "", tokenizeErrorf("Expected a numbered Sinclair BASIC line")
		}
		number, err := strconv.Atoi(m[1])
		if err != nil {
			return "", tokenizeErrorf("Invalid line number: %s", m[1])
		}
		lines = append(lines, numberedLine{number: number, body: m[2]})
	}

	numbers := make([]int, len(lines))
	for i, l := range lines {
		numbers[i] = l.number
	}
	step := 1
	if len(numbers) > 1 {
		step = numbers[1] - numbers[0]
	}
	regular := true
	for i := 1; i < len(numbers); i++ {
		if numbers[i]-numbers[i-1] != step {
			regular = false
			break
		}
	}
	start := 1
	if regular && len(numbers) > 0 {
		start = numbers[0]
	} else {
		step = 1
	}

	type replacement struct {
		start, end int
		value      string
	}

	labels := map[int]bool{}
	bodies := make([]string, len(lines))
	for li, line := range lines {
		tokens, err := sourceTokens(line.body)
		if err != nil {
			return "", err
		}
		filtered := make([]sourceToken, 0, len(tokens))
		for _, t := range tokens {
			if strings.TrimSpace(t.value) != "" {
				filtered = append(filtered, t)
			}
		}

		var replacements []replacement
		statement := ""
		for index, token := range filtered {
			if token.kind == "rem" {
				prefix := 5
				if len(token.value) >= 3 && strings.EqualFold(token.value[:3], "REM") {
					prefix = 3
				}
				replacements = append(replacements, replacement{token.start, token.end, `\{EA}` + token.value[prefix:]})
				break
			}
			if token.kind == "symbol" && token.value == ":" {
				statement = ""
				continue
			}
			if token.kind != "word" {
				continue
			}
			keyword := strings.ToUpper(strings.Join(strings.Fields(token.value), " "))
			if statement == "" && (statements[keyword] || (model == "128" && model128Statements[keyword])) {
				statement = keyword
			}
			if keyword == "THEN" {
				statement = ""
			}
			if lowercase {
				replacements = append(replacements, replacement{token.start, token.end, strings.ToLower(token.value)})
			}
			if !jumpKeywords[keyword] && !(keyword == "LINE" && statement == "SAVE") {
				continue
			}

			var operands []sourceToken
			for _, item := range filtered[index+1:] {
				if item.kind == "rem" || (item.kind == "symbol" && item.value == ":") {
					break
				}
				operands = append(operands, item)
			}
			if (keyword == "LIST" || keyword == "LLIST") && len(operands) > 0 && operands[0].value == "#" {
				separator := -1
				depth := 0
				for i, item := range operands {
					switch {
					case item.value == "(":
						depth++
					case item.value == ")":
						depth--
					case depth == 0 && (item.value == ";" || item.value == ","):
						separator = i
					}
					if separator != -1 {
						break
					}
				}
				if separator != -1 {
					operands = operands[separator+1:]
				} else {
					operands = nil
				}
			}
			if len(operands) == 0 {
				continue
			}
			if len(operands) != 1 || operands[0].kind != "number" || !isDecimalLiteral(operands[0].value) {
				if !regular {
					return "", tokenizeErrorf("BASIC line %d: dynamic line reference cannot be safely renumbered", line.number)
				}
				continue
			}
			target, _ := strconv.Atoi(operands[0].value)
			destination := sort.SearchInts(numbers, target)
			if destination == len(numbers) {
				return "", tokenizeErrorf("BASIC line %d: destination %d is after the program", line.number, target)
			}
			label := numbers[destination]
			labels[label] = true
			operand := operands[0]
			replacements = append(replacements, replacement{operand.start, operand.end, fmt.Sprintf("{line_%d}", label)})
		}

		sort.Slice(replacements, func(a, b int) bool { return replacements[a].start > replacements[b].start })
		body := line.body
		for _, r := range replacements {
			body = body[:r.start] + r.value + body[r.end:]
		}
		bodies[li] = body
	}

	output := make([]string, 0, len(lines)+1)
	output = append(output, fmt.Sprintf("##BB:arguments=-rh -ls %d -lp %d", start, step))
	for i, line := range lines {
		if labels[line.number] {
			output = append(output, fmt.Sprintf("{line_%d}", line.number))
		}
		output = append(output, bodies[i])
	}
	return strings.Join(output, "\n") + "\n\n", nil
}

// isDecimalLiteral mirrors Python's str.isdecimal(): true only for a
// nonempty string made entirely of ASCII decimal digits - rejecting
// the float/scientific-notation shapes numberRe can also match
// ("10.5", "1e5", ".5"), which dignify() must NOT treat as a safely
// renumberable line destination.
func isDecimalLiteral(s string) bool {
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
