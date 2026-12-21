package dialect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

func writeSource(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "prog.dmx")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestArgumentsRemtagAppliesOverridesToCopies(t *testing.T) {
	path := writeSource(t, "##BB:ARGUMENTS=--initial-line 100 --line-increment 5 --strip-spaces --convert-print print", "print 1")
	settings := msx.DefaultCompileSettings()
	parser := msx.NewParser()

	got, gotParser, gotReports, err := ApplyArgumentsRemtag(path, settings, parser, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.LineStart != 100 || got.LineStep != 5 || !got.StripSpaces || gotParser.ConvertPrint != "PRINT" || gotReports == nil {
		t.Errorf("settings = %+v, parser = %+v", got, gotParser)
	}
	if settings.LineStart != 10 || settings.StripSpaces || parser.ConvertPrint != "" {
		t.Error("the caller's settings/parser must not be modified")
	}
}

func TestArgumentsRemtagNeedsNothingWhenAbsent(t *testing.T) {
	path := writeSource(t, "print 1")
	settings := msx.DefaultCompileSettings()
	got, _, _, err := ApplyArgumentsRemtag(path, settings, nil, nil)
	if err != nil || got != settings {
		t.Fatalf("got %p (%v), want the very same settings back", got, err)
	}
}

func TestArgumentsRemtagRejectsUnknownArguments(t *testing.T) {
	path := writeSource(t, "##BB:ARGUMENTS=--initial-line 100 --bogus", "print 1")
	if _, _, _, err := ApplyArgumentsRemtag(path, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "--bogus") {
		t.Fatalf("err = %v, want the unsupported-argument error", err)
	}
}

func TestCompileByExtensionHonorsArgumentsAndRemtags(t *testing.T) {
	path := writeSource(t, "##BB:ARGUMENTS=--initial-line 100 --no-rem-header", "##BB:TK_TOKENIZE=false", "print 1")
	classic, binary, err := CompileByExtension(path, msx.DefaultCompileSettings(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	listing, _ := os.ReadFile(classic)
	if !strings.HasPrefix(string(listing), "100 print 1") || binary != "" {
		t.Errorf("listing = %q, binary = %q", listing, binary)
	}
}

func TestHelpRemtagSurfacesAsARemtagHelpError(t *testing.T) {
	path := writeSource(t, "##BB:HELP=true", "print 1")
	_, _, err := CompileByExtension(path, nil, nil, nil)
	if _, ok := err.(*core.RemtagHelpError); !ok {
		t.Fatalf("err = %v, want *core.RemtagHelpError", err)
	}
}
