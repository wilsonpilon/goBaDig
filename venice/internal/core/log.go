package core

import (
	"fmt"
	"io"
	"os"
)

// logBullets mirrors Infolog.bullets (support/helper.py:25-33) - one
// marker per level, index 5 reused for anything higher (the original
// does the same: its own list just repeats "    " past index 5,
// confirming nothing new happens beyond "item" level).
var logBullets = [...]string{
	0: "",
	1: "*** ",
	2: "  * ",
	3: "--- ",
	4: "  - ",
	5: "    ",
}

func bulletFor(level int) string {
	if level < 0 {
		level = 0
	}
	if level >= len(logBullets) {
		level = len(logBullets) - 1
	}
	return logBullets[level]
}

// Logger mirrors Infolog (support/helper.py) - the original engine's
// single level-gated console logger, shared by every progress message
// (badig.py:1942-2039's own "Basic Dignified: ..."/"Lexing."/etc, all
// Info.log(3..5, ...)) and by DECLARE's own 5 non-fatal warnings
// (Info.log(2, ...), ver readDeclares/pipeline.go) - fatal errors
// (level 1) are NOT handled here: those already always return as a Go
// `error` (ver Diagnostic's own doc comment), with no level-gating
// equivalent in this port (ver OUTLINE.md, Bloco 5, Fase 4's own
// notes on why level 0 "silent even on fatal error" isn't replicated).
//
// A nil *Logger is safe to call every method on (same nil-tolerant
// convention as *CompileSettings/*ReportSettings elsewhere) - every
// caller that doesn't care about logging can simply not construct
// one, instead of wrapping each call site in its own nil check.
type Logger struct {
	// Level is Infolog.level (0-5): 0 silences everything this type
	// handles, higher values progressively unlock warnings (2),
	// headers (3), subheaders (4) and items (5).
	Level int
	// Writer defaults to os.Stdout when nil - mirrors the original's
	// own bare print() (Info.log always writes to stdout, never
	// stderr, even for warnings).
	Writer io.Writer
}

// NewLogger returns a ready-to-use Logger at level, writing to
// os.Stdout.
func NewLogger(level int) *Logger {
	return &Logger{Level: level}
}

func (l *Logger) writer() io.Writer {
	if l != nil && l.Writer != nil {
		return l.Writer
	}
	return os.Stdout
}

// Log prints a level 3-5 progress message (badig.py's own
// Info.log(3|4|5, desc) calls, bullet + bare text, no position) -
// mirrors the original's own `self.message.format(bullet=bullet,
// file='', pos='', desc=desc)` for data-less calls, which every
// progress message in dignified() is. A no-op when l is nil or its
// Level is below level.
func (l *Logger) Log(level int, format string, args ...any) {
	if l == nil || l.Level < level {
		return
	}
	fmt.Fprintf(l.writer(), "%s%s\n", bulletFor(level), fmt.Sprintf(format, args...))
}

// Report implements DiagnosticSink - the level 2 (SeverityWarning)
// half of Infolog.log, gated by Level the same way Log is. Mirrors
// `'{bullet}{pos}{desc}'` with `pos = '({lin},{col}): '` (badig.py:
// 55-58) - unlike a fatal Diagnostic's own Error() (ver
// diagnostic.go), a warning never gets the source-line+"^" pointer
// block: that's exclusively the level-1 error path in the original
// (badig.py:38-44), never taken here since SeverityError always
// returns as a Go error instead of reaching a sink. SeverityInfo is
// deliberately not handled - nothing in this port reports it yet.
func (l *Logger) Report(d Diagnostic) {
	if l == nil || d.Severity != SeverityWarning || l.Level < 2 {
		return
	}
	pos := ""
	if d.Pos != nil {
		pos = fmt.Sprintf("(%d,%d): ", d.Pos.Line, d.Pos.Column)
	}
	fmt.Fprintf(l.writer(), "%s%s%s\n", bulletFor(2), pos, d.Message)
}
