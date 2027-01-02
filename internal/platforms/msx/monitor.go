package msx

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// This file is the platform-neutral half of EM_MONITOR ("monitore o
// erro de execucao em tempo real", OUTLINE.md, Bloco FREE): the wire
// protocol openMSX's own "-control pipe"/"-control stdio" external
// control channel speaks (confirmed reading openMSX's own source,
// github.com/openMSX/openMSX, src/events/CliConnection.cc, and its
// manual, openmsx.org/manual/openmsx-control.html) and the breakpoint
// logic that turns a raw "CPU suspended" event into a BASIC line
// number. None of it touches a real process or a Windows named pipe -
// that part (StartMonitor) lives in monitor_windows.go, guarded by a
// build tag, precisely so everything here can be unit-tested against
// a plain io.Reader/io.Writer (ver monitor_test.go), without ever
// needing a real openMSX running.

// controlEvent is one parsed element off the control channel: a
// <reply> (one per <command> sent, in order), an <update> (a
// subscribed event, ver EnableEvents) or a <log> (console message).
type controlEvent struct {
	Kind   string // "reply", "update" or "log"
	Result string // <reply result="ok|nok">
	Type   string // <update type="...">
	Name   string // <update name="...">
	Text   string // the element's own text content
}

// controlDecoder turns the control channel's raw byte stream - an
// unending sequence of <reply>/<update>/<log> elements, nested inside
// an <openmsx-output> openMSX opens and never closes - into one
// controlEvent at a time.
type controlDecoder struct {
	dec *xml.Decoder
}

func newControlDecoder(r io.Reader) *controlDecoder {
	return &controlDecoder{dec: xml.NewDecoder(r)}
}

// Next blocks until the next <reply>/<update>/<log> is fully read, or
// returns an error (commonly a wrapped io.EOF once openMSX's end of
// the connection closes, e.g. the process exited).
func (d *controlDecoder) Next() (controlEvent, error) {
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return controlEvent{}, err
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "reply":
			var e struct {
				Result string `xml:"result,attr"`
				Text   string `xml:",chardata"`
			}
			if err := d.dec.DecodeElement(&e, &start); err != nil {
				return controlEvent{}, fmt.Errorf("msx monitor: decode <reply>: %w", err)
			}
			return controlEvent{Kind: "reply", Result: e.Result, Text: e.Text}, nil
		case "update":
			var e struct {
				Type string `xml:"type,attr"`
				Name string `xml:"name,attr"`
				Text string `xml:",chardata"`
			}
			if err := d.dec.DecodeElement(&e, &start); err != nil {
				return controlEvent{}, fmt.Errorf("msx monitor: decode <update>: %w", err)
			}
			return controlEvent{Kind: "update", Type: e.Type, Name: e.Name, Text: e.Text}, nil
		case "log":
			var e struct {
				Text string `xml:",chardata"`
			}
			if err := d.dec.DecodeElement(&e, &start); err != nil {
				return controlEvent{}, fmt.Errorf("msx monitor: decode <log>: %w", err)
			}
			return controlEvent{Kind: "log", Text: e.Text}, nil
		default:
			// "openmsx-output" (openMSX's own opening tag, never
			// closed) or anything else not documented yet - skip it,
			// the flat Token() stream does not need it balanced.
			continue
		}
	}
}

// Controller drives one already-connected openMSX control channel:
// out is where "<command>...</command>" lines are written, in (via
// controlDecoder) is where <reply>/<update>/<log> come back. It knows
// nothing about how that connection was made (a Windows named pipe, a
// Unix stdio pipe, or a test's own in-memory io.Pipe) - ver
// StartMonitor for the one real, platform-specific way to build one.
type Controller struct {
	out    io.Writer
	dec    *controlDecoder
	closer io.Closer
	// stderr, when set by StartMonitor, is where openMSX's own stderr
	// was captured to - diagnostic only (ver Stderr), nil on a fake
	// Controller built directly for a test.
	stderr *bytes.Buffer
}

func newController(out io.Writer, in io.Reader, closer io.Closer) *Controller {
	return &Controller{out: out, dec: newControlDecoder(in), closer: closer}
}

// Command sends one command and returns its <reply>. Any <update>/
// <log> seen while waiting for that reply is handed to onEvent first
// (nil is fine, they are just dropped) - commands are always answered
// in order, but an event can arrive interleaved before its reply, so
// a caller watching for something asynchronous (ver WaitForBreak)
// never misses one just because a housekeeping command was also in
// flight. A "nok" reply becomes a Go error, its own text as the
// message.
func (c *Controller) Command(cmd string, onEvent func(controlEvent)) (controlEvent, error) {
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(cmd)); err != nil {
		return controlEvent{}, fmt.Errorf("msx monitor: escape command %q: %w", cmd, err)
	}
	if _, err := io.WriteString(c.out, "<command>"+escaped.String()+"</command>\n"); err != nil {
		return controlEvent{}, fmt.Errorf("msx monitor: send %q: %w", cmd, err)
	}
	for {
		ev, err := c.dec.Next()
		if err != nil {
			return controlEvent{}, fmt.Errorf("msx monitor: waiting for the reply to %q: %w", cmd, err)
		}
		if ev.Kind == "reply" {
			if ev.Result == "nok" {
				return ev, fmt.Errorf("msx monitor: %s: %s", cmd, strings.TrimSpace(ev.Text))
			}
			return ev, nil
		}
		if onEvent != nil {
			onEvent(ev)
		}
	}
}

// EnableEvents turns on the one update class the monitor depends on:
// "status", whose "cpu" name reports "suspended"/"running" - exactly
// the CPU-break notification a breakpoint triggers (ver
// openmsx.org/manual/openmsx-control.html).
func (c *Controller) EnableEvents() error {
	_, err := c.Command("openmsx_update enable status", nil)
	return err
}

// errorBreakpointAddress (406FH) is the MSX BASIC interpreter's own
// universal runtime-error chokepoint, confirmed verbatim against "The
// MSX Red Book", chapter 5 ("ROM BASIC Interpreter"): every one of its
// nine error generators (4055H Syntax error, 4058H Division by zero,
// 4067H Overflow error, 406DH Type mismatch, and the rest of that same
// group) loads the error code into register E and falls through to
// this one address - a single breakpoint here catches any BASIC
// runtime error, not just one kind. Different mechanism than the
// ZX81/ZX Spectrum ZRCP design (a fixed Z80 `RST 08h` vector, ver
// OUTLINE.md seção 5.3/ZRCP) - the MSX ROM has no such hook, this
// address is BASIC-interpreter-specific, not a CPU-level trap.
const errorBreakpointAddress = 0x406f

// curlinAddress (F41CH, 2 bytes little-endian) is CURLIN (MSX2
// Technical Handbook, Appendix 4 "Work Area Listing"): the BASIC line
// number currently executing. Read instead of ERRLIN (F6B3H, "line
// number where an error occurred") because ERRLIN is only updated by
// the interpreter error handler itself, a few instructions AFTER
// 406FH's entry point - at the instant the breakpoint fires it would
// still hold the PREVIOUS error's line, if any. CURLIN, by contrast,
// is kept current by the interpreter's own run loop throughout
// execution, so it is already correct the moment the breakpoint
// fires.
const curlinAddress = 0xf41c

// SetErrorBreakpoint arms errorBreakpointAddress. Safe to call more
// than once per session only if each prior breakpoint was removed
// first - openMSX does not deduplicate identical breakpoints.
func (c *Controller) SetErrorBreakpoint() error {
	_, err := c.Command(fmt.Sprintf("debug breakpoint create -address 0x%x", errorBreakpointAddress), nil)
	return err
}

// LineError is one BASIC runtime error caught at errorBreakpointAddress.
// Line is the CLASSIC (already-numbered) BASIC line - mapping it back
// to the original Dignified source line (ver internal/core's own
// LineCorrespondence, used by LINE_REPORT) is a separate step this
// type does not do itself. Code is the raw MSX BASIC error code
// (register E at the break - ver docs/BASIC_DIGNIFIED.md or the MSX
// BASIC manual for the full table: 4 is "Division by zero", 2 is
// "Syntax error", and so on).
type LineError struct {
	Code int
	Line int
}

// WaitForBreak blocks until the CPU actually suspends - normally the
// breakpoint SetErrorBreakpoint armed firing, but ANY break does (a
// user pausing the emulator manually would look identical over this
// channel) - then reads back the error code and BASIC line number.
// onEvent sees every other <update>/<log> seen while waiting (nil is
// fine).
func (c *Controller) WaitForBreak(onEvent func(controlEvent)) (LineError, error) {
	for {
		ev, err := c.dec.Next()
		if err != nil {
			return LineError{}, fmt.Errorf("msx monitor: waiting for a break: %w", err)
		}
		if ev.Kind == "update" && ev.Type == "status" && ev.Name == "cpu" && strings.TrimSpace(ev.Text) == "suspended" {
			break
		}
		if onEvent != nil {
			onEvent(ev)
		}
	}

	regE, err := c.Command("reg E", nil)
	if err != nil {
		return LineError{}, err
	}
	code, err := parseNumericReply(regE.Text)
	if err != nil {
		return LineError{}, fmt.Errorf("msx monitor: reg E: %w", err)
	}

	lo, err := c.readByte(curlinAddress)
	if err != nil {
		return LineError{}, err
	}
	hi, err := c.readByte(curlinAddress + 1)
	if err != nil {
		return LineError{}, err
	}
	return LineError{Code: code, Line: lo + hi*256}, nil
}

func (c *Controller) readByte(addr int) (int, error) {
	reply, err := c.Command(fmt.Sprintf(`debug read "memory" 0x%x`, addr), nil)
	if err != nil {
		return 0, err
	}
	return parseNumericReply(reply.Text)
}

// Continue resumes execution after a break.
func (c *Controller) Continue() error {
	_, err := c.Command("debug cont", nil)
	return err
}

// Stderr returns everything openMSX's own process has written to its
// standard error stream so far - diagnostic only (ver StartMonitor),
// since nothing about the control protocol itself flows over it.
// Empty if nothing was captured (no real process, or nothing written
// yet).
func (c *Controller) Stderr() string {
	if c.stderr == nil {
		return ""
	}
	return c.stderr.String()
}

// Close ends the connection (and, via StartMonitor, the process it is
// attached to).
func (c *Controller) Close() error {
	if c.closer == nil {
		return nil
	}
	return c.closer.Close()
}

// Watch arms the error breakpoint and loops WaitForBreak -> onError ->
// Continue until the control channel itself errors out (typically
// because openMSX exited, wrapping io.EOF) - meant to run in its own
// goroutine for the life of the emulator process (ver
// RunInEmulatorWithMonitor), since it blocks until then.
func (c *Controller) Watch(onError func(LineError)) error {
	if err := c.EnableEvents(); err != nil {
		return err
	}
	if err := c.SetErrorBreakpoint(); err != nil {
		return err
	}
	for {
		lineErr, err := c.WaitForBreak(nil)
		if err != nil {
			return err
		}
		onError(lineErr)
		if err := c.Continue(); err != nil {
			return err
		}
	}
}

// parseNumericReply parses a console-command reply that is a single
// number - openMSX's own Tcl console returns plain decimal by default
// (no fixed rule for when it would use a 0x-prefixed form is
// documented, so both are accepted defensively; ver OUTLINE.md, Bloco
// FREE/EM_MONITOR, "ainda em aberto").
func parseNumericReply(text string) (int, error) {
	text = strings.TrimSpace(text)
	if v, err := strconv.Atoi(text); err == nil {
		return v, nil
	}
	for _, prefix := range []string{"0x", "0X"} {
		if hex, ok := strings.CutPrefix(text, prefix); ok {
			if v, err := strconv.ParseInt(hex, 16, 32); err == nil {
				return int(v), nil
			}
		}
	}
	return 0, fmt.Errorf("msx monitor: unexpected numeric reply %q", text)
}
