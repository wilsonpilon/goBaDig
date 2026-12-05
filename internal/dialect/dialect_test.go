package dialect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

func TestResolveCompileInputsReflectsThePersistedStore(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "100"); err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureOptionDefaults(options.CategoryMSX, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryMSX, "CONVERT_PRINT", "TO_QUESTION_MARK"); err != nil {
		t.Fatal(err)
	}

	settings, msxParser, _, err := ResolveCompileInputs(store, "")
	if err != nil {
		t.Fatalf("ResolveCompileInputs: %v", err)
	}
	if settings.LineStart != 100 {
		t.Fatalf("LineStart = %d, want 100", settings.LineStart)
	}
	if msxParser.ConvertPrint != "?" {
		t.Fatalf("ConvertPrint = %q, want %q", msxParser.ConvertPrint, "?")
	}
}

// TestCompileByExtensionHonorsResolvedSettings confirms a resolved
// *core.CompileSettings actually reaches the generated listing, not
// just that ResolveCompileInputs itself returns the right struct -
// closes OUTLINE.md's Bloco 5/Fase 1 gap ("every caller so far passes
// nil").
func TestCompileByExtensionHonorsResolvedSettings(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "hello.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := config.Open(filepath.Join(dir, "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatal(err)
	}

	settings, msxParser, _, err := ResolveCompileInputs(store, "")
	if err != nil {
		t.Fatal(err)
	}
	classicPath, _, err := CompileByExtension(dmxPath, settings, msxParser, nil)
	if err != nil {
		t.Fatalf("CompileByExtension: %v", err)
	}
	listing, err := os.ReadFile(classicPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(listing), "500 ") {
		t.Fatalf("listing = %q, want it to start with line 500 (INITIAL_LINE override)", listing)
	}
}

// TestResolveCompileInputsPrefersAProjectOverrideOverTheGlobalValue
// closes OUTLINE.md's Bloco 6 gap ("override de opcao por projeto") -
// a saved project's own override reaches the generated listing, same
// as TestCompileByExtensionHonorsResolvedSettings already confirmed
// for the global value, and the global value itself stays untouched.
func TestResolveCompileInputsPrefersAProjectOverrideOverTheGlobalValue(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "hello.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := config.Open(filepath.Join(dir, "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "10"); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProject("MeuJogo", dir, options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatal(err)
	}

	project, err := store.ProjectForPath(dmxPath)
	if err != nil {
		t.Fatal(err)
	}
	settings, msxParser, _, err := ResolveCompileInputs(store, project)
	if err != nil {
		t.Fatal(err)
	}
	classicPath, _, err := CompileByExtension(dmxPath, settings, msxParser, nil)
	if err != nil {
		t.Fatalf("CompileByExtension: %v", err)
	}
	listing, err := os.ReadFile(classicPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(listing), "500 ") {
		t.Fatalf("listing = %q, want it to start with line 500 (the project's own override)", listing)
	}

	global, err := store.GetOption(options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		t.Fatal(err)
	}
	if global != "10" {
		t.Fatalf("global INITIAL_LINE after a project override = %q, want the untouched value %q", global, "10")
	}
}

func TestCompileByExtensionDispatchesByFileExtension(t *testing.T) {
	dir := t.TempDir()

	dmxPath := filepath.Join(dir, "hello.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	classicPath, binaryPath, err := CompileByExtension(dmxPath, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileByExtension(.dmx): %v", err)
	}
	if want := filepath.Join(dir, "hello.amx"); classicPath != want {
		t.Fatalf("classicPath = %q, want %q", classicPath, want)
	}
	if want := filepath.Join(dir, "hello.bmx"); binaryPath != want {
		t.Fatalf("binaryPath = %q, want %q", binaryPath, want)
	}

	dzxPath := filepath.Join(dir, "hello.dzx")
	if err := os.WriteFile(dzxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	classicPath, binaryPath, err = CompileByExtension(dzxPath, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileByExtension(.dzx): %v", err)
	}
	if want := filepath.Join(dir, "hello.azx"); classicPath != want {
		t.Fatalf("classicPath = %q, want %q", classicPath, want)
	}
	if want := filepath.Join(dir, "hello.p"); binaryPath != want {
		t.Fatalf("binaryPath = %q, want %q", binaryPath, want)
	}

	dzsPath := filepath.Join(dir, "hello.dzs")
	if err := os.WriteFile(dzsPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	classicPath, binaryPath, err = CompileByExtension(dzsPath, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileByExtension(.dzs): %v", err)
	}
	if want := filepath.Join(dir, "hello.azs"); classicPath != want {
		t.Fatalf("classicPath = %q, want %q", classicPath, want)
	}
	if want := filepath.Join(dir, "hello.tap"); binaryPath != want {
		t.Fatalf("binaryPath = %q, want %q", binaryPath, want)
	}
}

func TestCompileByExtensionRejectsAnUnknownExtension(t *testing.T) {
	_, _, err := CompileByExtension("programa.txt", nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "unrecognized dialect") {
		t.Fatalf("CompileByExtension(.txt): want an 'unrecognized dialect' error, got %v", err)
	}
}

// TestRunInEmulatorByExtensionDispatchesByFileExtension confirms both
// dialects build their own ready-to-run artifact even when the
// emulator itself can't be found - PATH is overridden to an empty
// directory so this never actually launches a real emulator window
// during a test run (same pattern already used by
// msx/console_test.go's own equivalent coverage).
func TestRunInEmulatorByExtensionDispatchesByFileExtension(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()

	dmxPath := filepath.Join(dir, "hello.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunInEmulatorByExtension(dmxPath, ""); err == nil {
		t.Fatal("RunInEmulatorByExtension(.dmx) with no emulator on PATH: want error, got nil")
	}
	if _, err := os.Stat(filepath.Join(dir, "hello.dsk")); err != nil {
		t.Fatalf("expected the MSX test disk to still have been built: %v", err)
	}

	dzxPath := filepath.Join(dir, "hello.dzx")
	if err := os.WriteFile(dzxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunInEmulatorByExtension(dzxPath, ""); err == nil {
		t.Fatal("RunInEmulatorByExtension(.dzx) with no emulator on PATH: want error, got nil")
	}
	if _, err := os.Stat(filepath.Join(dir, "hello.p")); err != nil {
		t.Fatalf("expected the ZX81 .p file to still have been built: %v", err)
	}

	dzsPath := filepath.Join(dir, "hello.dzs")
	if err := os.WriteFile(dzsPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunInEmulatorByExtension(dzsPath, ""); err == nil {
		t.Fatal("RunInEmulatorByExtension(.dzs) with no emulator on PATH: want error, got nil")
	}
	if _, err := os.Stat(filepath.Join(dir, "hello.tap")); err != nil {
		t.Fatalf("expected the ZX Spectrum .tap file to still have been built: %v", err)
	}
}

func TestRunInEmulatorByExtensionRejectsAnUnknownExtension(t *testing.T) {
	_, err := RunInEmulatorByExtension("programa.txt", "")
	if err == nil || !strings.Contains(err.Error(), "unrecognized dialect") {
		t.Fatalf("RunInEmulatorByExtension(.txt): want an 'unrecognized dialect' error, got %v", err)
	}
}

// TestRunInEmulatorByExtensionHonorsAnExplicitBackend confirms each
// dialect's own alternative backends (EmulatorBackends) are reachable,
// and that the artifact still gets built even when that specific
// backend can't be found on PATH - same no-emulator-on-PATH pattern as
// TestRunInEmulatorByExtensionDispatchesByFileExtension.
func TestRunInEmulatorByExtensionHonorsAnExplicitBackend(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()

	cases := []struct {
		ext, backend, artifact string
	}{
		{".dmx", "fmsx", "hello.dsk"},
		{".dmx", "bluemsx+", "hello.dsk"},
		{".dzx", "zesarux", "hello.p"},
		{".dzs", "zesarux", "hello.tap"},
	}
	for _, c := range cases {
		path := filepath.Join(dir, "hello"+c.ext)
		if err := os.WriteFile(path, []byte("print 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := RunInEmulatorByExtension(path, c.backend); err == nil {
			t.Fatalf("RunInEmulatorByExtension(%s, %q) with no emulator on PATH: want error, got nil", c.ext, c.backend)
		}
		if _, err := os.Stat(filepath.Join(dir, c.artifact)); err != nil {
			t.Fatalf("%s/%s: expected %s to still have been built: %v", c.ext, c.backend, c.artifact, err)
		}
	}
}

func TestRunInEmulatorByExtensionRejectsAnUnknownBackend(t *testing.T) {
	dir := t.TempDir()
	dzsPath := filepath.Join(dir, "hello.dzs")
	if err := os.WriteFile(dzsPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunInEmulatorByExtension(dzsPath, "nope"); err == nil || !strings.Contains(err.Error(), "unknown --emulator") {
		t.Fatalf(`RunInEmulatorByExtension(.dzs, "nope"): want an "unknown --emulator" error, got %v`, err)
	}

	// A backend valid for a DIFFERENT dialect is still rejected - each
	// dialect's own list is exactly what it supports, not shared
	// vocabulary.
	if _, err := RunInEmulatorByExtension(dzsPath, "fmsx"); err == nil || !strings.Contains(err.Error(), "unknown --emulator") {
		t.Fatalf(`RunInEmulatorByExtension(.dzs, "fmsx"): want an "unknown --emulator" error, got %v`, err)
	}
}
