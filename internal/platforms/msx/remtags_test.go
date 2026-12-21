package msx

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

func writeDmx(t *testing.T, name string, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestExportFileRedirectsEveryOutput(t *testing.T) {
	dmx := writeDmx(t, "game.dmx", "##BB:EXPORT_FILE=out/saved", "print 1")
	if err := os.Mkdir(filepath.Join(filepath.Dir(dmx), "out"), 0o755); err != nil {
		t.Fatal(err)
	}

	amx, bmx, err := CompileFile(dmx, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	dir := filepath.Dir(dmx)
	if want := filepath.Join(dir, "out", "saved.amx"); amx != want {
		t.Errorf("amx = %q, want %q", amx, want)
	}
	if want := filepath.Join(dir, "out", "saved.bmx"); bmx != want {
		t.Errorf("bmx = %q, want %q", bmx, want)
	}
	if exists(filepath.Join(dir, "game.amx")) {
		t.Error("the default output must not be written when EXPORT_FILE is set")
	}
}

func TestTokenizeFalseStopsAtTheListing(t *testing.T) {
	dmx := writeDmx(t, "plain.dmx", "##BB:TK_TOKENIZE=false", "print 1")
	amx, bmx, err := CompileFile(dmx, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bmx != "" || !exists(amx) || exists(strings.TrimSuffix(amx, ".amx")+".bmx") {
		t.Errorf("amx=%q bmx=%q: want only the listing", amx, bmx)
	}
	if _, err := BuildTestDisk(dmx); err == nil || !strings.Contains(err.Error(), "TK_TOKENIZE=false") {
		t.Errorf("BuildTestDisk err = %v, want a TK_TOKENIZE=false explanation", err)
	}
}

func TestDeleteAsciiKeepsOnlyTheBinary(t *testing.T) {
	dmx := writeDmx(t, "bin.dmx", "##BB:TK_DEL_ASCII=true", "print 1")
	amx, bmx, err := CompileFile(dmx, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if exists(amx) || !exists(bmx) {
		t.Errorf("amx exists=%v bmx exists=%v, want listing deleted and binary kept", exists(amx), exists(bmx))
	}
}

func TestInvalidRemtagValueFailsTheCompile(t *testing.T) {
	dmx := writeDmx(t, "bad.dmx", "##BB:TK_TOKENIZE=perhaps", "print 1")
	if _, _, err := CompileFile(dmx, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "tk_tokenize") {
		t.Fatalf("err = %v, want the invalid-remtag error", err)
	}
}

func TestHelpRemtagListsTheMSXRemtags(t *testing.T) {
	dmx := writeDmx(t, "help.dmx", "##BB:HELP=true", "print 1")
	_, _, err := CompileFile(dmx, nil, nil, nil)
	help, ok := err.(*core.RemtagHelpError)
	if !ok {
		t.Fatalf("err = %v, want *core.RemtagHelpError", err)
	}
	for _, want := range []string{"##BB:export_file=", "##BB:tk_tokenize=", "##BB:em_machine=", "##BB:bas2rom=", "openMSX"} {
		if !strings.Contains(help.Text, want) {
			t.Errorf("help lacks %q", want)
		}
	}
}

func TestOpenMSXArgsFollowTheOriginalsOrder(t *testing.T) {
	got := openMSXArgs("game.dsk", EmulatorOptions{Setting: "s.xml", Machine: "Sony_HB-F1XDJ", Extension: "fmpac:extb", NoThrottle: true})
	want := []string{"-setting", "s.xml", "-machine", "Sony_HB-F1XDJ", "-extb", "fmpac", "-command", "set throttle off", "-diska", "game.dsk"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v\nwant   %v", got, want)
	}

	got = openMSXArgs("game.rom", EmulatorOptions{Extension: "ide:bogus"})
	want = []string{"-ext", "ide", "-cart", "game.rom"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v\nwant   %v (an invalid slot falls back to -ext)", got, want)
	}
}

func TestLoadEmulatorOptionsReadsTheEMRemtags(t *testing.T) {
	dmx := writeDmx(t, "em.dmx", "##BB:EM_MACHINE=Philips_NMS_8250", "##BB:EM_NOTHROTTLE=true", "print 1")
	got := LoadEmulatorOptions(dmx)
	if got.Machine != "Philips_NMS_8250" || !got.NoThrottle {
		t.Errorf("options = %+v", got)
	}
	if got := LoadEmulatorOptions(filepath.Join(t.TempDir(), "missing.dmx")); got != (EmulatorOptions{}) {
		t.Errorf("a missing file must give the defaults, got %+v", got)
	}
}
