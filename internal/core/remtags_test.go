package core

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadRemtagsText(t *testing.T) {
	text := "## comment\r\n##BB:bas2rom=true\r\n  ##BB:BAS2ROM_ARGS=-x --scc  \nprint 1 ##BB:ignored=1\n##BB:export_file=\n"
	tags := ReadRemtagsText(text)

	if got := tags["BAS2ROM"]; got != "true" {
		t.Errorf("BAS2ROM = %q, want %q (names are upper-cased)", got, "true")
	}
	if got := tags["BAS2ROM_ARGS"]; got != "-x --scc" {
		t.Errorf("BAS2ROM_ARGS = %q, want trimmed %q", got, "-x --scc")
	}
	if v, ok := tags["EXPORT_FILE"]; !ok || v != "" {
		t.Errorf("EXPORT_FILE = %q, %v; want present and empty", v, ok)
	}
	if _, ok := tags["IGNORED"]; ok {
		t.Error("a remtag after code on the same line must not count (the original only matches whole lines)")
	}
}

func TestBas2RomRequested(t *testing.T) {
	cases := map[string]bool{
		"##BB:BAS2ROM=true\nprint 1":            true,
		"##BB:bas2rom=TRUE":                     true,
		"##BB:BAS2ROM=false":                    false,
		"##BB:BAS2ROM=":                         false,
		"print 1":                               false,
		"## BB:BAS2ROM=true":                    false,
		"##BB:BAS2ROM=true\n##BB:BAS2ROM=false": false,
	}
	for text, want := range cases {
		if got := Bas2RomRequested(text); got != want {
			t.Errorf("Bas2RomRequested(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestApplyRemtagsSetsEverySupportedSetting(t *testing.T) {
	settings := &CompileSettings{}
	err := ApplyRemtags(settings, map[string]string{
		"BAS2ROM": "True", "BAS2ROM_ARGS": "-8", "EXPORT_FILE": "out/x.amx",
		"TK_TOKENIZE": "false", "TK_DEL_ASCII": "TRUE", "SP_MODEL": "128",
		"TK_NAME": "GAME", "TK_FORMAT": "TZX", "TK_AUTORUN": "10",
		"EM_RUN": "true", "EM_SETTING": "s.xml", "EM_MACHINE": "Sony", "EM_EXTENSION": "fmpac:extb",
		"EM_NOTHROTTLE": "true", "EM_PATH": `C:\e.exe`,
	})
	if err != nil {
		t.Fatalf("ApplyRemtags: %v", err)
	}
	if !settings.Bas2Rom || settings.Bas2RomArgs != "-8" || settings.ExportFile != "out/x.amx" ||
		settings.Tokenize == nil || *settings.Tokenize || !settings.DeleteAscii ||
		settings.SpectrumModel != "128" || settings.TapeName != "GAME" || settings.TapeFormat != "tzx" ||
		settings.AutorunLine == nil || *settings.AutorunLine != 10 ||
		!settings.EmRun || settings.EmSetting != "s.xml" || settings.EmMachine != "Sony" ||
		settings.EmExtension != "fmpac:extb" || !settings.EmNoThrottle || settings.EmPath != `C:\e.exe` {
		t.Fatalf("settings = %+v", settings)
	}
}

func TestApplyRemtagsEmptyValueKeepsTheCurrentOne(t *testing.T) {
	on := true
	settings := &CompileSettings{Bas2Rom: true, Tokenize: &on, ExportFile: "keep"}
	if err := ApplyRemtags(settings, map[string]string{"BAS2ROM": "", "TK_TOKENIZE": "", "EXPORT_FILE": ""}); err != nil {
		t.Fatal(err)
	}
	if !settings.Bas2Rom || settings.Tokenize == nil || !*settings.Tokenize || settings.ExportFile != "keep" {
		t.Fatalf("empty remtags must not change anything, got %+v", settings)
	}
}

func TestApplyRemtagsRejectsBadValues(t *testing.T) {
	for _, tags := range []map[string]string{
		{"EM_RUN": "maybe"}, {"TK_TOKENIZE": "yes"}, {"SP_MODEL": "64"},
		{"TK_FORMAT": "wav"}, {"TK_AUTORUN": "10000"}, {"TK_AUTORUN": "x"},
	} {
		if err := ApplyRemtags(&CompileSettings{}, tags); err == nil {
			t.Errorf("ApplyRemtags(%v): want an error", tags)
		}
	}
}

func TestApplySourceRemtagsCopiesSettingsAndWarnsAboutUnknownAndUnsupported(t *testing.T) {
	lines := []Line{
		{Number: 1, Text: "##BB:BAS2ROM=true"},
		{Number: 2, Text: "##BB:nonsense=1"},
		{Number: 3, Text: "##BB:tk_list=16"},
		{Number: 4, Text: "##BB:em_monitor=true"},
		{Number: 5, Text: "##BB:tk_verbose=3"},
		{Number: 6, Text: "##BB:sp_model=48"},
	}
	var out bytes.Buffer
	logger := &Logger{Level: 2, Writer: &out}
	caller := &CompileSettings{}

	got, err := ApplySourceRemtags(caller, lines, logger, RemtagGroup{Program: "MSX", Tags: []Remtag{
		{"BAS2ROM", "x", "x"}, {"TK_LIST", "x", "x"}, {"EM_MONITOR", "x", "x"}, {"TK_VERBOSE", "x", "x"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Bas2Rom || caller.Bas2Rom {
		t.Error("remtags must land on a copy, never on the caller's settings")
	}
	if got.ListWidth != 16 {
		t.Errorf("ListWidth = %d, want 16 (TK_LIST is now a real, supported remtag)", got.ListWidth)
	}
	if !got.EmMonitor {
		t.Error("EmMonitor = false, want true (EM_MONITOR is now a real, supported remtag)")
	}
	log := out.String()
	for _, want := range []string{"Remtag not available: NONSENSE", "Remtag not supported yet: TK_VERBOSE", "Remtag not available: SP_MODEL"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %q:\n%s", want, log)
		}
	}
	if strings.Contains(log, "BAS2ROM") || strings.Contains(log, "TK_LIST") || strings.Contains(log, "EM_MONITOR") {
		t.Errorf("a known, supported remtag must not warn:\n%s", log)
	}
}

func TestApplySourceRemtagsHelpReturnsTheRemtagList(t *testing.T) {
	_, err := ApplySourceRemtags(&CompileSettings{}, []Line{{Text: "##BB:help=true"}}, nil,
		RemtagGroup{Program: "MSX Batoken", Tags: []Remtag{{"TK_TOKENIZE", "Tokenize the ASCII code.", "True or false"}}})
	var help *RemtagHelpError
	if !errors.As(err, &help) {
		t.Fatalf("err = %v, want *RemtagHelpError", err)
	}
	for _, want := range []string{"##BB:export_file=", "##BB:tk_tokenize=", "MSX Batoken", "Tokenize the ASCII code. (True or false)."} {
		if !strings.Contains(help.Text, want) {
			t.Errorf("help text lacks %q:\n%s", want, help.Text)
		}
	}
}

func TestExportPath(t *testing.T) {
	dir := filepath.Join("proj", "src")
	src := filepath.Join(dir, "game.dmx")
	cases := []struct{ export, want string }{
		{"", filepath.Join(dir, "game.amx")},
		{"saved", filepath.Join(dir, "saved.amx")},
		{"saved.bas", filepath.Join(dir, "saved.bas")},
		{"out/saved", filepath.Join(dir, "out", "saved.amx")},
		{"/out/saved", filepath.Join(dir, "out", "saved.amx")},
		{"out/", filepath.Join(dir, "out", "game.amx")},
	}
	for _, c := range cases {
		if got := ExportPath(src, c.export, ".amx"); got != c.want {
			t.Errorf("ExportPath(%q) = %q, want %q", c.export, got, c.want)
		}
	}
}
