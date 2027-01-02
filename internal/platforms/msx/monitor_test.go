package msx

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

// fakeConn is a minimal io.Closer that just remembers whether it was
// closed - Controller.Close's own contract, without a real pipe.
type fakeCloser struct{ closed bool }

func (f *fakeCloser) Close() error { f.closed = true; return nil }

func TestControllerCommandReturnsTheReplyText(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`<openmsx-output><reply result="ok">SDL</reply></openmsx-output>`)
	c := newController(&out, in, nil)

	reply, err := c.Command("set renderer SDL", nil)
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	if reply.Result != "ok" || reply.Text != "SDL" {
		t.Fatalf("reply = %+v, want result=ok text=SDL", reply)
	}
	want := "<command>set renderer SDL</command>\n"
	if out.String() != want {
		t.Fatalf("sent %q, want %q", out.String(), want)
	}
}

func TestControllerCommandEscapesXMLSpecialCharacters(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`<reply result="ok"></reply>`)
	c := newController(&out, in, nil)

	if _, err := c.Command(`debug condition create -condition "A<10 && B>5"`, nil); err != nil {
		t.Fatalf("Command: %v", err)
	}
	if strings.Contains(out.String(), "<10") || strings.Contains(out.String(), "B>5</command>") {
		t.Fatalf("command not escaped: %q", out.String())
	}
	if !strings.Contains(out.String(), "&lt;10") || !strings.Contains(out.String(), "&gt;5") {
		t.Fatalf("expected escaped \"<\"/\">\", got %q", out.String())
	}
}

func TestControllerCommandReturnsErrorOnNokReply(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`<reply result="nok">invalid command name "biep"
</reply>`)
	c := newController(&out, in, nil)

	_, err := c.Command("biep", nil)
	if err == nil {
		t.Fatal("Command: want an error for a nok reply, got nil")
	}
	if !strings.Contains(err.Error(), `invalid command name "biep"`) {
		t.Fatalf("err = %v, want it to contain the nok reply's own text", err)
	}
}

func TestControllerCommandDeliversEventsSeenWhileWaitingForTheReply(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(`<log level="info">booting</log><update type="led" name="power">on</update><reply result="ok"></reply>`)
	c := newController(&out, in, nil)

	var seen []controlEvent
	_, err := c.Command("openmsx_update enable led", func(ev controlEvent) { seen = append(seen, ev) })
	if err != nil {
		t.Fatalf("Command: %v", err)
	}
	if len(seen) != 2 {
		t.Fatalf("seen = %v, want 2 events (log, update) before the reply", seen)
	}
	if seen[0].Kind != "log" || seen[0].Text != "booting" {
		t.Errorf("seen[0] = %+v, want the <log>", seen[0])
	}
	if seen[1].Kind != "update" || seen[1].Type != "led" || seen[1].Text != "on" {
		t.Errorf("seen[1] = %+v, want the <update>", seen[1])
	}
}

func TestControllerWaitForBreakReadsTheErrorCodeAndLineNumber(t *testing.T) {
	var out bytes.Buffer
	// CURLIN ($F41C/$F41D) = 20 (lo=20, hi=0) -> line 20; reg E = 4
	// ("Division by zero").
	in := strings.NewReader(
		`<update type="status" name="cpu">suspended</update>` +
			`<reply result="ok">4</reply>` +
			`<reply result="ok">20</reply>` +
			`<reply result="ok">0</reply>`,
	)
	c := newController(&out, in, nil)

	got, err := c.WaitForBreak(nil)
	if err != nil {
		t.Fatalf("WaitForBreak: %v", err)
	}
	want := LineError{Code: 4, Line: 20}
	if got != want {
		t.Fatalf("WaitForBreak = %+v, want %+v", got, want)
	}
	sent := out.String()
	for _, want := range []string{"reg E", "debug read &#34;memory&#34; 0xf41c", "debug read &#34;memory&#34; 0xf41d"} {
		if !strings.Contains(sent, want) {
			t.Errorf("sent commands %q, missing %q", sent, want)
		}
	}
}

func TestControllerWaitForBreakHandlesAMultiByteLineNumber(t *testing.T) {
	var out bytes.Buffer
	// lo=44 (0x2C), hi=1 -> line 300.
	in := strings.NewReader(
		`<update type="status" name="cpu">suspended</update>` +
			`<reply result="ok">2</reply>` +
			`<reply result="ok">44</reply>` +
			`<reply result="ok">1</reply>`,
	)
	c := newController(&out, in, nil)

	got, err := c.WaitForBreak(nil)
	if err != nil {
		t.Fatalf("WaitForBreak: %v", err)
	}
	if want := (LineError{Code: 2, Line: 300}); got != want {
		t.Fatalf("WaitForBreak = %+v, want %+v", got, want)
	}
}

func TestControllerWaitForBreakIgnoresUnrelatedUpdatesFirst(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(
		`<update type="led" name="power">on</update>` +
			`<update type="status" name="cpu">running</update>` +
			`<update type="status" name="cpu">suspended</update>` +
			`<reply result="ok">0</reply><reply result="ok">0</reply><reply result="ok">0</reply>`,
	)
	c := newController(&out, in, nil)

	var ignored []controlEvent
	if _, err := c.WaitForBreak(func(ev controlEvent) { ignored = append(ignored, ev) }); err != nil {
		t.Fatalf("WaitForBreak: %v", err)
	}
	if len(ignored) != 2 {
		t.Fatalf("ignored = %v, want the led update and the \"running\" status, not \"suspended\"", ignored)
	}
}

func TestControllerWatchCallsOnErrorOnceThenContinuesUntilClosed(t *testing.T) {
	var out bytes.Buffer
	in := strings.NewReader(
		`<reply result="ok"></reply>` + // openmsx_update enable status
			`<reply result="ok"></reply>` + // debug breakpoint create
			`<update type="status" name="cpu">suspended</update>` +
			`<reply result="ok">4</reply><reply result="ok">10</reply><reply result="ok">0</reply>` + // reg E, CURLIN lo/hi
			`<reply result="ok"></reply>`, // debug cont
	)
	c := newController(&out, in, nil)

	var got []LineError
	err := c.Watch(func(le LineError) { got = append(got, le) })
	if err == nil || !errors.Is(err, io.EOF) {
		t.Fatalf("Watch returned %v, want a wrapped io.EOF once the stream ends", err)
	}
	if len(got) != 1 || got[0] != (LineError{Code: 4, Line: 10}) {
		t.Fatalf("onError calls = %v, want exactly one {Code:4 Line:10}", got)
	}
	if !strings.Contains(out.String(), "debug breakpoint create -address 0x406f") {
		t.Errorf("sent commands %q, missing the breakpoint at 406Fh", out.String())
	}
	if !strings.Contains(out.String(), "debug cont") {
		t.Errorf("sent commands %q, missing the resume after the break", out.String())
	}
}

func TestControllerCloseClosesTheUnderlyingCloser(t *testing.T) {
	fc := &fakeCloser{}
	c := newController(&bytes.Buffer{}, strings.NewReader(""), fc)
	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !fc.closed {
		t.Error("Close did not close the underlying closer")
	}
}

func TestParseNumericReplyAcceptsDecimalAndHex(t *testing.T) {
	cases := []struct {
		text string
		want int
	}{
		{"0", 0}, {"255", 255}, {"  42 ", 42}, {"0x1A", 0x1A}, {"0X1a", 0x1A},
	}
	for _, c := range cases {
		got, err := parseNumericReply(c.text)
		if err != nil {
			t.Errorf("parseNumericReply(%q): %v", c.text, err)
			continue
		}
		if got != c.want {
			t.Errorf("parseNumericReply(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

func TestParseNumericReplyRejectsGarbage(t *testing.T) {
	if _, err := parseNumericReply("not a number"); err == nil {
		t.Fatal("parseNumericReply(garbage): want an error, got nil")
	}
}
