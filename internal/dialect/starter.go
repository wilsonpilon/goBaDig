package dialect

// StarterProgram returns the minimal "Hello World" program (clear
// screen, print the message, wait for a keypress) a new project's
// starter source file should contain, in that dialect's own idiom -
// keyed by its source extension (".dmx"/".dzx"/".dzs", the same key
// EmulatorBackends above uses), so the two callers that write this
// into a brand new project (internal/filemanager's and internal/gui's
// own createProject, which already have the extension on hand from
// their own projectExtensions/fmProjectExtensions maps) need no
// dialect-specific logic of their own. Replaces writing an empty
// file, which gave a new project nothing runnable to open, compile or
// test with - reported directly by the user testing the GUI editor's
// first cut (2026-12-10): "criar um projeto nao esta criando um
// arquivo main.dmx... deveria criar um programa minimo".
//
// Each case was checked by actually compiling it through this
// package's own CompileByExtension before being picked, not just
// written by hand: MSX's INKEY$ polling loop matches the same idiom
// badig/examples/msx/CGK173.dmx uses via its own [pauseANY] macro
// (`a$=inkey$:if a$=""then{@}`); ZX81's loop is pulled verbatim from
// badig/examples/zx81/zx81-intro.DZX's own ending ("{wait_key}" /
// "if inkey$=... then goto {wait_key}" / "stop"); ZX Spectrum uses
// PAUSE 0 instead of a polling loop (badig/examples/zxspectrum/
// native.DZS: `PRINT "PRESS A KEY TO LIST":PAUSE 0`), the dialect's
// own native "block until a key is pressed" statement.
func StarterProgram(ext string) string {
	switch ext {
	case ".dmx":
		return "cls\n" +
			"print \"HELLO WORLD\"\n" +
			"{wait_key}\n" +
			"a$=inkey$\n" +
			"if a$=\"\" then goto {wait_key}\n"
	case ".dzx":
		return "cls\n" +
			"print \"HELLO WORLD\"\n" +
			"{wait_key}\n" +
			"if inkey$ = \"\" then goto {wait_key}\n" +
			"stop\n"
	case ".dzs":
		return "CLS\n" +
			"PRINT \"HELLO WORLD\"\n" +
			"PAUSE 0\n" +
			"STOP\n"
	default:
		return ""
	}
}
