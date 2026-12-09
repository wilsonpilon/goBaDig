package msx

import (
	_ "embed"
	"strings"
	"testing"
)

//go:embed testdata/CGK173.amx
var cgk173Amx string

//go:embed testdata/CGK173.bad.golden
var cgk173BadGolden string

// TestDignifyCGK173 compares Dignify's output against the real
// msxbader.py run on the project's one real-world MSX listing
// (examples/msx/CGK173.amx) - the golden vector was captured by
// running the actual Python tool on this machine this session
// ("python -B -m msx.msxbader examples/msx/CGK173.amx out.bad"),
// then normalizing its CRLF (IO's own text-mode write on Windows -
// see the Dignify doc comment) to LF for comparison, since Dignify
// itself always works in plain "\n" (DignifyFile is what adds back
// the CRLF, matching CompileFile's own amxPath writer).
func TestDignifyCGK173(t *testing.T) {
	got, err := Dignify(cgk173Amx)
	if err != nil {
		t.Fatalf("Dignify returned an error: %v", err)
	}
	want := strings.ReplaceAll(cgk173BadGolden, "\r\n", "\n")
	if got != want {
		gotLines := strings.Split(got, "\n")
		wantLines := strings.Split(want, "\n")
		for i := 0; i < len(gotLines) || i < len(wantLines); i++ {
			var g, w string
			if i < len(gotLines) {
				g = gotLines[i]
			}
			if i < len(wantLines) {
				w = wantLines[i]
			}
			if g != w {
				t.Fatalf("mismatch at line %d:\n got: %q\nwant: %q", i+1, g, w)
			}
		}
		t.Fatalf("outputs differ but no single line mismatch found (length?) got=%d want=%d bytes", len(got), len(want))
	}
}

// TestDignifyCases mirrors a battery of single/multi-line probes run
// against the real msxbader.py this session, covering the quirks this
// port needs to reproduce faithfully: the keyword-prefix-of-identifier
// bug (MAXFILES -> "max files", a direct consequence of "key" being
// tried before "var" in the element scanner, same as the real tool),
// number/exponent handling, the DATA/REM literal-capture modes, FOR/
// NEXT colon-unraveling (including nested FOR/NEXT and the "NEXT" has
// no pending text, so it leaves a trailing space" edge case), forced
// spacing around arithmetic operators, labels/self-jump/dangling
// targets, and the rejkwnum keyword-lookahead fix ("10END" must still
// parse line number 10, not "10E").
func TestDignifyCases(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{"keyword-prefix-maxfiles", []string{"10 maxfiles=2"}, "max files=2\n"},
		{"keyword-prefix-totalcost", []string{"10 totalcost=5"}, "to tal cos t=5\n"},
		{"keyword-prefix-forx", []string{"10 forx=5"}, "for x=5\n"},
		{"keyword-prefix-formats", []string{"10 format$=5"}, "for mat$=5\n"},
		{"keyword-prefix-endif", []string{"10 endif=5"}, "end if=5\n"},
		{"keyword-prefix-toz", []string{"10 toz=5"}, "to z=5\n"},
		{"keyword-prefix-printx", []string{"10 printx=5"}, "print x=5\n"},
		{"keyword-prefix-ifx", []string{"10 ifx=5"}, "if x=5\n"},
		{"keyword-prefix-rhs", []string{"10 x=maxfiles"}, "x=max files\n"},
		{"float-exponent-plus", []string{"10 a=1.5e+10"}, "a=1.5e+10\n"},
		{"int-exponent", []string{"10 a=1e10"}, "a=1e10\n"},
		{"float-leading-dot", []string{"10 a=.5"}, "a=.5\n"},
		{"data-with-colon-in-string", []string{`10 data 1,"a:b",3`}, "data 1,\"a:b\",3\n"},
		{"forcetogt-le", []string{"10 if a<=1 then print"}, "if a<=1 then print\n"},
		{"forcetogt-close-minus-open", []string{"10 a=b)-(c"}, "a=b)-(c\n"},
		{"exponent-d", []string{"10 a=1D5"}, "a=1d5\n"},
		{"goto-list-self-and-forward", []string{"10 goto 10,20", "20 print"},
			"goto {@},{l_20}\n\n{l_20}\n\tprint\n"},
		{"on-goto-list", []string{"10 on x goto 10,20,30", "20 print", "30 print"},
			"on x goto {@},{l_20},{l_30}\n\n{l_20}\n\tprint\n\n{l_30}\n\tprint\n"},
		{"colon-not-split-outside-for", []string{"10 a=1:b=2"}, "a=1:b=2\n"},
		{"for-next-single-line", []string{"10 for i=1 to 5:print i:next i"},
			"for i=1 to 5\n:print i\n\n:next i _\n\n"},
		{"if-then-for-split", []string{"10 if a then for i=1 to 5:print i:next i"},
			"if a then _\nfor i=1 to 5\n:print i\n\n:next i _\n\n"},
		{"string-literal-case-kept", []string{`10 a$="hello"`}, "a$=\"hello\"\n"},
		{"rem-keyword", []string{"10 rem this is a comment"}, "rem this is a comment\n"},
		{"rem-quote-shorthand-no-space", []string{"10 'this is a comment"}, "' this is a comment\n"},
		{"print-semicolon-comma", []string{"10 print a;b,c"}, "print a;b,c\n"},
		{"self-jump", []string{"10 goto 10"}, "goto {@}\n"},
		{"dangling-forward-label", []string{"10 print", "20 goto 999"}, "print\ngoto {l_999}\n"},
		{"forced-space-unary-minus", []string{"10 defint a-z"}, "defint a - z\n"},
		{"rem-quote-mid-program", []string{"10 a=1", "20 'comment", "30 print"},
			"a=1\n' comment\nprint\n"},
		{"if-then-goto-shorthand", []string{"10 if a then 20", "20 print"},
			"if a then {l_20}\n\n{l_20}\n\tprint\n"},
		{"if-then-else-no-split-by-default", []string{"10 if a=1 then print 1 else print 2"},
			"if a=1 then print 1 else print 2\n"},
		{"three-colons-no-for", []string{"10 a=1:b=2:c=3"}, "a=1:b=2:c=3\n"},
		{"on-error-goto-zero-dangling", []string{"10 ON ERROR GOTO 0"}, "on error goto {l_0}\n"},
		{"label-at-very-first-line-still-blank-before", []string{"10 print 1", "20 goto 10"},
			"\n{l_10}\n\tprint 1\n\tgoto {l_10}\n"},
		{"data-then-reads-no-split", []string{"10 data 1,2,3", "20 read a:read b:read c"},
			"data 1,2,3\nread a:read b:read c\n"},
		{"data-endsect-skips-quoted-colon", []string{`10 data 1,"x:y",3:read a,b$,c`},
			"data 1,\"x:y\",3:read a,b$,c\n"},
		{"gosub-return", []string{"10 gosub 20:end", "20 print 1:return"},
			"gosub {l_20}:end\n\n{l_20}\n\tprint 1:return\n"},
		{"if-then-else-goto-both-branch", []string{"10 if a=1 then goto 20 else goto 30", "20 print 1", "30 print 2"},
			"if a=1 then goto {l_20} else goto {l_30}\n\n{l_20}\n\tprint 1\n\n{l_30}\n\tprint 2\n"},
		{"nested-for-next-separate-lines-no-indent", []string{"10 for i=1 to 5", "20 for j=1 to 5", "30 next j", "40 next i"},
			"for i=1 to 5\nfor j=1 to 5\nnext j\nnext i\n"},
		{"self-jump-via-then", []string{"10 a=1:if a then 10"}, "a=1:if a then {@}\n"},
		{"next-alone-no-for-trailing-space", []string{"10 next"}, "next \n"},
		{"nested-for-next-one-line", []string{"10 for i=1 to 5:for j=1 to 5:next j:next i"},
			"for i=1 to 5\n:for j=1 to 5\n\n:next j\n\n\n:next i _\n\n"},
		{"for-next-print-after", []string{"10 for i=1 to 5:next:print 1"},
			"for i=1 to 5\n\n:next \n:print 1\n"},
		{"for-stmt-next-stmt", []string{"10 for i=1 to 5:a=1:next:b=2"},
			"for i=1 to 5\n:a=1\n\n:next \n:b=2\n"},
		{"stmt-for-stmt-next-stmt", []string{"10 a=1:for i=1 to 5:b=2:next:c=3"},
			"a=1\n:for i=1 to 5\n:b=2\n\n:next \n:c=3\n"},
		{"next-multi-var-list", []string{"10 for i=1 to 5:for j=1 to 5:next j,i"},
			"for i=1 to 5\n:for j=1 to 5\n\n:next j,i _\n\n"},
		{"next-with-var-then-stmt", []string{"10 for i=1 to 5:next i:print 1"},
			"for i=1 to 5\n\n:next i\n:print 1\n"},
		{"next-with-var-then-then", []string{"10 for i=1 to 5:next i then print 1"},
			"for i=1 to 5\n\n:next i _\nthen print 1\n"},
		{"rejkwnum-keyword-lookahead-wins", []string{"10END"}, "end\n"},
		{"rejkwnum-keyword-lookahead-data", []string{"10DATA 1,2,3"}, "data 1,2,3\n"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Dignify(strings.Join(c.in, "\n"))
			if err != nil {
				t.Fatalf("Dignify(%v) returned error: %v", c.in, err)
			}
			if got != c.want {
				t.Fatalf("Dignify(%v):\n got: %q\nwant: %q", c.in, got, c.want)
			}
		})
	}
}

func TestDignifyErrors(t *testing.T) {
	t.Run("missing-line-number", func(t *testing.T) {
		if _, err := Dignify("print 1"); err == nil {
			t.Fatal("expected an error for a line with no leading number")
		}
	})
	t.Run("line-number-out-of-order", func(t *testing.T) {
		if _, err := Dignify("20 print\n10 print"); err == nil {
			t.Fatal("expected an error for out-of-order line numbers")
		}
	})
	t.Run("line-number-alone-skipped-not-error", func(t *testing.T) {
		got, err := Dignify("10 print\n15\n20 print")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != "print\nprint\n" {
			t.Fatalf("got %q", got)
		}
	})
}
