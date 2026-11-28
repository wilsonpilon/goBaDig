package msx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildIncFileStripsTheMsxBasicHeaderWhenPresent(t *testing.T) {
	dir := t.TempDir()
	asmPath := filepath.Join(dir, "rotina.asm")
	writeBasicBinFixture(t, strings.TrimSuffix(asmPath, ".asm")+".bin", 0x8000, 0x8010, []byte{0xC9, 0xC3, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09})

	incPath, err := BuildIncFile(asmPath)
	if err != nil {
		t.Fatalf("BuildIncFile: %v", err)
	}
	if incPath != strings.TrimSuffix(asmPath, ".asm")+".inc" {
		t.Fatalf("incPath = %q, want %q.inc", incPath, strings.TrimSuffix(asmPath, ".asm"))
	}
	content, err := os.ReadFile(incPath)
	if err != nil {
		t.Fatal(err)
	}
	got := string(content)
	want := "rotina:\n" +
		"    defb 0C9h,0C3h,001h,002h,003h,004h,005h,006h\n" +
		"    defb 007h,008h,009h\n"
	if got != want {
		t.Fatalf("incfile content =\n%q\nwant\n%q", got, want)
	}
}

func TestBuildIncFileUsesTheWholeFileWhenThereIsNoMsxBasicHeader(t *testing.T) {
	dir := t.TempDir()
	asmPath := filepath.Join(dir, "rotina.asm")
	// No 0xFE marker byte - a plain .ORG-only binary never meant to
	// be BLOADed directly, only ever reused via .inc.
	if err := os.WriteFile(strings.TrimSuffix(asmPath, ".asm")+".bin", []byte{0x21, 0x00, 0x80, 0xC9}, 0o644); err != nil {
		t.Fatal(err)
	}

	incPath, err := BuildIncFile(asmPath)
	if err != nil {
		t.Fatalf("BuildIncFile: %v", err)
	}
	content, err := os.ReadFile(incPath)
	if err != nil {
		t.Fatal(err)
	}
	want := "rotina:\n    defb 021h,000h,080h,0C9h\n"
	if string(content) != want {
		t.Fatalf("incfile content = %q, want %q", content, want)
	}
}

func TestBuildIncFileFailsWhenTheBinIsMissing(t *testing.T) {
	dir := t.TempDir()
	asmPath := filepath.Join(dir, "rotina.asm")
	if _, err := BuildIncFile(asmPath); err == nil {
		t.Fatal("BuildIncFile with no rotina.bin: want error, got nil")
	}
}

func TestBuildIncFileFailsWhenTheBinHasOnlyTheHeaderAndNoPayload(t *testing.T) {
	dir := t.TempDir()
	asmPath := filepath.Join(dir, "rotina.asm")
	writeBasicBinFixture(t, strings.TrimSuffix(asmPath, ".asm")+".bin", 0x8000, 0x8000, nil)
	if _, err := BuildIncFile(asmPath); err == nil {
		t.Fatal("BuildIncFile with an empty payload: want error, got nil")
	}
}

func TestSanitizeIncLabel(t *testing.T) {
	cases := map[string]string{
		"rotina":     "rotina",
		"rotina-cgk": "rotina_cgk",
		"123rotina":  "_123rotina",
		"rotina.v2":  "rotina_v2",
	}
	for input, want := range cases {
		if got := sanitizeIncLabel(input); got != want {
			t.Errorf("sanitizeIncLabel(%q) = %q, want %q", input, got, want)
		}
	}
}
