package zxspectrum

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDzs(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "game.dzs")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestRemtagsChooseNameFormatAndAutorun(t *testing.T) {
	plain := writeDzs(t, "print 1")
	_, plainTap, err := CompileFile(plain, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	plainBytes, _ := os.ReadFile(plainTap)

	dzs := writeDzs(t, "##BB:TK_FORMAT=both", "##BB:TK_NAME=MYGAME", "##BB:TK_AUTORUN=10", "print 1")
	_, tapPath, err := CompileFile(dzs, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	tap, _ := os.ReadFile(tapPath)
	if bytes.Equal(tap, plainBytes) {
		t.Error("name/autorun remtags must change the tape")
	}
	if !bytes.Contains(tap, []byte("MYGAME")) {
		t.Error("TK_NAME must end up in the tape header")
	}
	if !fileExists(strings.TrimSuffix(tapPath, ".tap") + ".tzx") {
		t.Error("TK_FORMAT=both must also write the .tzx")
	}
}

func TestTkFormatSnapshotsAreNativelyGenerated(t *testing.T) {
	dzs := writeDzs(t, "##BB:TK_FORMAT=sna", "print 1")
	_, tap, err := CompileFile(dzs, nil, nil)
	if err != nil {
		t.Fatalf("TK_FORMAT=sna: %v", err)
	}
	if !strings.HasSuffix(tap, ".sna") || !fileExists(tap) {
		t.Fatalf("tap = %q, want a written .sna path", tap)
	}

	dzs = writeDzs(t, "##BB:TK_FORMAT=z80", "print 1")
	if _, tap, err = CompileFile(dzs, nil, nil); err != nil || !strings.HasSuffix(tap, ".z80") || !fileExists(tap) {
		t.Fatalf("TK_FORMAT=z80: tap=%q err=%v", tap, err)
	}

	// 128K has no native snapshot support (the formulas in
	// snapshot.go are 48K-only) - refused up front, not silently
	// wrong.
	dzs = writeDzs(t, "##BB:TK_FORMAT=sna", "##BB:SP_MODEL=128", "print 1")
	if _, _, err := CompileFile(dzs, nil, nil); err == nil || !strings.Contains(err.Error(), "48K-only") {
		t.Fatalf("err = %v, want the 48K-only explanation", err)
	}
}

func TestTkFormatUnknownValueIsRejected(t *testing.T) {
	dzs := writeDzs(t, "##BB:TK_FORMAT=nonsense", "print 1")
	if _, _, err := CompileFile(dzs, nil, nil); err == nil || !strings.Contains(err.Error(), "tk_format must be") {
		t.Fatalf("err = %v, want the unsupported-format explanation", err)
	}
}

func TestSpModel128AcceptsItsExtraTokens(t *testing.T) {
	dzs := writeDzs(t, "##BB:SP_MODEL=128", "play \"a\"")
	if _, _, err := CompileFile(dzs, nil, nil); err != nil {
		t.Fatalf("SP_MODEL=128 with PLAY: %v", err)
	}
	if _, _, err := CompileFile(writeDzs(t, "play \"a\""), nil, nil); err == nil {
		t.Fatal("PLAY must be rejected on the default 48K model")
	}
}

func TestTokenizeFalseAndDeleteAndExport(t *testing.T) {
	dzs := writeDzs(t, "##BB:TK_TOKENIZE=false", "print 1")
	azs, tap, err := CompileFile(dzs, nil, nil)
	if err != nil || tap != "" || !fileExists(azs) {
		t.Fatalf("azs=%q tap=%q err=%v: want only the listing", azs, tap, err)
	}

	dzs = writeDzs(t, "##BB:TK_DEL_ASCII=true", "##BB:EXPORT_FILE=exported", "print 1")
	azs, tap, err = CompileFile(dzs, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fileExists(azs) || !fileExists(tap) || filepath.Base(tap) != "exported.tap" {
		t.Errorf("azs exists=%v tap=%q: want exported.tap kept and the listing deleted", fileExists(azs), tap)
	}
}

func TestEmRunWithoutTokenizationConflicts(t *testing.T) {
	dzs := writeDzs(t, "##BB:EM_RUN=true", "##BB:TK_TOKENIZE=false", "print 1")
	if _, _, err := CompileFile(dzs, nil, nil); err == nil || !strings.Contains(err.Error(), "EM_RUN requires tokenization") {
		t.Fatalf("err = %v", err)
	}
}
