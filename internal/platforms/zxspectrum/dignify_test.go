package zxspectrum

import "testing"

// Golden vectors below are byte-exact captures of the REAL
// zxspectrum.dignifier (badig/zxspectrum/dignifier.py) run against
// every example in examples/zxspectrum this session (Python 3.15,
// confirmed installed on this machine) - not a round-trip against our
// own Go output, which could share a bug with itself. Each pair is
// the real .AZS input (line endings normalized to bare "\n" here -
// splitLines treats "\r\n"/"\n" identically, confirmed by its own
// doc comment, so this doesn't change what's being tested) and the
// real tool's own stdout-saved .DZS, including its exact trailing
// "\n\n" (Dignify's own `+ "\n\n"`, ported from the Python literally).

const helloAZS = `10 REM  FIRST SPECTRUM MILESTONE
20 CLS
30 LET COUNTER=1
40 PRINT "SPECTRUM ";COUNTER
50 LET COUNTER=COUNTER+1
60 IF COUNTER<=3 THEN GO TO 40
70 PRINT "DONE"
80 STOP
`

const helloGolden = `##BB:arguments=-rh -ls 10 -lp 10
\{EA}  FIRST SPECTRUM MILESTONE
cls
let counter=1
{line_40}
print "SPECTRUM ";counter
let counter=counter+1
if counter<=3 then go to {line_40}
print "DONE"
stop

`

const dataAZS = `10 REM  STRINGS ARRAYS DATA AND FUNCTIONS
20 DIM a(3)
30 DATA 2,4,8
40 FOR i=1 TO 3
50 READ a(i)
60 NEXT i
70 LET n$="SPECTRUM"
80 PRINT n$;" ";LEN n$
90 PRINT a(1)+a(2)+a(3)
100 PRINT STR$ ABS(-3)
110 RESTORE
120 READ total
130 PRINT total
140 STOP
`

const dataGolden = `##BB:arguments=-rh -ls 10 -lp 10
\{EA}  STRINGS ARRAYS DATA AND FUNCTIONS
dim a(3)
data 2,4,8
for i=1 to 3
read a(i)
next i
let n$="SPECTRUM"
print n$;" ";len n$
print a(1)+a(2)+a(3)
print str$ abs(-3)
restore
read total
print total
stop

`

const functionsAZS = `10 REM  DIGNIFIED CONVENIENCES
20 CLS
30 LET score=2
40 LET score=score*(1+2)
50 LET score=score+(1)
60 IF score=7 THEN LET score=score+(3)
70 PRINT AT 2,0;"SCORE ";score
80 LET value=score:GO SUB 110:LET answer=result
90 PRINT answer
100 STOP
110 LET result=value*2
120 RETURN
`

const functionsGolden = `##BB:arguments=-rh -ls 10 -lp 10
\{EA}  DIGNIFIED CONVENIENCES
cls
let score=2
let score=score*(1+2)
let score=score+(1)
if score=7 then let score=score+(3)
print at 2,0;"SCORE ";score
let value=score:go sub {line_110}:let answer=result
print answer
stop
{line_110}
let result=value*2
return

`

const streamsAZS = `10 CLS
20 OPEN # 4,"S"
30 PRINT#4;"STREAM 4"
40 CLOSE # 4
50 LET a$="\{00}\{FF}"
60 PRINT "LITERAL BYTES ";CODE a$(1);",";CODE a$(2)
70 \{F5}"RAW PRINT TOKEN"
80 STOP
90 SAVE "STREAMS" LINE 10
100 SAVE "BLOCK" CODE 30000,16
110 VERIFY "BLOCK" CODE 30000,16
120 LOAD "BLOCK" CODE 30000,16
130 LOAD "PICTURE" SCREEN$
140 DIM b(3)
150 SAVE "ARRAY" DATA b()
160 LOAD "ARRAY" DATA b()
170 MERGE "EXTRA"
180 INPUT#0;LINE b$
190 LIST#2;10
200 LPRINT "PRINTER":LLIST
210 COPY
220 STOP
`

const streamsGolden = `##BB:arguments=-rh -ls 10 -lp 10
{line_10}
cls
open # 4,"S"
print#4;"STREAM 4"
close # 4
let a$="\{00}\{FF}"
print "LITERAL BYTES ";code a$(1);",";code a$(2)
\{F5}"RAW PRINT TOKEN"
stop
save "STREAMS" line {line_10}
save "BLOCK" code 30000,16
verify "BLOCK" code 30000,16
load "BLOCK" code 30000,16
load "PICTURE" screen$
dim b(3)
save "ARRAY" data b()
load "ARRAY" data b()
merge "EXTRA"
input#0;line b$
list#2;{line_10}
lprint "PRINTER":llist
copy
stop

`

const nativeAZS = `10 REM  SPECTRUM 1.6: BIN AND CHAINED STATEMENTS
20 CLS
30 LET mask=BIN 00000101:LET mask=mask+(BIN 10):PRINT "BIN ";mask
40 IF mask=7 THEN PRINT "CHAIN OK":PRINT "A:B"
50 OUT 254,BIN 00000001
60 PRINT "PRESS A KEY TO LIST":PAUSE 0
70 LIST 100
80 PRINT "PRESS A KEY TO RUN":PAUSE 0
90 RUN 100
100 PRINT "DONE"
110 STOP
`

const nativeGolden = `##BB:arguments=-rh -ls 10 -lp 10
\{EA}  SPECTRUM 1.6: BIN AND CHAINED STATEMENTS
cls
let mask=bin 00000101:let mask=mask+(bin 10):print "BIN ";mask
if mask=7 then print "CHAIN OK":print "A:B"
out 254,bin 00000001
print "PRESS A KEY TO LIST":pause 0
list {line_100}
print "PRESS A KEY TO RUN":pause 0
run {line_100}
{line_100}
print "DONE"
stop

`

const coloursAZS = `10 REM  SPECTRUM COLOURS AND SUBROUTINE
20 BORDER 1:PAPER 0:INK 7:CLS
30 FOR i=1 TO 3
40 GO SUB 80
50 PRINT i
60 NEXT i
70 STOP
80 BEEP .05,i
90 RETURN
`

const coloursGolden = `##BB:arguments=-rh -ls 10 -lp 10
\{EA}  SPECTRUM COLOURS AND SUBROUTINE
border 1:paper 0:ink 7:cls
for i=1 to 3
go sub {line_80}
print i
next i
stop
{line_80}
beep .05,i
return

`

// graphicsAZS is the one example with genuinely IRREGULAR numbering
// (10..140 step 10, then a lone 1000) - exercises the "-ls 1 -lp 1"
// fallback with no computed jump present (so it still succeeds; a
// computed jump under irregular numbering is covered by
// TestDignifyRejectsAComputedJumpUnderIrregularNumbering below).
const graphicsAZS = `10 CLS
20 BORDER 0:PAPER 0:INK 7
30 PRINT "BLOCKS 128-143"
40 PRINT "\80\81\82\83\84\85\86\87\88\89\8A\8B\8C\8D\8E\8F"
50 FOR i=0 TO 7
60 READ pixel
70 POKE USR "A"+i,pixel
80 NEXT i
90 DATA 60,66,165,129,165,153,66,60
100 PRINT "UDG A"
110 PRINT "%A"
120 PRINT "UDGS A-U"
130 PRINT "%A%B%C%D%E%F%G%H%I%J%K%L%M%N%O%P%Q%R%S%T%U"
140 STOP
1000 REM 00000000000000000000000000000000
`

const graphicsGolden = `##BB:arguments=-rh -ls 1 -lp 1
cls
border 0:paper 0:ink 7
print "BLOCKS 128-143"
print "\80\81\82\83\84\85\86\87\88\89\8A\8B\8C\8D\8E\8F"
for i=0 to 7
read pixel
poke usr "A"+i,pixel
next i
data 60,66,165,129,165,153,66,60
print "UDG A"
print "%A"
print "UDGS A-U"
print "%A%B%C%D%E%F%G%H%I%J%K%L%M%N%O%P%Q%R%S%T%U"
stop
\{EA} 00000000000000000000000000000000

`

// play128AZS requires model="128" (PLAY/SPECTRUM are 128K-only ROM
// tokens) - the one golden vector that isn't run with the default
// "48".
const play128AZS = `10 CLS
20 PRINT "128K SPECTRUM TEST"
30 PLAY "a4","b4","c4"
40 PRINT "DONE"
50 REM  SWITCHES TO 48 BASIC; NOTHING RUNS AFTER THIS
60 SPECTRUM
`

const play128Golden = `##BB:arguments=-rh -ls 10 -lp 10
cls
print "128K SPECTRUM TEST"
play "a4","b4","c4"
print "DONE"
\{EA}  SWITCHES TO 48 BASIC; NOTHING RUNS AFTER THIS
spectrum

`

const fnAZS = `10 CLS
20 DEF FN f(x,a$)=x+LEN a$
30 DEF FN s$(a$)=a$+"!"
40 DEF FN z()=42
50 DEF FN g(x)=FN f(x,"AB")*2
60 LET x=99
70 PRINT "FN NUMERIC ";FN f(3,"AB")
80 PRINT "FN STRING ";FN s$("SPECTRUM")
90 PRINT "FN NO ARGS ";FN z()
100 PRINT "FN NESTED ";FN g(3)
110 PRINT "GLOBAL X ";x
120 STOP
`

const fnGolden = `##BB:arguments=-rh -ls 10 -lp 10
cls
def fn f(x,a$)=x+len a$
def fn s$(a$)=a$+"!"
def fn z()=42
def fn g(x)=fn f(x,"AB")*2
let x=99
print "FN NUMERIC ";fn f(3,"AB")
print "FN STRING ";fn s$("SPECTRUM")
print "FN NO ARGS ";fn z()
print "FN NESTED ";fn g(3)
print "GLOBAL X ";x
stop

`

func TestDignifyMatchesTheRealPythonDignifieR(t *testing.T) {
	cases := []struct {
		name   string
		source string
		model  string
		want   string
	}{
		{"hello", helloAZS, "48", helloGolden},
		{"data", dataAZS, "48", dataGolden},
		{"functions", functionsAZS, "48", functionsGolden},
		{"streams", streamsAZS, "48", streamsGolden},
		{"native", nativeAZS, "48", nativeGolden},
		{"colours", coloursAZS, "48", coloursGolden},
		{"graphics", graphicsAZS, "48", graphicsGolden},
		{"play128", play128AZS, "128", play128Golden},
		{"fn", fnAZS, "48", fnGolden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Dignify(c.source, true, c.model)
			if err != nil {
				t.Fatalf("Dignify() error = %v", err)
			}
			if got != c.want {
				t.Errorf("Dignify() =\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}

// TestDignifyRejectsAComputedJumpUnderIrregularNumbering confirms the
// one case dignifier.py itself raises on: a jump target that isn't a
// single decimal literal (here a variable expression, "a*10") AND the
// numbering is irregular (so the original line number wouldn't be
// preserved - start/step fall back to 1/1 - and the computed target
// would silently resolve to the WRONG line). Verified interactively
// against the real Python this session: the exact same source raises
// "BASIC line 1000: dynamic line reference cannot be safely
// renumbered".
func TestDignifyRejectsAComputedJumpUnderIrregularNumbering(t *testing.T) {
	source := "10 LET a=1\n30 LET b=2\n1000 GOTO a*10\n"
	_, err := Dignify(source, true, "48")
	if err == nil {
		t.Fatal("Dignify() = nil error, want a rejection (irregular numbering + computed jump)")
	}
	want := "BASIC line 1000: dynamic line reference cannot be safely renumbered"
	if err.Error() != want {
		t.Errorf("Dignify() error = %q, want %q", err.Error(), want)
	}
}

// TestDignifyAllowsAComputedJumpUnderRegularNumbering is the other
// side of the same decision: the SAME kind of computed jump target is
// left completely untouched (not an error) when the numbering is
// regular, since the original literal number still resolves to the
// right line once -ls/-lp reproduce the same spacing. Verified
// interactively against the real Python this session (identical
// source, no --sp_model needed): output keeps "goto a*10" unchanged.
func TestDignifyAllowsAComputedJumpUnderRegularNumbering(t *testing.T) {
	source := "10 LET a=1\n30 GOTO a*10\n"
	got, err := Dignify(source, true, "48")
	if err != nil {
		t.Fatalf("Dignify() error = %v", err)
	}
	want := "##BB:arguments=-rh -ls 10 -lp 20\nlet a=1\ngoto a*10\n\n"
	if got != want {
		t.Errorf("Dignify() = %q, want %q", got, want)
	}
}

// TestDignifyRejectsADestinationAfterTheProgram mirrors the real
// Python's own error for a jump past the end of the listing
// ("10 LET a=1\n20 GOTO 999\n" -> "BASIC line 20: destination 999 is
// after the program", confirmed interactively this session).
func TestDignifyRejectsADestinationAfterTheProgram(t *testing.T) {
	source := "10 LET a=1\n20 GOTO 999\n"
	_, err := Dignify(source, true, "48")
	if err == nil {
		t.Fatal("Dignify() = nil error, want a rejection (destination beyond the program)")
	}
	want := "BASIC line 20: destination 999 is after the program"
	if err.Error() != want {
		t.Errorf("Dignify() error = %q, want %q", err.Error(), want)
	}
}

// TestDignifyRejectsInvalidSource confirms Dignify validates through
// Tokenize first (an unrecognized/malformed program never reaches the
// renumbering logic at all) - here, PLAY without ##BB:SP_MODEL=128.
func TestDignifyRejectsInvalidSource(t *testing.T) {
	if _, err := Dignify(play128AZS, true, "48"); err == nil {
		t.Fatal("Dignify() = nil error, want the model-48 Tokenize validation to reject PLAY")
	}
}
