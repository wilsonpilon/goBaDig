package zx81

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeDzx(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "game.dzx")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")+"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestRemtagsExportTokenizeAndDeleteAscii(t *testing.T) {
	azx, p, err := CompileFile(writeDzx(t, "##BB:EXPORT_FILE=exported", "print 1"), nil, nil)
	if err != nil || filepath.Base(azx) != "exported.azx" || filepath.Base(p) != "exported.p" {
		t.Fatalf("azx=%q p=%q err=%v", azx, p, err)
	}

	azx, p, err = CompileFile(writeDzx(t, "##BB:TK_TOKENIZE=false", "print 1"), nil, nil)
	if err != nil || p != "" || !fileExists(azx) {
		t.Fatalf("azx=%q p=%q err=%v: want only the listing", azx, p, err)
	}
	if _, _, err := BuildForRun(writeDzx(t, "##BB:TK_TOKENIZE=false", "print 1")); err == nil {
		t.Error("BuildForRun with nothing tokenized must fail")
	}

	azx, p, err = CompileFile(writeDzx(t, "##BB:TK_DEL_ASCII=true", "print 1"), nil, nil)
	if err != nil || fileExists(azx) || !fileExists(p) {
		t.Fatalf("azx exists=%v p=%q err=%v: want the .p kept and the listing deleted", fileExists(azx), p, err)
	}
}

func TestInvalidRemtagValueFailsTheCompile(t *testing.T) {
	if _, _, err := CompileFile(writeDzx(t, "##BB:EM_RUN=sometimes", "print 1"), nil, nil); err == nil {
		t.Fatal("want an error for a non-boolean EM_RUN")
	}
}
