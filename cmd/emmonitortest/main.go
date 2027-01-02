// Command emmonitortest is a throwaway manual-test harness for
// EM_MONITOR (ver OUTLINE.md, Bloco FREE) - NOT part of the shipped
// product, not meant to be committed. Compiles a .dmx, boots it in
// openMSX over the control pipe, and logs every raw reply/update/log
// it sees, so a failure shows exactly where it happened instead of
// just timing out silently.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

func main() {
	flag.Parse()
	dmxPath := flag.Arg(0)
	if dmxPath == "" {
		fmt.Fprintln(os.Stderr, "usage: emmonitortest <path-to.dmx>")
		os.Exit(1)
	}

	diskPath, err := msx.BuildTestDisk(dmxPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
	fmt.Println("disk:", diskPath)

	controller, cmd, err := msx.StartMonitor(diskPath, msx.EmulatorOptions{})
	if err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}
	fmt.Println("openMSX launched, pid", cmd.Process.Pid, "- control pipe connected.")

	send := func(label, command string) {
		ev, err := controller.Command(command, nil)
		if err != nil {
			fmt.Printf("%-24s -> ERROR: %v\n", label, err)
			return
		}
		fmt.Printf("%-24s -> ok %q\n", label, ev.Text)
	}

	send("enable status", "openmsx_update enable status")
	send("enable console", "openmsx_update enable console")
	send("create breakpoint", "debug breakpoint create -address 0x406f")

	fmt.Println("draining raw events for 20s (watch for <update>/<log>)...")
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = controller.DebugDrain(func(kind, result, typ, name, text string) {
			fmt.Printf("event kind=%s result=%q type=%q name=%q text=%q\n", kind, result, typ, name, text)
		})
	}()

	select {
	case <-done:
		fmt.Println("control channel closed (openMSX probably exited).")
	case <-time.After(20 * time.Second):
		fmt.Println("20s elapsed - stopping the drain (openMSX keeps running).")
	}

	waitDone := make(chan error, 1)
	go func() { waitDone <- cmd.Wait() }()
	select {
	case err := <-waitDone:
		fmt.Println("openmsx process exited:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("openmsx process still running 3s later - leaving it up.")
	}
	if stderr := controller.Stderr(); stderr != "" {
		fmt.Println("openmsx stderr:")
		fmt.Println(stderr)
	} else {
		fmt.Println("openmsx stderr: (empty)")
	}
}
