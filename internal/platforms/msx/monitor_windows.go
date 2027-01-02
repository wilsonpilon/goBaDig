//go:build windows

package msx

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	winio "github.com/Microsoft/go-winio"
)

// StartMonitor launches openMSX against media (the same args
// openMSXArgs already builds for opts) with its external-control
// channel enabled over a Windows named pipe - openmsx.org/manual/
// openmsx-control.html's "-control pipe:<name>". Confirmed reading
// openMSX's own source (github.com/openMSX/openMSX, src/events/
// CliConnection.cc, src/CommandLineParser.cc): the manual does not
// say who creates that pipe, but the source does - openMSX CONNECTS
// to it as a CLIENT (`CreateFileA(pipeName, ..., OPEN_EXISTING, ...)`,
// PipeConnection's own constructor), so the CALLER (this function)
// must create and start listening on it BEFORE the process exists.
// Replies/events, on the other hand, come back over the process's own
// regular stdout (PipeConnection::output writes to std::cout, not to
// the pipe) - captured the ordinary way, cmd.StdoutPipe(), no special
// API needed for that direction.
//
// The returned *exec.Cmd is the caller's to Wait() on or Kill() - the
// Controller's own Close() only closes the control connection itself,
// mirroring RunInEmulator's own "does not wait for the emulator to
// exit" contract elsewhere in this package.
func StartMonitor(media string, opts EmulatorOptions) (*Controller, *exec.Cmd, error) {
	pipeName := fmt.Sprintf("gobadig-em-%d", os.Getpid())
	l, err := winio.ListenPipe(`\\.\pipe\`+pipeName, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("msx monitor: create control pipe: %w", err)
	}

	args := append(openMSXArgs(media, opts), "-control", "pipe:"+pipeName)
	cmd := exec.Command("openmsx", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		l.Close()
		return nil, nil, fmt.Errorf("msx monitor: stdout pipe: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		l.Close()
		return nil, nil, fmt.Errorf("msx monitor: start openmsx: %w", err)
	}

	type acceptResult struct {
		conn net.Conn
		err  error
	}
	acceptCh := make(chan acceptResult, 1)
	go func() {
		conn, err := l.Accept()
		acceptCh <- acceptResult{conn, err}
	}()

	var conn net.Conn
	select {
	case r := <-acceptCh:
		l.Close()
		if r.err != nil {
			_ = cmd.Process.Kill()
			return nil, nil, fmt.Errorf("msx monitor: openmsx never connected to the control pipe: %w", r.err)
		}
		conn = r.conn
	case <-time.After(10 * time.Second):
		l.Close()
		_ = cmd.Process.Kill()
		return nil, nil, fmt.Errorf("msx monitor: timed out waiting for openmsx to connect to the control pipe")
	}

	controller := newController(conn, bufio.NewReader(stdout), conn)
	controller.stderr = &stderr
	return controller, cmd, nil
}

// RunInEmulatorWithMonitor is RunInEmulatorWith plus EM_MONITOR:
// opens openMSX exactly the same way, but over the control channel
// instead of a plain "-diska" launch, and watches for a BASIC runtime
// error in the background (ver Controller.Watch) for as long as the
// process runs. onError is called once per error caught - Line is
// still the CLASSIC BASIC line number, not yet mapped back to the
// original Dignified source line (that mapping is a separate step,
// ver internal/core's LineCorrespondence/LINE_REPORT - not wired up
// here yet). Like RunInEmulator, this does not wait for the emulator
// to exit; the watch loop itself runs in its own goroutine and simply
// stops (silently - the caller decides whether that is worth
// reporting) once the control channel closes.
func RunInEmulatorWithMonitor(media string, opts EmulatorOptions, onError func(LineError)) (*exec.Cmd, error) {
	controller, cmd, err := StartMonitor(media, opts)
	if err != nil {
		return nil, err
	}
	go func() {
		_ = controller.Watch(onError)
	}()
	return cmd, nil
}
