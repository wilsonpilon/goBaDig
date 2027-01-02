package msx

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx/dsk"
)

// BuildTestDisk compiles dmxPath (ver CompileFile) and packages the
// tokenized result as a ready-to-boot MSX disk image, next to the
// source file under its own base name (<base>.dsk) - the "gerar um
// disco" half of the user's own request: compile, then make
// something a real MSX (or an emulator) can actually insert and run.
//
// The compiled program is stored on the disk as AUTOEXEC.BAS - the
// MSX disk ROM's own convention for a program that runs by itself as
// soon as the disk boots, no MSX-DOS and no typing required. Real
// MSX-DOS system files (MSXDOS.SYS/COMMAND.COM) are deliberately NOT
// bundled onto this disk: those are copyrighted third-party system
// software (confirmed real copies exist in the user's own
// E:\msxdiskutil, used there for the user's own local testing) - not
// something this project redistributes. dsk.Create's own default
// boot sector (ported from the same reference) still tries to
// chain-load MSXDOS.SYS first; without it present, real MSX
// firmware shows a brief "Boot error" prompt before falling through
// to BASIC and its own AUTOEXEC.BAS scan - confirmed by actually
// booting a disk this function built in openMSX (ver OUTLINE.md) -
// one keypress past that is the only practical cost, not a
// correctness bug.
func BuildTestDisk(dmxPath string) (diskPath string, err error) {
	_, bmxPath, _, err := compileFile(dmxPath, nil, nil, nil)
	if err != nil {
		return "", err
	}
	// "##BB:BAS2ROM=true" sources compile straight to a ROM, which an
	// emulator loads as a cartridge - there is nothing to put on a disk.
	if isROM(bmxPath) {
		return bmxPath, nil
	}
	if bmxPath == "" {
		return "", fmt.Errorf("%s: nothing to run - TK_TOKENIZE=false skipped the tokenized program", dmxPath)
	}
	return packTestDisk(dmxPath, bmxPath)
}

// packTestDisk is BuildTestDisk's disk-image half: bmxPath goes in as
// AUTOEXEC.BAS on <dmxPath's base>.dsk.
func packTestDisk(dmxPath, bmxPath string) (diskPath string, err error) {
	diskPath = strings.TrimSuffix(dmxPath, filepath.Ext(dmxPath)) + ".dsk"
	img, err := dsk.Create(diskPath, nil)
	if err != nil {
		return "", fmt.Errorf("create disk %s: %w", diskPath, err)
	}
	if err := img.AddFile(bmxPath, "AUTOEXEC.BAS"); err != nil {
		img.Close()
		return "", fmt.Errorf("add %s to disk %s: %w", bmxPath, diskPath, err)
	}
	if err := img.Close(); err != nil {
		return "", fmt.Errorf("close disk %s: %w", diskPath, err)
	}
	return diskPath, nil
}

// EmulatorOptions are the openMSX settings the EM_* remtags carry
// (the original's emulator_interface.py): EM_MACHINE, EM_EXTENSION
// ("name" or "name:extX"), EM_SETTING and EM_NOTHROTTLE. The zero
// value is openMSX's defaults.
type EmulatorOptions struct {
	Machine, Extension, Setting string
	NoThrottle                  bool
	// Monitor is EM_MONITOR: watch for a BASIC runtime error in real
	// time via openMSX's own external-control protocol (Windows only
	// so far - ver monitor_windows.go/RunInEmulatorWithMonitor).
	Monitor bool
}

func emulatorOptions(s *core.CompileSettings) EmulatorOptions {
	return EmulatorOptions{Machine: s.EmMachine, Extension: s.EmExtension, Setting: s.EmSetting, NoThrottle: s.EmNoThrottle, Monitor: s.EmMonitor}
}

// LoadEmulatorOptions reads the EM_* remtags of the source at
// dmxPath, for callers (`execute`) that launch the emulator
// themselves. Anything unreadable or invalid just yields the
// defaults - the compile that precedes the launch already reports
// those problems.
func LoadEmulatorOptions(dmxPath string) EmulatorOptions {
	lines, err := core.LoadLines(dmxPath, 4)
	if err != nil {
		return EmulatorOptions{}
	}
	var settings core.CompileSettings
	if core.ApplyRemtags(&settings, core.ReadRemtags(lines)) != nil {
		return EmulatorOptions{}
	}
	return emulatorOptions(&settings)
}

// openMSXArgs builds openMSX's command line for media (a disk image,
// or a ROM from MSXBAS2ROM), in the order the original uses: setting,
// machine, extension, then the media.
func openMSXArgs(media string, opts EmulatorOptions) []string {
	var args []string
	if opts.Setting != "" {
		args = append(args, "-setting", opts.Setting)
	}
	if opts.Machine != "" {
		args = append(args, "-machine", opts.Machine)
	}
	if opts.Extension != "" {
		name, slot, _ := strings.Cut(opts.Extension, ":")
		flag := "-ext"
		if slot = strings.ToLower(strings.TrimSpace(slot)); extSlotPattern.MatchString(slot) {
			flag = "-" + slot
		}
		args = append(args, flag, strings.TrimSpace(name))
	}
	if opts.NoThrottle {
		args = append(args, "-command", "set throttle off")
	}
	if isROM(media) {
		return append(args, "-cart", media)
	}
	return append(args, "-diska", media)
}

var extSlotPattern = regexp.MustCompile(`^ext[a-z]?$`)

// RunInEmulator launches openMSX with diskPath inserted as drive A -
// mirrors the real engine's own emulator_interface.py (badig_msx.py:
// `cmd.extend(['-diska', self.stg.file_path])`), minus its
// stdio-command monitoring protocol (a materially bigger feature,
// already deferred in OUTLINE.md's own backlog - "Monitoramento de
// execução em tempo real"): this just opens the emulator window for
// the user to watch and interact with directly, which is exactly
// what was asked for ("para o usuario ja poder testar").
//
// openMSX is located via PATH (os/exec's own PATHEXT-aware lookup on
// Windows finds "openmsx.exe"). The persisted EMULATOR_* options are
// still not read anywhere; per-source customization comes from the
// EM_* remtags instead (RunInEmulatorWith).
// RunInEmulator does not wait for the emulator to exit.
func RunInEmulator(diskPath string) error {
	return RunInEmulatorWith(diskPath, EmulatorOptions{})
}

// RunInEmulatorWith is RunInEmulator with the EM_* remtag options.
func RunInEmulatorWith(media string, opts EmulatorOptions) error {
	exePath, err := exec.LookPath("openmsx")
	if err != nil {
		return fmt.Errorf("openmsx not found in PATH: %w", err)
	}
	cmd := exec.Command(exePath, openMSXArgs(media, opts)...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start openmsx: %w", err)
	}
	return nil
}

// isROM reports whether path is a cartridge image (MSXBAS2ROM output)
// rather than a disk image.
func isROM(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".rom")
}

// RunInFMSX launches fMSX with diskPath inserted as drive A - same
// flag shape as openMSX's own "-diska" (confirmed reading fMSX's own
// documentation, fMSX.html's "Command Line Options": "-diska
// <filename> - Set disk image used for drive A:"), and confirmed by
// actually launching fMSX this way on this machine. An alternative to
// openMSX requested by the user (2026-11-26), alongside blueMSX+
// below - ZEsarUX was considered too (it has an MSX1 mode) but
// deliberately left out: the user judged it not worth adding for MSX
// specifically, since it only covers MSX1, unlike openMSX/fMSX/
// blueMSX+ which all support MSX2/MSX2+.
func RunInFMSX(diskPath string) error {
	if isROM(diskPath) {
		return fmt.Errorf("fmsx cannot be launched with a ROM cartridge from here - use the openmsx or bluemsx+ emulator for ##BB:BAS2ROM=true programs")
	}
	exePath, err := exec.LookPath("fmsx")
	if err != nil {
		return fmt.Errorf("fmsx not found in PATH: %w", err)
	}
	cmd := exec.Command(exePath, "-diska", diskPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start fmsx: %w", err)
	}
	return nil
}

// RunInBlueMSX launches blueMSX+ with diskPath as its one argument -
// blueMSX+'s own "smart" single-file-open form (confirmed reading its
// own embedded usage text: "blueMSX+ <file> - Open one media file...
// the form used for a double clicked file", and by actually launching
// it this way on this machine) - no "-diska"-style flag needed or
// accepted for this form. Specifically the "+" fork the user asked
// for (blueMSX+.exe), not the older plain blueMSX.exe also commonly
// installed alongside it.
func RunInBlueMSX(diskPath string) error {
	exePath, err := exec.LookPath("bluemsx+")
	if err != nil {
		return fmt.Errorf("bluemsx+ not found in PATH: %w", err)
	}
	cmd := exec.Command(exePath, diskPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start bluemsx+: %w", err)
	}
	return nil
}
