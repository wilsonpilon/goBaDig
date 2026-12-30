package core

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// remtagPattern is badig_dignified.py's d_match_remtags
// (`^\s*##BB:([a-zA-Z_0-9]+)=(.*)$`, under re.I): a remtag is a
// whole-line "##" comment carrying a name=value pair that configures
// the compile from inside the source file itself, the highest-priority
// layer of the config system (ver CompileSettings). To every
// Lexer/Parser it is just a "##" comment (ver Lex) - extraction is
// this separate pass over the raw text, same split the original makes
// (support/badig_settings.py's read_remtags_from_code).
var remtagPattern = regexp.MustCompile(`(?i)^\s*##BB:([a-zA-Z_0-9]+)=(.*)$`)

// Remtag is one documented remtag: what `HELP=true` lists.
type Remtag struct {
	Name, Help, Metavar string
}

// RemtagGroup is the set of remtags one program (Badig itself, a
// tokenizer, an emulator, ...) exposes - the original's
// `remtags_desc[program]`.
type RemtagGroup struct {
	Program string
	Tags    []Remtag
}

// BadigRemtags are the remtags of the shared engine itself
// (support/badig_settings.py's self.remtags).
var BadigRemtags = RemtagGroup{Program: "Badig", Tags: []Remtag{
	{"EXPORT_FILE", "Custom name to save the file", "File_name"},
	{"ARGUMENTS", "Pass command line arguments inside the code", "arguments"},
	{"HELP", "Show all available remtags", "True or false"},
}}

// Remtag names this project acts on that the original does not have.
const (
	// RemtagBas2Rom ("##BB:BAS2ROM=true") switches an MSX source to
	// the MSXBAS2ROM dialect: its extra keywords are recognized and the
	// listing is compiled to a ROM by the external msxbas2rom instead
	// of being tokenized.
	RemtagBas2Rom = "BAS2ROM"
	// RemtagBas2RomArgs ("##BB:BAS2ROM_ARGS=-x --scc") passes extra
	// command-line arguments (ROM type etc.) to msxbas2rom.
	RemtagBas2RomArgs = "BAS2ROM_ARGS"
)

// unsupportedRemtags are real remtags of the original that this port
// recognizes (so they never trigger "not available") but cannot act on
// yet - using one logs a warning instead of silently doing nothing.
var unsupportedRemtags = map[string]string{
	"TK_VERBOSE": "the tokenizer has no verbosity levels of its own here (use VERBOSE_LEVEL)",
	"EM_MONITOR": "the emulator execution monitor is not ported",
	"EM_VERBOSE": "the emulator has no verbosity levels of its own here (use VERBOSE_LEVEL)",
}

// RemtagHelpError is returned by ApplySourceRemtags for "HELP=true":
// the original prints the remtag list and exits successfully
// (SystemExit(0)); here the text travels as an error so every caller
// (CLI, console, file manager) decides how to show it.
type RemtagHelpError struct{ Text string }

func (e *RemtagHelpError) Error() string { return e.Text }

// RemtagHelp mirrors show_remtag_help: a copy-paste list of every
// remtag, then each program's remtags with their descriptions.
func RemtagHelp(groups ...RemtagGroup) string {
	var b strings.Builder
	maxLen := 0
	for _, g := range groups {
		for _, t := range g.Tags {
			maxLen = max(maxLen, len(t.Name))
		}
	}
	b.WriteString("Available remtags.\n-- Format for copying to the code:\n")
	for _, g := range groups {
		for _, t := range g.Tags {
			fmt.Fprintf(&b, "##BB:%s=\n", strings.ToLower(t.Name))
		}
		b.WriteString("\n")
	}
	b.WriteString("-- By program:\n")
	for _, g := range groups {
		fmt.Fprintf(&b, " %s\n", g.Program)
		for _, t := range g.Tags {
			fmt.Fprintf(&b, "  - %-*s  %s (%s).\n", maxLen, t.Name, t.Help, t.Metavar)
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// ReadRemtags extracts every "##BB:name=value" remtag from lines.
// Names are upper-cased and values trimmed, like the original; a
// repeated name keeps its last value.
func ReadRemtags(lines []Line) map[string]string {
	tags := map[string]string{}
	for _, line := range lines {
		addRemtag(tags, line.Text)
	}
	return tags
}

// ReadRemtagsText is ReadRemtags over raw file/editor text.
func ReadRemtagsText(text string) map[string]string {
	tags := map[string]string{}
	if !strings.Contains(text, "##") {
		return tags
	}
	for _, line := range strings.Split(text, "\n") {
		addRemtag(tags, strings.TrimRight(line, "\r"))
	}
	return tags
}

func addRemtag(tags map[string]string, text string) {
	if m := remtagPattern.FindStringSubmatch(text); m != nil {
		tags[strings.ToUpper(m[1])] = strings.TrimSpace(m[2])
	}
}

// Bas2RomRequested reports whether text carries "##BB:BAS2ROM=true"
// (lenient, for live editor highlighting: a malformed value is just
// "no").
func Bas2RomRequested(text string) bool {
	return strings.EqualFold(ReadRemtagsText(text)[RemtagBas2Rom], "true")
}

// remtagBool is the original's str2bol for remtags: "" keeps the
// current value, true/false (any case) set it, anything else is an
// error.
func remtagBool(name, value string, current bool) (bool, error) {
	switch strings.ToUpper(value) {
	case "":
		return current, nil
	case "TRUE":
		return true, nil
	case "FALSE":
		return false, nil
	}
	return current, fmt.Errorf("remtag must be true or false: %s = %s", strings.ToLower(name), value)
}

// ApplyRemtags overlays the remtags this project understands onto
// settings - the last config layer, so they win over the persisted
// options and any CLI flag. Which dialect then acts on each setting is
// that dialect's own business (SP_MODEL means nothing to MSX). An
// invalid value is an error, like the original's level-1 log.
func ApplyRemtags(settings *CompileSettings, tags map[string]string) error {
	var err error
	setBool := func(name string, target *bool) {
		if v, ok := tags[name]; ok && err == nil {
			*target, err = remtagBool(name, v, *target)
		}
	}
	setString := func(name string, target *string) {
		if v, ok := tags[name]; ok && v != "" {
			*target = v
		}
	}

	setBool(RemtagBas2Rom, &settings.Bas2Rom)
	setBool("TK_DEL_ASCII", &settings.DeleteAscii)
	setBool("EM_RUN", &settings.EmRun)
	setBool("EM_NOTHROTTLE", &settings.EmNoThrottle)
	if err != nil {
		return err
	}
	if v, ok := tags["TK_TOKENIZE"]; ok && v != "" {
		on, berr := remtagBool("TK_TOKENIZE", v, true)
		if berr != nil {
			return berr
		}
		settings.Tokenize = &on
	}

	setString(RemtagBas2RomArgs, &settings.Bas2RomArgs)
	setString("EXPORT_FILE", &settings.ExportFile)
	setString("TK_NAME", &settings.TapeName)
	setString("EM_SETTING", &settings.EmSetting)
	setString("EM_MACHINE", &settings.EmMachine)
	setString("EM_EXTENSION", &settings.EmExtension)
	setString("EM_PATH", &settings.EmPath)

	if v := tags["SP_MODEL"]; v != "" {
		if v != "48" && v != "128" {
			return fmt.Errorf("remtag sp_model must be 48 or 128: %s", v)
		}
		settings.SpectrumModel = v
	}
	if v := strings.ToLower(tags["TK_FORMAT"]); v != "" {
		switch v {
		case "tap", "tzx", "both", "z80", "sna", "all":
			settings.TapeFormat = v
		default:
			return fmt.Errorf("remtag tk_format must be tap, tzx, both, z80, sna or all: %s", v)
		}
	}
	if v := tags["TK_LIST"]; v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil {
			return fmt.Errorf("remtag tk_list must be a number of bytes per row (0 disables): %s", v)
		}
		settings.ListWidth = n
	}
	if v := tags["TK_AUTORUN"]; v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n < -1 || n > 9999 {
			return fmt.Errorf("remtag tk_autorun must be -1 or a line within 0..9999: %s", v)
		}
		settings.AutorunLine = &n
	}
	return nil
}

// ApplySourceRemtags is what every platform's CompileFile runs right
// after loading its source: read the remtags, warn (VERBOSE_LEVEL 2,
// like the original) about unknown ones and about real ones this port
// cannot act on yet, honor HELP=true by returning a *RemtagHelpError,
// and return a COPY of settings with the remtags applied - the
// caller's own (possibly shared) settings are never modified. groups
// are the remtags valid for that dialect (BadigRemtags is always
// included).
func ApplySourceRemtags(settings *CompileSettings, lines []Line, logger *Logger, groups ...RemtagGroup) (*CompileSettings, error) {
	tags := ReadRemtags(lines)
	groups = append([]RemtagGroup{BadigRemtags}, groups...)

	known := map[string]bool{}
	for _, g := range groups {
		for _, t := range g.Tags {
			known[t.Name] = true
		}
	}
	names := make([]string, 0, len(tags))
	for name := range tags {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		reason, unsupported := unsupportedRemtags[name]
		switch {
		case unsupported && known[name]:
			logger.Log(2, "Remtag not supported yet: %s (%s)", name, reason)
		case !known[name]:
			logger.Log(2, "Remtag not available: %s", name)
		}
	}

	help, err := remtagBool("HELP", tags["HELP"], false)
	if err != nil {
		return nil, err
	}
	if help {
		return nil, &RemtagHelpError{Text: RemtagHelp(groups...)}
	}

	own := *settings
	if err := ApplyRemtags(&own, tags); err != nil {
		return nil, err
	}
	return &own, nil
}

// ExportPath mirrors support/badig_settings.py's new_save_file: where
// EXPORT_FILE says the ASCII listing goes. A relative name (a leading
// slash is stripped, as the original does) resolves against
// sourcePath's own directory; a trailing slash means a directory only
// (the source's base name is kept); a name with no extension gets
// asciiExt.
func ExportPath(sourcePath, exportFile, asciiExt string) string {
	loadDir := filepath.Dir(sourcePath)
	loadName := strings.TrimSuffix(filepath.Base(sourcePath), filepath.Ext(sourcePath))

	var path string
	if exportFile == "" {
		path = filepath.Join(loadDir, loadName)
	} else {
		saveDir, saveFile := filepath.Dir(exportFile), filepath.Base(exportFile)
		if strings.HasSuffix(exportFile, `\`) || strings.HasSuffix(exportFile, "/") {
			saveDir, saveFile = exportFile, loadName
		}
		saveDir = strings.TrimLeft(saveDir, `\/`)
		if saveDir == "." {
			saveDir = ""
		}
		if !filepath.IsAbs(saveDir) {
			saveDir = filepath.Join(loadDir, saveDir)
		}
		path = filepath.Join(saveDir, saveFile)
	}
	if filepath.Ext(path) == "" {
		path += asciiExt
	}
	return path
}
