// Command emmonitorraw is a throwaway diagnostic (EM_MONITOR live
// validation, OUTLINE.md Bloco FREE) - NOT part of the shipped
// product. Bypasses msx.Controller/its XML decoder entirely and just
// logs every raw byte that arrives on openMSX's stdout, with a
// timestamp, so a premature EOF or a delayed write shows up exactly
// as it happens instead of being hidden behind xml.Decoder's own
// error handling.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	winio "github.com/Microsoft/go-winio"
)

// createNewConsole (CREATE_NEW_CONSOLE) gives openmsx its OWN console
// instead of none (DETACHED_PROCESS, tried first - did not change
// anything: that flag only affects HANDLE inheritance, not the
// parent-process lookup AttachConsole(ATTACH_PARENT_PROCESS) uses, so
// it could still find and attach to ours). A process that already has
// its own console cannot AttachConsole to another one - if openMSX's
// control-protocol replies are reaching our terminal via exactly that
// call, giving it a console of its own first should make that call
// fail and force it back onto the stdout handle we actually gave it.
const createNewConsole = 0x00000010

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: emmonitorraw <disk.dsk>")
		os.Exit(1)
	}
	diskPath := os.Args[1]

	pipeName := fmt.Sprintf(`\\.\pipe\gobadig-raw-%d`, os.Getpid())
	l, err := winio.ListenPipe(pipeName, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "listen:", err)
		os.Exit(1)
	}

	outPath := diskPath + ".stdout.txt"
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create output file:", err)
		os.Exit(1)
	}
	defer outFile.Close()

	cmd := exec.Command("openmsx", "-diska", diskPath, "-control", "pipe:"+strings.TrimPrefix(pipeName, `\\.\pipe\`), "-command", "set renderer SDLGL-PP")
	cmd.Stdout = outFile
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewConsole}
	start := time.Now()
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start:", err)
		os.Exit(1)
	}
	fmt.Printf("[%6.2fs] started, pid %d\n", time.Since(start).Seconds(), cmd.Process.Pid)

	conn, err := l.Accept()
	l.Close()
	if err != nil {
		fmt.Printf("[%6.2fs] pipe accept error: %v\n", time.Since(start).Seconds(), err)
		os.Exit(1)
	}
	fmt.Printf("[%6.2fs] openmsx connected to the control pipe\n", time.Since(start).Seconds())

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				fmt.Printf("[%6.2fs] PIPE   read %d bytes: %q\n", time.Since(start).Seconds(), n, string(buf[:n]))
			}
			if err != nil {
				fmt.Printf("[%6.2fs] PIPE   read error: %v\n", time.Since(start).Seconds(), err)
				return
			}
		}
	}()

	send := func(cmdText string) {
		_, err := fmt.Fprintf(conn, "<command>%s</command>\n", cmdText)
		fmt.Printf("[%6.2fs] sent %q (write err: %v)\n", time.Since(start).Seconds(), cmdText, err)
	}

	time.Sleep(500 * time.Millisecond)
	send("openmsx_update enable status")
	time.Sleep(2 * time.Second)
	send("debug breakpoint create -address 0x406f")

	time.Sleep(15 * time.Second)
	fmt.Printf("[%6.2fs] stderr so far: %q\n", time.Since(start).Seconds(), stderr.String())

	outFile.Sync()
	fileBytes, _ := os.ReadFile(outPath)
	fmt.Printf("[%6.2fs] %s contents (%d bytes): %q\n", time.Since(start).Seconds(), outPath, len(fileBytes), string(fileBytes))

	fmt.Printf("[%6.2fs] done - see read/write errors above for whether openmsx's end closed\n", time.Since(start).Seconds())
}
