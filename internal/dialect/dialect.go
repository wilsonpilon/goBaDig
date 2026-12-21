// Package dialect dispatches goBaDig's "compile a Dignified source
// file"/"build a ready-to-run test artifact and open it in a real
// emulator" entry points to the right platform package by the input
// file's own extension - .dmx for MSX, .dzx for ZX81, .dzs for ZX
// Spectrum - picking automatically instead of requiring an explicit
// flag. Mirrors how the real badig.py picks a dialect via its own
// `-id` flag.
//
// Extracted from internal/cli/dialect.go (2026-11-26, previously
// package-private to cli) so the TUI's own file manager
// (internal/filemanager) can reach the exact same dispatch without
// internal/tui depending on internal/cli - that package also carries
// CLI-specific concerns (os.Args flag parsing) a UI component has no
// business importing. internal/cli's own cli.go/console.go now call
// into this package instead of keeping their own copy.
package dialect

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zx81"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zxspectrum"
)

// Extensions lists the recognized input extensions, shared by both
// dispatchers' error messages so they never drift apart.
const Extensions = ".dmx, .dzx or .dzs"

// EmulatorBackends lists, per extension, the valid `--emulator`/
// console `execute <file> <emulator>` names - the first entry in each
// list is that extension's own default (used when the caller passes
// ""), matching whatever RunInEmulator already did before any of this
// existed. Added 2026-11-26 at the user's own request: EightyOne/
// openMSX were the only backend each dialect could ever use before -
// ZEsarUX (ZX81/Spectrum) and fMSX/blueMSX+ (MSX) are real
// alternatives already installed on this machine, confirmed by
// actually launching each one. ZEsarUX was deliberately left out of
// MSX's own list - it only emulates MSX1, and the user judged that
// not worth adding alongside openMSX/fMSX/blueMSX+, which all cover
// MSX2/MSX2+ too.
var EmulatorBackends = map[string][]string{
	".dmx": {"openmsx", "fmsx", "bluemsx+"},
	".dzx": {"eightyone", "zesarux"},
	".dzs": {"eightyone", "zesarux"},
}

// ResolveBackend validates backend against ext's own allow-list
// (EmulatorBackends), returning the extension's own default when
// backend is "". A backend name valid for a DIFFERENT dialect (e.g.
// "zesarux" against ".dmx") is still rejected - each dialect's own
// list is exactly the backends it actually supports, not a shared
// vocabulary.
func ResolveBackend(ext, backend string) (string, error) {
	names, ok := EmulatorBackends[ext]
	if !ok {
		return "", fmt.Errorf("unrecognized dialect for extension %q (expected %s)", ext, Extensions)
	}
	if backend == "" {
		return names[0], nil
	}
	if slices.Contains(names, backend) {
		return backend, nil
	}
	return "", fmt.Errorf("unknown --emulator %q for extension %q (expected one of: %s)", backend, ext, strings.Join(names, ", "))
}

// ResolveCompileInputs reads store (internal/config's Store.
// CompileSettings/MSXParserOptions/ReportSettings, OUTLINE.md Bloco 5
// Fases 1/3) and builds the (settings, msxParser, reports) triple
// CompileByExtension expects - the one place every real caller (CLI,
// console, file manager) shares instead of each repeating the same
// store→settings→parser→reports steps. project ("" for none) scopes
// every one of those three resolutions to a saved project's own
// option overrides first, falling back to the global value field by
// field (internal/config/project_options.go's own ResolveOption) -
// OUTLINE.md, Bloco 6, "override de opcao por projeto". Every real
// caller resolves project automatically from the file being compiled
// via store.ProjectForPath, rather than asking the user to name it
// again at compile time.
func ResolveCompileInputs(store *config.Store, project string) (*core.CompileSettings, *msx.Parser, *core.ReportSettings, error) {
	settings, err := store.CompileSettings(project)
	if err != nil {
		return nil, nil, nil, err
	}
	translate, convertPrint, stripThenGoto, err := store.MSXParserOptions(project)
	if err != nil {
		return nil, nil, nil, err
	}
	parser := msx.NewParser()
	parser.Translate = translate
	parser.ConvertPrint = convertPrint
	parser.StripThenGoto = stripThenGoto
	reports, err := store.ReportSettings(project)
	if err != nil {
		return nil, nil, nil, err
	}
	return settings, parser, reports, nil
}

// CompileByExtension dispatches goBaDig's "compile a Dignified source
// file" entry point to the right dialect by the input file's own
// extension. settings/msxParser/reports are nilable (same as each
// platform's own CompileFile) - every real caller resolves them from
// the persisted options store first (internal/config's Store.
// CompileSettings/MSXParserOptions/ReportSettings, OUTLINE.md Bloco 5
// Fases 1/3) instead of passing nil, but this package itself stays
// free of any internal/config dependency: resolving values is the
// CALLER's job, dispatching by extension is this one's. msxParser is
// ignored for ".dzx"/".dzs" (ZX81/ZX Spectrum have no Parser-level
// options yet).
func CompileByExtension(path string, settings *core.CompileSettings, msxParser *msx.Parser, reports *core.ReportSettings) (classicPath, binaryPath string, err error) {
	settings, msxParser, reports, err = ApplyArgumentsRemtag(path, settings, msxParser, reports)
	if err != nil {
		return "", "", err
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".dmx":
		return msx.CompileFile(path, settings, msxParser, reports)
	case ".dzx":
		return zx81.CompileFile(path, settings, reports)
	case ".dzs":
		return zxspectrum.CompileFile(path, settings, reports)
	default:
		return "", "", fmt.Errorf("unrecognized dialect for extension %q (expected %s)", filepath.Ext(path), Extensions)
	}
}

// RunInEmulatorByExtension dispatches goBaDig's "build a ready-to-run
// test artifact and open it in a real emulator" entry point the same
// way, honoring an explicit emulator backend when one is given
// (EmulatorBackends) - "" picks each dialect's own default (the only
// backend each one had before 2026-11-26: openMSX/EightyOne/
// EightyOne). MSX needs an extra disk-packaging step
// (msx.BuildTestDisk) that ZX81/Spectrum don't - their own CompileFile
// output (".p"/".tap") is already everything their own emulator
// needs - so each branch calls whatever its own dialect actually
// requires before launching whichever backend was resolved.
func RunInEmulatorByExtension(path, backend string) (artifactPath string, err error) {
	ext := strings.ToLower(filepath.Ext(path))
	resolved, err := ResolveBackend(ext, backend)
	if err != nil {
		return "", err
	}

	switch ext {
	case ".dmx":
		diskPath, err := msx.BuildTestDisk(path)
		if err != nil {
			return "", err
		}
		switch resolved {
		case "fmsx":
			err = msx.RunInFMSX(diskPath)
		case "bluemsx+":
			err = msx.RunInBlueMSX(diskPath)
		default:
			err = msx.RunInEmulatorWith(diskPath, msx.LoadEmulatorOptions(path))
		}
		if err != nil {
			return "", err
		}
		return diskPath, nil
	case ".dzx":
		_, pPath, err := zx81.BuildForRun(path)
		if err != nil {
			return "", err
		}
		if resolved == "zesarux" {
			err = zx81.RunInZEsarUX(pPath)
		} else {
			err = zx81.RunInEmulator(pPath)
		}
		if err != nil {
			return "", err
		}
		return pPath, nil
	default: // ".dzs"
		_, tapPath, err := zxspectrum.BuildForRun(path)
		if err != nil {
			return "", err
		}
		if resolved == "zesarux" {
			err = zxspectrum.RunInZEsarUX(tapPath)
		} else {
			exePath, settingFile := zxspectrum.EmulatorFromSource(path)
			err = zxspectrum.RunInEmulatorWith(tapPath, exePath, settingFile)
		}
		if err != nil {
			return "", err
		}
		return tapPath, nil
	}
}
