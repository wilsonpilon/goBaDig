package zxspectrum

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// eightyOne48INI mirrors eightyone48.ini (badig/zxspectrum, read in
// full this session) - the default EightyOne profile for the 48K
// model. TZXMAN is already set to autostart - the real engine's own
// run() only ever rewrites these three keys to '1' when the tape file
// is .tap/.tzx (tape.suffix.lower() in ('.tap', '.tzx')) and this
// package's own CompileFile (Etapa 5) only ever produces .tap, so
// there is nothing to conditionally adjust here: the template's own
// defaults already match every case this port can produce.
const eightyOne48INI = `[MAIN]
ShowSplash=0

[HARDWARE]
MachineName=48K Spectrum
ROMSP48=spectrum48.rom

[TZXMAN]
FlashLoad=1
AutoStart=1
AutoLoad=1
`

// RunInEmulator launches EightyOne with a private, temporary copy of
// the 48K profile (eightyOne48INI) plus tapPath - mirrors the real
// engine's own emulator_interface.py, except for one deliberate
// divergence: the original WAITS for EightyOne to close
// (`process.wait()`) and fails loudly on a nonzero exit code; this
// does not, matching MSX/ZX81's own RunInEmulator instead (confirmed
// with the user, 2026-11-26, as the preferred behavior - consistency
// of goBaDig's own `execute` command across all three dialects over
// fidelity to Python on this one point).
//
// EightyOne takes its own INI profile AND the tape file as TWO
// positional arguments (`[ini, tape]`) - unlike ZX81/MSX, which each
// take only one. Always the 48K profile - the 128K model is
// deliberately out of scope for emulator integration this round (ver
// CompileFile's own doc comment).
//
// The temporary INI is left on disk, not cleaned up: since this
// function does not wait for EightyOne to exit, deleting it right
// away would race against EightyOne still reading it at startup - the
// same tradeoff the "don't wait" decision above already accepts
// elsewhere (a tiny, harmless leftover file in the OS temp directory).
func RunInEmulator(tapPath string) error {
	return RunInEmulatorWith(tapPath, "", "")
}

// EmulatorFromSource reads the EM_PATH/EM_SETTING remtags of the
// source at dzsPath, for callers (`execute`) that launch EightyOne
// themselves. Anything unreadable or invalid yields ("", "") - the
// compile that precedes the launch already reports those problems.
func EmulatorFromSource(dzsPath string) (exePath, settingFile string) {
	lines, err := core.LoadLines(dzsPath, 4)
	if err != nil {
		return "", ""
	}
	var settings core.CompileSettings
	if core.ApplyRemtags(&settings, core.ReadRemtags(lines)) != nil {
		return "", ""
	}
	return settings.EmPath, settings.EmSetting
}

// RunInEmulatorWith is RunInEmulator with the EM_PATH/EM_SETTING
// remtags: exePath names the EightyOne executable ("" = look it up in
// PATH) and settingFile an EightyOne INI to copy for this session
// ("" = the built-in 48K profile).
func RunInEmulatorWith(tapPath, exePath, settingFile string) error {
	if exePath == "" {
		found, err := exec.LookPath("eightyone")
		if err != nil {
			return fmt.Errorf("eightyone not found in PATH: %w", err)
		}
		exePath = found
	}

	profile := []byte(eightyOne48INI)
	if settingFile != "" {
		data, err := os.ReadFile(settingFile)
		if err != nil {
			return fmt.Errorf("read EightyOne setting %s: %w", settingFile, err)
		}
		profile = data
	}
	tmp, err := os.CreateTemp("", "badig-spectrum-*.ini")
	if err != nil {
		return fmt.Errorf("create temporary EightyOne profile: %w", err)
	}
	if _, err := tmp.Write(profile); err != nil {
		tmp.Close()
		return fmt.Errorf("write temporary EightyOne profile: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write temporary EightyOne profile: %w", err)
	}

	absTap, err := filepath.Abs(tapPath)
	if err != nil {
		return fmt.Errorf("resolve path %s: %w", tapPath, err)
	}
	cmd := exec.Command(exePath, tmp.Name(), absTap)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start eightyone: %w", err)
	}
	return nil
}

// RunInZEsarUX launches ZEsarUX with tapPath loaded - an alternative
// to EightyOne requested by the user (2026-11-26), and much simpler to
// integrate: no INI profile at all, just two flags. `--machine 48k`
// selects the 48K Spectrum model, confirmed reading zesarux.exe's own
// `--help` text and by actually launching it this way on this
// machine, same as always. The second flag now depends on tapPath's
// own extension: `--tape <file>` for `.tap`/`.tzx` (confirmed as
// before), `--snapshot <file>` for the native `.z80`/`.sna` snapshots
// this package can produce since this session - per ZEsarUX's own
// documented flag name, NOT re-confirmed by actually launching it
// (ZEsarUX is not installed on this machine - see docs/RESOURCES.md).
// Always the 48K profile, same deliberate scope limit as
// RunInEmulator's own doc comment. Does not wait for the emulator to
// exit, same as RunInEmulator.
func RunInZEsarUX(tapPath string) error {
	exePath, err := exec.LookPath("zesarux")
	if err != nil {
		return fmt.Errorf("zesarux not found in PATH: %w", err)
	}
	flag := "--tape"
	switch filepath.Ext(tapPath) {
	case ".z80", ".sna":
		flag = "--snapshot"
	}
	cmd := exec.Command(exePath, "--machine", "48k", flag, tapPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start zesarux: %w", err)
	}
	return nil
}
