// Command emmonitorstdio is a throwaway diagnostic (EM_MONITOR live
// validation, OUTLINE.md Bloco FREE) - NOT part of the shipped
// product. Tests "-control stdio" instead of "-control pipe:<name>":
// no named pipe at all, commands go out over the process's own stdin,
// replies come back over its own stdout - the simpler, more standard,
// cross-platform form of openMSX's external control channel, to see
// whether it captures cleanly where "-control pipe" mysteriously did
// not (ver emmonitorraw's findings: replies never reached the piped
// OR the file-redirected stdout, yet showed up raw on the terminal -
// something before the reply ever reaches the process's own STDOUT
// handle, so -control pipe's extra named-pipe indirection is probably
// not the cause).
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: emmonitorstdio <disk.dsk>")
		os.Exit(1)
	}
	diskPath := os.Args[1]

	cmd := exec.Command("openmsx", "-diska", diskPath, "-control", "stdio", "-command", "set renderer SDLGL-PP")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdinpipe:", err)
		os.Exit(1)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdoutpipe:", err)
		os.Exit(1)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	start := time.Now()
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}
	fmt.Printf("[%6.2fs] started, pid %d\n", time.Since(start).Seconds(), cmd.Process.Pid)

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := stdout.Read(buf)
			if n > 0 {
				fmt.Printf("[%6.2fs] STDOUT read %d bytes: %q\n", time.Since(start).Seconds(), n, string(buf[:n]))
			}
			if err != nil {
				fmt.Printf("[%6.2fs] STDOUT read error: %v\n", time.Since(start).Seconds(), err)
				return
			}
		}
	}()

	send := func(cmdText string) {
		_, err := fmt.Fprintf(stdin, "<command>%s</command>\n", cmdText)
		fmt.Printf("[%6.2fs] sent %q (write err: %v)\n", time.Since(start).Seconds(), cmdText, err)
	}

	time.Sleep(2 * time.Second)
	send("openmsx_update enable status")
	time.Sleep(2 * time.Second)
	send("debug breakpoint create -address 0x406f")

	time.Sleep(15 * time.Second)
	fmt.Printf("[%6.2fs] stderr so far: %q\n", time.Since(start).Seconds(), stderr.String())
	fmt.Printf("[%6.2fs] done\n", time.Since(start).Seconds())
}
