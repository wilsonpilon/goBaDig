package msx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// incfileBytesPerLine mirrors incdataBytesPerLine (incdata.go) and the
// user's own msxIDE reference implementation (CompilerBuildAsmIncFile,
// src/compiler.bas) - purely cosmetic (asmsx has no per-line length
// limit on a source file), kept the same for familiarity between the
// two.
const incfileBytesPerLine = 8

// BuildIncFile is the third and last of the asMSX bridge's 3
// historical formats (BLOAD direto -> [INCBLOAD], Fase 5; DATA/READ/
// POKE embutido -> [INCDATA], Fase 6; this one, the ".inc reusável" -
// also Fase 6, via the "incfile" command/console verb rather than a
// Dignified macro, since it has nothing to do with BASIC at all: it
// reads one compiled .asm's own .bin and writes a sibling .inc with
// its bytes as asMSX "defb" lines, ready for a DIFFERENT .asm to pull
// in with its own ".INCLUDE "file.inc"" directive - reusing a compiled
// routine's machine code without recompiling its source, or without
// needing to know asmsx's own ".INCBIN "file.bin" SKIP 7" incantation
// to skip past an MSX-BASIC header by hand.
//
// Requires asmPath's companion .bin to already exist (same "artifacts
// only, never compiles anything itself" rule as [INCBLOAD]/
// [INCDATA]). If the .bin carries the MSX-BASIC header asmsx writes
// for the ".BASIC" directive (0xFE, ver readBasicBinHeader), it is
// stripped first, so the .inc holds only the routine's own bytes; a
// .bin with no such header (compiled without ".BASIC" - reasonable
// for a routine that only ever existed to be reused this way, never
// BLOADed directly) is used exactly as it is.
func BuildIncFile(asmPath string) (string, error) {
	binPath := strings.TrimSuffix(asmPath, filepath.Ext(asmPath)) + ".bin"
	raw, err := os.ReadFile(binPath)
	if err != nil {
		return "", fmt.Errorf(
			"incfile: %s não foi encontrado - compile %s com o asmsx antes",
			filepath.Base(binPath), filepath.Base(asmPath),
		)
	}

	payload := raw
	if len(raw) >= 7 && raw[0] == 0xFE {
		payload = raw[7:]
	}
	if len(payload) == 0 {
		return "", fmt.Errorf("incfile: %s não tem conteúdo (além do cabeçalho MSX-BASIC, se houver)", filepath.Base(binPath))
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s:\n", sanitizeIncLabel(strings.TrimSuffix(filepath.Base(asmPath), filepath.Ext(asmPath))))
	for start := 0; start < len(payload); start += incfileBytesPerLine {
		end := min(start+incfileBytesPerLine, len(payload))
		b.WriteString("    defb ")
		for i, by := range payload[start:end] {
			if i > 0 {
				b.WriteString(",")
			}
			fmt.Fprintf(&b, "0%02Xh", by)
		}
		b.WriteString("\n")
	}

	incPath := strings.TrimSuffix(asmPath, filepath.Ext(asmPath)) + ".inc"
	if err := os.WriteFile(incPath, []byte(b.String()), 0o644); err != nil {
		return "", fmt.Errorf("incfile: não foi possível escrever %s: %w", filepath.Base(incPath), err)
	}
	return incPath, nil
}

// sanitizeIncLabel turns name into a valid asMSX label (asmsx.md
// section 2.2: starts with a letter or "_", the rest letters/digits/
// "_") - a source filename's own base name is usually already valid,
// but this guards against anything that isn't (a leading digit, a
// hyphen, etc.) rather than handing asmsx an .inc it would reject.
func sanitizeIncLabel(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}
	label := b.String()
	if label == "" || (label[0] >= '0' && label[0] <= '9') {
		label = "_" + label
	}
	return label
}
