package core

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoggerLogGatesByLevel(t *testing.T) {
	var buf bytes.Buffer
	l := &Logger{Level: 3, Writer: &buf}

	l.Log(5, "item message")
	if buf.Len() != 0 {
		t.Fatalf("Log(5) with Level=3 wrote %q, want nothing", buf.String())
	}

	l.Log(3, "header %s", "message")
	want := "--- header message\n"
	if buf.String() != want {
		t.Fatalf("Log(3) = %q, want %q", buf.String(), want)
	}
}

func TestLoggerLogIsNilSafe(t *testing.T) {
	var l *Logger
	l.Log(1, "should not panic")
}

func TestLoggerReportOnlyHandlesWarningsAboveLevel2(t *testing.T) {
	var buf bytes.Buffer
	l := &Logger{Level: 2, Writer: &buf}

	l.Report(Diagnostic{Severity: SeverityError, Message: "fatal, never reaches here"})
	if buf.Len() != 0 {
		t.Fatalf("Report(SeverityError) wrote %q, want nothing (fatal errors never reach a sink)", buf.String())
	}

	pos := &Position{Line: 5, Column: 12}
	l.Report(Diagnostic{Severity: SeverityWarning, Message: "declared variable conflict: foo", Pos: pos})
	want := "  * (5,12): declared variable conflict: foo\n"
	if buf.String() != want {
		t.Fatalf("Report(SeverityWarning) = %q, want %q", buf.String(), want)
	}
}

func TestLoggerReportGatedByLevelBelow2(t *testing.T) {
	var buf bytes.Buffer
	l := &Logger{Level: 1, Writer: &buf}
	l.Report(Diagnostic{Severity: SeverityWarning, Message: "should be suppressed"})
	if buf.Len() != 0 {
		t.Fatalf("Report(SeverityWarning) with Level=1 wrote %q, want nothing", buf.String())
	}
}

func TestLoggerReportIsNilSafe(t *testing.T) {
	var l *Logger
	l.Report(Diagnostic{Severity: SeverityWarning, Message: "should not panic"})
}

func TestLoggerDefaultsToStdoutWhenWriterIsNil(t *testing.T) {
	l := NewLogger(5)
	if l.writer() == nil {
		t.Fatal("writer() = nil, want os.Stdout")
	}
}

func TestBulletForClampsAndReusesLevel5PastTheEnd(t *testing.T) {
	if got := bulletFor(5); got != bulletFor(9) {
		t.Fatalf("bulletFor(9) = %q, want same as bulletFor(5) = %q (badig.py's own bullets list repeats past index 5)", bulletFor(9), got)
	}
	if !strings.HasPrefix(bulletFor(0), "") || bulletFor(0) != "" {
		t.Fatalf("bulletFor(0) = %q, want empty string", bulletFor(0))
	}
}
