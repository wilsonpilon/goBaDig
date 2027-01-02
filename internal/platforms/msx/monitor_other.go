//go:build !windows

package msx

import (
	"fmt"
	"os/exec"
)

// RunInEmulatorWithMonitor is not ported outside Windows yet: openMSX's
// own external-control protocol only has a named-pipe mode on Windows
// (ver monitor_windows.go) - the Unix/Mac equivalent would be
// "-control stdio", not yet wired up here. This stub exists only so
// the rest of the codebase (internal/dialect) keeps compiling on every
// GOOS (ver docs/BACKLOG.md, "Build Linux/macOS publicado").
func RunInEmulatorWithMonitor(media string, opts EmulatorOptions, onError func(LineError)) (*exec.Cmd, error) {
	return nil, fmt.Errorf("msx monitor: EM_MONITOR real-time monitoring is only implemented on Windows so far")
}
