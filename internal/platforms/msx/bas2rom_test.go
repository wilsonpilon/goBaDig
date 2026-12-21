package msx

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/man"
)

func TestLexerRecognizesBas2RomKeywordsOnlyWhenEnabled(t *testing.T) {
	run := func(enabled bool) string {
		ctx, platform := contextPlatform(t, "plyplay 1", "tile = 3")
		ctx.Settings.Bas2Rom = enabled
		result, err := core.Run(ctx, platform)
		if err != nil {
			t.Fatalf("core.Run(bas2rom=%v): %v", enabled, err)
		}
		return strings.Join(result.Code, "\n")
	}

	if got, want := run(true), "10 plyplay 1\n20 tile=3"; got != want {
		t.Errorf("with BAS2ROM:\n%q\nwant\n%q", got, want)
	}
	if got := run(false); strings.Contains(got, "plyplay") {
		t.Errorf("without BAS2ROM the extra keyword must be an ordinary (renamed) variable, got %q", got)
	}
}

func TestEveryDocumentedBas2RomWordIsKnownToTheLexer(t *testing.T) {
	// Words the reference documents under another form: INCLUDE is the
	// Dignified include here, REM is a comment, OPEN_GRP documents
	// OPEN "GRP:", USRn is scanned as USR plus a digit; DATA, DEFUSR and
	// USR have dedicated branches in the lexer.
	skip := map[string]bool{"INCLUDE": true, "REM": true, "OPEN_GRP": true, "DATA": true, "DEFUSR": true, "USR": true}
	for _, name := range man.Bas2RomNames() {
		if skip[name] || (strings.HasPrefix(name, "USR") && len(name) == 4) {
			continue
		}
		_, extra := bas2romKinds[name]
		known := extra || contains(instructions, name) || contains(functionsDollar, name) ||
			contains(functionsPlain, name) || contains(jumpKeywords, name) || contains(operators, name)
		if !known {
			t.Errorf("%s is documented by the MSXBAS2ROM reference but the lexer does not recognize it under ##BB:BAS2ROM=true", name)
		}
	}
}

func TestBas2RomKeywordsDoNotShadowMSXWords(t *testing.T) {
	for _, word := range Bas2RomKeywords() {
		if contains(instructions, word) || contains(functionsDollar, word) || contains(functionsPlain, word) ||
			contains(jumpKeywords, word) || contains(operators, word) {
			t.Errorf("%s is already MSX-BASIC vocabulary; it must not be in the BAS2ROM extras", word)
		}
	}
	if contains(Bas2RomKeywords(), "INCLUDE") {
		t.Error("INCLUDE must stay the Dignified include, not a BAS2ROM keyword")
	}
}

// fakeBas2Rom writes a stand-in msxbas2rom that records its arguments
// to args.txt and creates <last argument's base>.rom, or exits 1 with
// an error line when the listing has "FAIL" in it.
func fakeBas2Rom(t *testing.T) (exe, argsFile string) {
	t.Helper()
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args.txt")
	if runtime.GOOS == "windows" {
		exe = filepath.Join(dir, "fake.cmd")
		script := "@echo off\r\nset last=\r\nfor %%a in (%*) do set last=%%a\r\n" +
			"echo %*> \"%~dp0args.txt\"\r\n" +
			"findstr /c:FAIL \"%last%\" >NUL && (echo %last%:1: ERROR: bad& exit /b 1)\r\n" +
			"for %%f in (\"%last%\") do copy /y NUL \"%%~nf.rom\" >NUL\r\n"
		if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		return exe, argsFile
	}
	exe = filepath.Join(dir, "fake.sh")
	script := "#!/bin/sh\nfor a in \"$@\"; do last=\"$a\"; done\n" +
		"echo \"$@\" > \"$(dirname \"$0\")/args.txt\"\n" +
		"if grep -q FAIL \"$last\"; then echo \"$last:1: ERROR: bad\"; exit 1; fi\n" +
		": > \"${last%.*}.rom\"\n"
	if err := os.WriteFile(exe, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe, argsFile
}

func TestCompileFileWithBas2RomRemtagWritesOnlyTheListingAndRunsTheCompiler(t *testing.T) {
	exe, argsFile := fakeBas2Rom(t)
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "game.dmx")
	source := "##BB:BAS2ROM=true\r\n##BB:BAS2ROM_ARGS=-x --scc\r\nplyplay 1\r\n"
	if err := os.WriteFile(dmxPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	staleBmx := filepath.Join(dir, "game.bmx")
	if err := os.WriteFile(staleBmx, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	settings := DefaultCompileSettings()
	settings.Bas2RomPath = exe
	amxPath, romPath, err := CompileFile(dmxPath, settings, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}

	if want := filepath.Join(dir, "game.rom"); romPath != want {
		t.Errorf("romPath = %q, want %q", romPath, want)
	}
	listing, err := os.ReadFile(amxPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(listing), "plyplay 1") {
		t.Errorf("listing %q lacks the BAS2ROM statement", listing)
	}
	if _, err := os.Stat(staleBmx); !os.IsNotExist(err) {
		t.Errorf("a stale .bmx must be removed in BAS2ROM mode, stat err = %v", err)
	}
	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(args)); got != "-x --scc game.amx" {
		t.Errorf("compiler args = %q, want %q", got, "-x --scc game.amx")
	}
	if settings.Bas2Rom {
		t.Error("the remtag must not leak into the caller's settings")
	}
}

func TestCompileFileWithBas2RomReportsCompilerErrorsAndKeepsTheListing(t *testing.T) {
	exe, _ := fakeBas2Rom(t)
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "bad.dmx")
	if err := os.WriteFile(dmxPath, []byte("##BB:BAS2ROM=true\nrem FAIL\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := DefaultCompileSettings()
	settings.Bas2RomPath = exe

	_, _, err := CompileFile(dmxPath, settings, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "bad.amx:1: ERROR: bad") {
		t.Fatalf("err = %v, want the compiler's own error line", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "bad.amx")); statErr != nil {
		t.Errorf("the listing must stay on disk when msxbas2rom fails: %v", statErr)
	}
}

func TestCompileFileWithoutRemtagStillTokenizes(t *testing.T) {
	dir := t.TempDir()
	dmxPath := filepath.Join(dir, "plain.dmx")
	if err := os.WriteFile(dmxPath, []byte("print 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, bmxPath, err := CompileFile(dmxPath, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	if filepath.Ext(bmxPath) != ".bmx" {
		t.Errorf("binary = %q, want a .bmx", bmxPath)
	}
}

func TestResolveBas2RomPathPrefersAnExistingConfiguredFile(t *testing.T) {
	exe, _ := fakeBas2Rom(t)
	got, err := ResolveBas2RomPath(exe)
	if err != nil || got != exe {
		t.Fatalf("ResolveBas2RomPath(%q) = %q, %v", exe, got, err)
	}
	if _, err := ResolveBas2RomPath(filepath.Join(t.TempDir(), "nope")); err == nil {
		// Only an error if nothing is installed next to the test binary or in PATH.
		t.Log("a msxbas2rom was found via bin/ or PATH, so a bad configured path fell through to it")
	}
}

func TestInstallBas2RomExtractsTheExecutableFromTheMatchingAsset(t *testing.T) {
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	w, err := zw.Create("msxbas2rom.exe")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("MZ-fake"))
	zw.Close()

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			json.NewEncoder(rw).Encode(map[string]any{
				"tag_name": "v9.9.9",
				"assets": []map[string]string{
					{"name": "msxbas2rom-v9.9.9-linux-x64-bin.zip", "browser_download_url": server.URL + "/wrong.zip"},
					{"name": "msxbas2rom-v9.9.9-windows-x64-bin.zip", "browser_download_url": server.URL + "/win.zip"},
				},
			})
		case "/win.zip":
			rw.Write(archive.Bytes())
		default:
			http.NotFound(rw, r)
		}
	}))
	defer server.Close()

	binDir := filepath.Join(t.TempDir(), "bin")
	exePath, tag, err := installBas2Rom(server.Client(), server.URL+"/latest", binDir, "windows", "amd64")
	if err != nil {
		t.Fatalf("installBas2Rom: %v", err)
	}
	if tag != "v9.9.9" || exePath != filepath.Join(binDir, "msxbas2rom.exe") {
		t.Errorf("got %q, %q", exePath, tag)
	}
	if data, err := os.ReadFile(exePath); err != nil || string(data) != "MZ-fake" {
		t.Errorf("installed file = %q, %v", data, err)
	}

	if _, _, err := installBas2Rom(server.Client(), server.URL+"/latest", binDir, "plan9", "mips"); err == nil {
		t.Error("an unsupported platform must be an error")
	}
}
