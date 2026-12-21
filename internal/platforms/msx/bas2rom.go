package msx

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

// MSXBAS2ROM (https://github.com/amaurycarvalho/msxbas2rom) is an
// external compiler that turns an ASCII MSX-BASIC listing into a ROM.
// Its language has keywords the original MSX-BASIC lacks (PLYPLAY,
// TILE, WRTVRAM, ...), so a source opts in with the
// "##BB:BAS2ROM=true" remtag (core.RemtagBas2Rom): the lexer then
// recognizes those keywords and CompileFile stops at the ASCII listing
// (.amx) and runs msxbas2rom on it instead of tokenizing.
//
// The word lists are distilled from resource/msxbas2rom's
// src/domain/lexer/lexeme.cpp (keywords/functions/booleanOps), minus
// everything the plain MSX lexer already knows and minus INCLUDE (the
// Dignified INCLUDE keeps its own meaning) and "_" (a Dignified
// separator).
var (
	bas2romInstructions = []string{
		"ADJUST", "APPEND", "CLRSCR", "CLRKEY", "DISSCR", "ENASCR", "FILE",
		"FLIP", "FONT", "FROM", "HITBOX", "IDATA", "IPOKE", "IREAD",
		"IRESTORE", "KANJI", "KEYCLKOFF", "MUTE", "PAGE", "PASTE", "PATTERN",
		"PAUSE", "PLYLOAD", "PLYLOOP", "PLYMUTE", "PLYPLAY", "PLYREPLAY",
		"PLYSOUND", "PLYSONG", "PROMPT", "PT3LOAD", "PT3LOOP", "PT3MUTE",
		"PT3PLAY", "PT3REPLAY", "RANDOMIZE", "RAMTORAM", "RAMTOVRAM", "REDIM",
		"ROTATE", "RSCTORAM", "RUNASM", "RUNBAS", "SCROLL", "SEED", "SETFNT",
		"TEXT", "TILES", "TITLE", "TPRESET", "TPSET", "UPDFNTCLR", "VIDEO",
		"VRAMTORAM", "WRTCHR", "WRTCLR", "WRTFNT", "WRTSCR", "WRTSPRATR",
		"WRTSPRCLR", "WRTSPRPAT", "WRTVRAM",
		// CMD subcommands the compiler's reference documents but its
		// keyword table (lexeme.cpp) does not list.
		"CLIP", "MTF", "WRTSPR",
	}
	bas2romFunctions = []string{
		"COLLISION", "DATE", "DBL", "HEAP", "INKEY", "IPEEK", "MAKER", "MSX",
		"NTSC", "PLYSTATUS", "PSG", "RESOURCE", "RESOURCESIZE", "SNG", "TILE",
		"TURBO", "USING$",
	}
	bas2romOperators = []string{"SHL", "SHR", "TAND", "TOR", "TXOR"}

	bas2romKinds = buildBas2RomKinds()
)

func buildBas2RomKinds() map[string]core.TokenKind {
	kinds := make(map[string]core.TokenKind)
	for _, w := range bas2romInstructions {
		kinds[w] = KindInstruction
	}
	for _, w := range bas2romFunctions {
		kinds[w] = KindFunction
	}
	for _, w := range bas2romOperators {
		kinds[w] = KindOperator
	}
	return kinds
}

// Bas2RomKeywords returns every extra word recognized under
// "##BB:BAS2ROM=true", sorted - shared with the editor's highlighting
// and autocomplete so they never drift from the compiler's lexer.
func Bas2RomKeywords() []string {
	words := make([]string, 0, len(bas2romKinds))
	for w := range bas2romKinds {
		words = append(words, w)
	}
	sort.Strings(words)
	return words
}

// Bas2RomFunctionNames is the subset of Bas2RomKeywords that are
// function-like words (for highlighting).
func Bas2RomFunctionNames() []string {
	return append([]string(nil), bas2romFunctions...)
}

func bas2romEnabled(ctx *core.CompileContext) bool {
	return ctx != nil && ctx.Settings != nil && ctx.Settings.Bas2Rom
}

// ExtraReservedKeywords implements core.ContextualVocabulary.
func (description) ExtraReservedKeywords(ctx *core.CompileContext) []string {
	if !bas2romEnabled(ctx) {
		return nil
	}
	return Bas2RomKeywords()
}

const bas2romExeBase = "msxbas2rom"

func bas2romExeName() string {
	if runtime.GOOS == "windows" {
		return bas2romExeBase + ".exe"
	}
	return bas2romExeBase
}

// Bas2RomBinDir is where goBaDig keeps its own copy of msxbas2rom:
// "bin" next to the goBaDig executable.
func Bas2RomBinDir() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate goBaDig executable: %w", err)
	}
	return filepath.Join(filepath.Dir(self), "bin"), nil
}

// persistedBas2RomPath reads the global BAS2ROM_PATH option for callers
// that compile without resolved settings (the emulator-run path passes
// nil, same as it ignores every other persisted option). Any failure
// just means "not configured".
func persistedBas2RomPath() string {
	store, err := config.OpenDefault()
	if err != nil {
		return ""
	}
	defer store.Close()
	value, err := store.GetOption(options.CategoryMSX, "BAS2ROM_PATH")
	if err != nil {
		return ""
	}
	return value
}

// ResolveBas2RomPath finds msxbas2rom: the configured BAS2ROM_PATH
// (the persisted option, if it points at an existing file), then
// bin/msxbas2rom(.exe) next to goBaDig, then PATH.
func ResolveBas2RomPath(configured string) (string, error) {
	if configured = strings.TrimSpace(configured); configured != "" {
		if info, err := os.Stat(configured); err == nil && !info.IsDir() {
			return configured, nil
		}
	}
	if dir, err := Bas2RomBinDir(); err == nil {
		local := filepath.Join(dir, bas2romExeName())
		if _, err := os.Stat(local); err == nil {
			return local, nil
		}
	}
	if path, err := exec.LookPath(bas2romExeBase); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("msxbas2rom not found: set the BAS2ROM_PATH option, or download it with \"goBaDig --install-bas2rom\" (it is saved to bin/%s next to goBaDig)", bas2romExeName())
}

// CompileBas2Rom runs msxbas2rom on amxPath (the ASCII listing) from
// its own directory, with args (split on whitespace) before the file
// name. romPath is the newest "<base>*.rom" the run produced - the
// ROM type chosen by args decides the exact name (e.g. "[ASCII8]").
// output is the compiler's captured console output; on failure it is
// also wrapped into err, since that is where line-numbered errors
// like "x.amx:2: ERROR: ..." appear.
func CompileBas2Rom(amxPath, exe, args string) (romPath, output string, err error) {
	dir := filepath.Dir(amxPath)
	start := time.Now().Add(-2 * time.Second)

	cmdArgs := append(strings.Fields(args), filepath.Base(amxPath))
	command := exec.Command(exe, cmdArgs...)
	command.Dir = dir
	raw, runErr := command.CombinedOutput()
	output = string(bytes.TrimSpace(raw))
	if runErr != nil {
		return "", output, fmt.Errorf("msxbas2rom: %w:\n%s", runErr, output)
	}

	base := strings.TrimSuffix(filepath.Base(amxPath), filepath.Ext(amxPath))
	// "<base>.rom" for a plain ROM, "<base>[ASCII8].rom" etc. for MegaROMs.
	matches, _ := filepath.Glob(filepath.Join(dir, escapeGlob(base)+".rom"))
	megaMatches, _ := filepath.Glob(filepath.Join(dir, escapeGlob(base)+"[[]*].rom"))
	matches = append(matches, megaMatches...)
	var newest time.Time
	for _, m := range matches {
		info, statErr := os.Stat(m)
		if statErr != nil || info.ModTime().Before(start) {
			continue
		}
		if romPath == "" || info.ModTime().After(newest) {
			romPath, newest = m, info.ModTime()
		}
	}
	if romPath == "" {
		return "", output, fmt.Errorf("msxbas2rom finished without error, but no ROM named %s*.rom was produced:\n%s", base, output)
	}
	return romPath, output, nil
}

func escapeGlob(s string) string {
	return strings.NewReplacer(`[`, `[[]`, `*`, `[*]`, `?`, `[?]`).Replace(s)
}
