package core

import (
	"errors"
	"fmt"
	"strings"
)

// Severity classifies a Diagnostic. SeverityError is fatal: a hook
// that hits one returns it directly as an `error`, and the pipeline
// stops immediately - replacing the original engine's
// `Infolog.log(1, ...)`, which always printed and then raised
// SystemExit, with its exit code stored as a mutable class attribute
// set per loaded platform module (a real footgun: see OUTLINE.md,
// seção 3.5). Here the exit code is decided exactly once, in main().
type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
	SeverityInfo
)

// Diagnostic is one reported issue, optionally pinned to a Position.
type Diagnostic struct {
	Severity Severity
	Message  string
	Pos      *Position
}

// Error implements the error interface so a fatal Diagnostic can be
// returned directly as a Go error. The rendering mirrors the original
// engine's error format: the message, the offending source line, and
// a "^" pointer under the exact column (helper.py's Infolog.log).
func (d Diagnostic) Error() string {
	if d.Pos == nil {
		return d.Message
	}
	text := strings.TrimRight(d.Pos.Text(), "\r\n")
	pointerCol := d.Pos.Column - d.Pos.Offset - 1
	if pointerCol < 0 {
		pointerCol = 0
	}
	return fmt.Sprintf("%s\n    %s\n    %s^", d.Message, strings.TrimSpace(text), strings.Repeat("-", pointerCol))
}

// Location is where a compile error points: the source file, the
// 1-based line and column in it, and the bare message (no source-line
// excerpt) - what a GUI needs to jump to the problem.
type Location struct {
	File    string
	Line    int
	Column  int
	Message string
}

// ErrorLocation digs the position out of a compile error: err may
// wrap a Diagnostic (the pipeline returns fatal ones as errors, and
// every CompileFile wraps them with context). ok is false for errors
// with no source position (missing file, external tool failure...).
// Line is the line's own number in its file, not its index in the
// listing, so it stays right for a line inside an INCLUDEd file - File
// says which one.
func ErrorLocation(err error) (Location, bool) {
	var diagnostic Diagnostic
	if !errors.As(err, &diagnostic) {
		var pointer *Diagnostic
		if !errors.As(err, &pointer) || pointer == nil {
			return Location{}, false
		}
		diagnostic = *pointer
	}
	pos := diagnostic.Pos
	if pos == nil || pos.Line < 0 || pos.Line >= len(pos.Source) {
		return Location{}, false
	}
	return Location{
		File:    pos.File(),
		Line:    pos.Source[pos.Line].Number,
		Column:  pos.Column,
		Message: diagnostic.Message,
	}, true
}

// DiagnosticSink collects non-fatal diagnostics (warnings/info) as the
// pipeline runs. What happens to them - printed to stderr, shown in a
// TUI dialog, collected for a GUI panel - is a decision for whoever
// consumes the sink, not for this package: keeps internal/core
// independent of any particular interface (CLI/TUI/GUI parity,
// OUTLINE.md seção 6, item 11).
type DiagnosticSink interface {
	Report(Diagnostic)
}
