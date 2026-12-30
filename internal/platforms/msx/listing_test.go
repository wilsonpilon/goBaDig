package msx

import (
	"os"
	"strings"
	"testing"
)

// stripListingDate blanks the "' Date: ..." line: both sides carry
// one, but it is a timestamp, never reproducible byte-for-byte.
func stripListingDate(s string) string {
	lines := strings.Split(s, "\r\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "' Date:") {
			lines[i] = "' Date:"
		}
	}
	return strings.Join(lines, "\r\n")
}

func checkListingAgainstReal(t *testing.T, lines []string, width int, sourceName, testdataFile string) {
	t.Helper()
	got, err := MakeListing(lines, width, sourceName)
	if err != nil {
		t.Fatalf("MakeListing: %v", err)
	}
	want, err := os.ReadFile(testdataFile)
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	gotStripped, wantStripped := stripListingDate(got), stripListingDate(string(want))
	if gotStripped != wantStripped {
		t.Errorf("listing mismatch.\n--- got ---\n%s\n--- want ---\n%s", gotStripped, wantStripped)
	}
}

// TestMakeListingMatchesRealMsxbatokenRun compares Go's MakeListing
// against a REAL msxbatoken.py -el 16 run (badig/msx/msxbatoken/
// msxbatoken.py, run for real this session against the same 4 source
// lines - see testdata/listing-hello-real.lmx) byte-for-byte, except
// the Date line (ver stripListingDate).
func TestMakeListingMatchesRealMsxbatokenRun(t *testing.T) {
	lines := []string{
		`10 PRINT "HELLO WORLD"`,
		`20 FOR I=1 TO 10`,
		`30 PRINT I`,
		`40 NEXT I`,
	}
	checkListingAgainstReal(t, lines, 16, "hello.asc", "testdata/listing-hello-real.lmx")
}

// TestMakeListingMultiRowLineMatchesRealRun is the same comparison,
// this time with a line long enough to force msxbatoken.py's own
// multi-row continuation logic (testdata/listing-big-real.lmx, from a
// real run too) - the hardcoded "+12" first jump and the blanked
// next_addr/curr_line/source columns on every row after the first.
func TestMakeListingMultiRowLineMatchesRealRun(t *testing.T) {
	lines := []string{
		`10 PRINT "THIS IS A VERY LONG LINE OF BASIC CODE TO FORCE MULTIPLE LISTING ROWS FOR SURE YES"`,
		`20 A=1`,
	}
	checkListingAgainstReal(t, lines, 16, "big.asc", "testdata/listing-big-real.lmx")
}
