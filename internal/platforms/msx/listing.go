package msx

import (
	"fmt"
	"strings"
	"time"
)

// MakeListing builds the text of a tokenizer .lmx listing file
// (TK_LIST remtag, core.CompileSettings.ListWidth) - a byte-level dump
// of the tokenized program next to each source line, ported from
// msxbatoken.py's own IO.save_list/Tokenizer.make_list_line/tok
// (read in full this session).
//
// width is the number of program bytes shown per listing row
// (msxbatoken.py's own `-el`/`stg.list`); 0 or negative is clamped to
// Python's own `min(abs(width), 32)`, and a zero result (width not
// given at all) falls back to 16, Python's own default. sourceName is
// the original .dmx/.amx base filename, shown in the listing's own
// header comment.
//
// lines are tokenizeLines' own input (already-numbered Classic
// source) - MakeListing tokenizes them itself, so callers that also
// need the binary (compile.go) call Tokenize separately; the two runs
// always agree, since both are pure functions of the same lines.
func MakeListing(lines []string, width int, sourceName string) (string, error) {
	if width < 0 {
		width = -width
	}
	switch {
	case width > 32:
		width = 32
	case width == 0:
		width = 16
	}
	widthLine := width*3 + 7

	_, tokenLines, err := tokenizeLines(lines)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString("' -------------------------------------\n")
	fmt.Fprintf(&b, "' MSX Basic Tokenizer: \"%s\"\n", sourceName)
	fmt.Fprintf(&b, "' Date: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	b.WriteString("' -------------------------------------\n\n")
	fmt.Fprintf(&b, "%04x: ff%sstart\n", base-1, strings.Repeat(" ", widthLine+8))

	finalAddress := base
	for _, tl := range tokenLines {
		for _, row := range listingRows(tl.address, tl.record, tl.source, width, widthLine) {
			b.WriteString(row)
			b.WriteByte('\n')
		}
		finalAddress = tl.address + len(tl.record)
	}

	fmt.Fprintf(&b, "%04x: 0000%send\n", finalAddress, strings.Repeat(" ", widthLine+6))
	b.WriteString("\n' -------------------------------------\n' Statistics\n' -------------------------------------\n\n")
	fmt.Fprintf(&b, "lines %d\n", len(lines))
	fmt.Fprintf(&b, "start &h%04x | %d\n", base-1, base-1)
	fmt.Fprintf(&b, "end   &h%04x | %d\n", finalAddress+1, finalAddress+1)
	fmt.Fprintf(&b, "size  &h%04x | %d\n", finalAddress-base+3, finalAddress-base+3)

	return strings.ReplaceAll(b.String(), "\n", "\r\n"), nil
}

// listingRows is make_list_line ported: one source line's own record
// (address, record, source) becomes 1+ listing rows of width bytes
// each. Only the first row of a line carries its line-pointer,
// line-number and source text; every row after the first blanks all
// three (matching msxbatoken.py's own next_addr/curr_line/line_base
// reset to '', '', '' after the first chunk). addr starts at baseAddr
// and, for rows after the first, advances by a hardcoded 12 - not a
// real address delta, just msxbatoken.py's own quirk, faithfully
// reproduced since this listing exists to match its real output.
func listingRows(baseAddr int, record []byte, source string, width, widthLine int) []string {
	nextAddr := fmt.Sprintf("%02x%02x", record[0], record[1])
	curLine := fmt.Sprintf("%02x%02x", record[2], record[3])
	programBytes := record[4:]

	var rows []string
	addr := baseAddr
	addrInc := 12
	showNext, showCur, showSrc := nextAddr, curLine, source
	for i := 0; i < len(programBytes); i += width {
		end := min(i+width, len(programBytes))
		chunk := programBytes[i:end]

		var hexParts []string
		for _, bb := range chunk {
			hexParts = append(hexParts, fmt.Sprintf("%02x", bb))
		}
		byteDump := strings.Join(hexParts, " ")
		pad := max(widthLine-len(byteDump), 0)

		rows = append(rows, fmt.Sprintf("%04x: %s %s %s%s%s",
			addr, showNext, showCur, byteDump, strings.Repeat(" ", pad), strings.TrimRight(showSrc, " \t\r\n")))

		showNext, showCur, showSrc = "        ", "", ""
		addr += addrInc
		addrInc = len(chunk)
	}
	return rows
}
