package msx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// resolveCompiledAsmArg validates a `[MACRONAME]("file.asm")` macro
// call's one argument and resolves it to the companion .bin a prior
// `compile file.asm` must already have produced - the shared shape
// behind both [INCBLOAD] (Fase 5) and [INCDATA] (Fase 6): a single
// quoted .asm filename, resolved relative to the MAIN file's own
// directory (same rule INCLUDE itself follows, ver resolveInclude),
// requiring the sibling .bin to already exist (neither macro ever
// shells out to asmsx itself - compiling the Assembly and compiling
// the BASIC stay two separate, already-existing steps).
func resolveCompiledAsmArg(ctx *core.CompileContext, macroName string, args []core.Token) (asmPath, binPath string, nameTok core.Token, err error) {
	if len(args) != 1 || args[0].Kind != core.KindString {
		pos := core.Position{}
		if len(args) > 0 {
			pos = args[0].Pos
		}
		return "", "", core.Token{}, core.Diagnostic{
			Severity: core.SeverityError,
			Message: fmt.Sprintf(
				`%s espera um único nome de arquivo .asm entre aspas, ex.: [%s]("rotina.asm")`,
				macroName, macroName,
			),
			Pos: &pos,
		}
	}
	nameTok = args[0]

	asmRelPath := strings.TrimSpace(strings.Trim(nameTok.String(), `"`))
	if asmRelPath == "" || !strings.EqualFold(filepath.Ext(asmRelPath), ".asm") {
		return "", "", nameTok, core.Diagnostic{
			Severity: core.SeverityError,
			Message:  fmt.Sprintf("%s espera um arquivo .asm: %s", macroName, nameTok.String()),
			Pos:      &nameTok.Pos,
		}
	}

	asmPath = asmRelPath
	if !filepath.IsAbs(asmPath) && len(ctx.IncludeStack) > 0 {
		asmPath = filepath.Join(filepath.Dir(ctx.IncludeStack[0]), asmPath)
	}

	binPath = strings.TrimSuffix(asmPath, filepath.Ext(asmPath)) + ".bin"
	if _, statErr := os.Stat(binPath); statErr != nil {
		return "", "", nameTok, core.Diagnostic{
			Severity: core.SeverityError,
			Message: fmt.Sprintf(
				"%s: %s não foi encontrado - compile %s com o asmsx antes de compilar este programa",
				macroName, filepath.Base(binPath), filepath.Base(asmPath),
			),
			Pos: &nameTok.Pos,
		}
	}
	return asmPath, binPath, nameTok, nil
}

// readBasicBinHeader reads the 7-byte header asmsx writes for the
// ".BASIC" directive's output (resource/asMSX/src/dura.y: 0xFE, then
// start/end/exec addresses, each little-endian 16-bit - confirmed
// reading the `rom_type == BASIC` branch right before the binary's
// own bytes get written) and returns the payload: everything after
// that header, the routine's own machine code. end is returned but
// unused by every caller so far (asmsx itself never relies on it
// either - the payload's own length already tells the real story).
func readBasicBinHeader(binPath string) (start, end, exec int, payload []byte, err error) {
	raw, err := os.ReadFile(binPath)
	if err != nil {
		return 0, 0, 0, nil, err
	}
	if len(raw) < 7 || raw[0] != 0xFE {
		return 0, 0, 0, nil, fmt.Errorf(
			"%s não tem o cabeçalho MSX-BASIC (0xFE) - compile o .asm com a diretiva .BASIC",
			filepath.Base(binPath),
		)
	}
	start = int(raw[1]) | int(raw[2])<<8
	end = int(raw[3]) | int(raw[4])<<8
	exec = int(raw[5]) | int(raw[6])<<8
	payload = raw[7:]
	return start, end, exec, payload, nil
}
