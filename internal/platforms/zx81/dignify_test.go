package zx81

import "testing"

// Golden vectors below are byte-exact captures of the REAL
// zx81bader.py (badig/zx81/zx81bader.py) run against both examples in
// examples/zx81 this session (Python 3.15, confirmed installed on
// this machine), plus several synthetic cases built this session to
// exercise paths the two real examples don't reach (multiple labels,
// a computed jump, a jump past the end of the program, a "#" comment
// line, a hex byte escape, GOTO's own line referencing itself).

const mcodeOkAZX = `0 REM 0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
10 REM CONVERTED WITH BASIC DIGNIFIED
20 REM HTTPS://GITHUB.COM/FARIQUE1/BASIC-DIGNIFIED
30 CLS
40 PRINT "LOADING MACHINE CODE..."
50 LET H$="3E34D73E30D7C9"
60 LET A=16514
70 FOR I=1 TO LEN H$ STEP 2
80 POKE A,16*(CODE H$(I)-28)+CODE H$(I+1)-28
90 LET A=A+1
100 NEXT I
110 PRINT
120 PRINT "CALLING USR 16514: ";
130 RAND USR 16514
`

const mcodeOkGolden = `rem 0000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000
rem CONVERTED WITH BASIC DIGNIFIED
rem HTTPS://GITHUB.COM/FARIQUE1/BASIC-DIGNIFIED
cls
print "LOADING MACHINE CODE..."
let h$="3E34D73E30D7C9"
let a=16514
for i=1 to len h$ step 2
poke a,16*(code h$(i)-28)+code h$(i+1)-28
let a=a+1
next i
print
print "CALLING USR 16514: ";
rand usr 16514
`

const zx81IntroAZX = `10 REM CONVERTED WITH BASIC DIGNIFIED
20 REM HTTPS://GITHUB.COM/FARIQUE1/BASIC-DIGNIFIED
30 CLS
40 FOR C=2 TO 29
50 PRINT AT 1,C;"\::"
60 PRINT AT 20,C;"\::"
70 NEXT C
80 FOR R=2 TO 19
90 PRINT AT R,1;"\::"
100 PRINT AT R,30;"\::"
110 NEXT R
120 PRINT AT 1,1;"\##"
130 PRINT AT 1,30;"\##"
140 PRINT AT 20,1;"\##"
150 PRINT AT 20,30;"\##"
160 PRINT AT 3,10;"\~~ ZX-81 \~~"
170 PRINT AT 5,6;"BASIC DIGNIFIED SUITE"
180 PRINT AT 9,8;"AUTHOR: FARIQUE"
190 PRINT AT 12,6;"ZX-81 MODULE: BARNEY"
200 PRINT AT 16,3;"COPYLEFT: Cybernostra, Inc."
210 PRINT AT 18,12;"2026"
220 PRINT AT 19,9;"PRESS ANY KEY"
230 IF INKEY$="" THEN GOTO 230
240 STOP
`

const zx81IntroGolden = `rem CONVERTED WITH BASIC DIGNIFIED
rem HTTPS://GITHUB.COM/FARIQUE1/BASIC-DIGNIFIED
cls
for c=2 to 29
[?](1,c) "\::"
[?](20,c) "\::"
next c
for r=2 to 19
[?](r,1) "\::"
[?](r,30) "\::"
next r
[?](1,1) "\##"
[?](1,30) "\##"
[?](20,1) "\##"
[?](20,30) "\##"
[?](3,10) "\~~ ZX-81 \~~"
[?](5,6) "BASIC DIGNIFIED SUITE"
[?](9,8) "AUTHOR: FARIQUE"
[?](12,6) "ZX-81 MODULE: BARNEY"
[?](16,3) "COPYLEFT: Cybernostra, Inc."
[?](18,12) "2026"
[?](19,9) "PRESS ANY KEY"
if inkey$="" then goto {@}
stop
`

const labelsAZX = `10 LET s=0
20 LET s=s+1
30 IF s<5 THEN GOTO 20
40 GOSUB 60
50 STOP
60 PRINT s
70 RETURN
`

const labelsGolden = "let s=0\n" +
	"\n" +
	"{l_20}\n" +
	"\tlet s=s+1\n" +
	"\tif s<5 then goto {l_20}\n" +
	"\tgosub {l_60}\n" +
	"\tstop\n" +
	"\n" +
	"{l_60}\n" +
	"\tprint s\n" +
	"\treturn\n"

const edgeAZX = `#this is a note
10 LET a=1
20 LET b=3.14
30 GO TO a*10
40 GOTO 999
50 LET c$="\{d8}\{D8}"
60 LIST 10
70 LLIST
`

const edgeGolden = "##this is a note\n" +
	"\n" +
	"{l_10}\n" +
	"\tlet a=1\n" +
	"\tlet b=3.14\n" +
	"\tgoto a*10\n" +
	"\tgoto {l_999}\n" +
	"\tlet c$=\"\\{d8}\\{D8}\"\n" +
	"\tlist {l_10}\n" +
	"\tllist\n"

func TestDignifyMatchesTheRealPythonZx81Bader(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"mcode-ok", mcodeOkAZX, mcodeOkGolden},
		{"zx81-intro", zx81IntroAZX, zx81IntroGolden},
		{"labels (multiple labels, indent/blank-line formatting)", labelsAZX, labelsGolden},
		{"edge (comment line, computed jump, dangling label, hex escape, decimal)", edgeAZX, edgeGolden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Dignify(c.source)
			if err != nil {
				t.Fatalf("Dignify() error = %v", err)
			}
			if got != c.want {
				t.Errorf("Dignify() =\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}

// TestDignifyRejectsOutOfOrderLineNumbers mirrors zx81bader.py's own
// fatal "Line_number_out_of_order" (confirmed against the real tool
// this session): a line number that doesn't strictly increase (equal
// included) stops the conversion.
func TestDignifyRejectsOutOfOrderLineNumbers(t *testing.T) {
	_, err := Dignify("20 PRINT 1\n10 PRINT 2\n")
	if err == nil {
		t.Fatal("Dignify() = nil error, want a rejection (out-of-order line number)")
	}
}

// TestDignifyRejectsAMissingLineNumber mirrors zx81bader.py's own
// fatal "No_line_number_(after)".
func TestDignifyRejectsAMissingLineNumber(t *testing.T) {
	_, err := Dignify("PRINT 1\n")
	if err == nil {
		t.Fatal("Dignify() = nil error, want a rejection (missing line number)")
	}
}
