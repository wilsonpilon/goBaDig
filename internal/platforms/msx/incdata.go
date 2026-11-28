package msx

import (
	"fmt"

	"github.com/wilsonpilon/goBaDig/internal/core"
)

// incdataBytesPerLine mirrors the user's own msxIDE reference
// implementation (CompilerBuildAsmDataLoader, src/compiler.bas) - 8
// bytes/line keeps every generated "data ..." line well under the
// classic listing's 256-character limit (core.maxLineLength) with
// plenty of room to spare.
const incdataBytesPerLine = 8

// expandIncdata is the Expand callback for the "[INCDATA]("file.asm")"
// Dignified macro (Fase 6 of the autocomplete+man/help+ASMSX plan, ver
// OUTLINE.md): the second of the asMSX bridge's 3 historical formats
// (the first, BLOAD direto, shipped as [INCBLOAD] in Fase 5) - embeds
// the compiled routine's own bytes directly into the .dmx via DATA/
// READ/POKE, so the generated program needs no companion .bin file at
// runtime at all (useful for tape/CAS distribution, or any case where
// shipping a second file alongside the program isn't practical).
//
// Reads ONLY the compiled .bin's own 7-byte MSX-BASIC header
// (readBasicBinHeader, asmartifact.go) for the start/exec addresses
// and the payload bytes - unlike [INCBLOAD], it never reads the .asm
// source text or a .sym file, since asmsx already resolved and baked
// both addresses into that header by the time the .bin exists.
// Requires the .asm to use the ".BASIC" directive (same requirement
// [INCBLOAD] has, undocumented there only because it reads the
// addresses from the source instead).
//
// Unlike msxIDE's own equivalent (which inserts a GOSUB at the top of
// the open document plus a labeled subroutine appended at its bottom -
// editing the user's BASIC source as a side effect of compiling the
// Assembly, the auto-insertion shape the user explicitly rejected in
// Fase 5's design question), this expands entirely INLINE at the
// macro's own call site: `RESTORE {@}` self-references its own line
// (resolved by core's pass4Numbering exactly like any other `{@}` in
// Dignified source, since this macro's returned tokens are spliced
// into the stream before that pass ever runs - ver pass1Dignified's
// position in Parse), so the DATA pointer always lands on this
// expansion's own data lines regardless of whatever DATA exists
// elsewhere in the program, with no separate label, GOSUB or RETURN
// needed at all.
func expandIncdata(ctx *core.CompileContext, args []core.Token) ([]core.Token, error) {
	_, binPath, nameTok, err := resolveCompiledAsmArg(ctx, "INCDATA", args)
	if err != nil {
		return nil, err
	}

	start, _, exec, payload, err := readBasicBinHeader(binPath)
	if err != nil {
		return nil, core.Diagnostic{
			Severity: core.SeverityError,
			Message:  fmt.Sprintf("INCDATA: %v", err),
			Pos:      &nameTok.Pos,
		}
	}
	if len(payload) == 0 {
		return nil, core.Diagnostic{
			Severity: core.SeverityError,
			Message:  fmt.Sprintf("INCDATA: %s não tem conteúdo após o cabeçalho MSX-BASIC", binPath),
			Pos:      &nameTok.Pos,
		}
	}

	pos := nameTok.Pos
	tok := func(kind core.TokenKind, value string) core.Token {
		return core.Token{Kind: kind, Value: value, Pos: pos}
	}

	toks := []core.Token{
		tok(KindJump, "restore"),
		tok(core.KindDignifiedSymbol, "{"),
		tok(core.KindDignifiedSymbol, "@"),
		tok(core.KindDignifiedSymbol, "}"),
		tok(KindSeparator, ":"),
		tok(KindInstruction, "for"),
		tok(core.KindIdentifier, "asmidx"),
		tok(KindSymbol, "="),
		tok(KindNumber, "0"),
		tok(KindInstruction, "to"),
		tok(KindNumber, fmt.Sprintf("%d", len(payload)-1)),
		tok(KindSeparator, ":"),
		tok(KindInstruction, "read"),
		tok(core.KindIdentifier, "asmbytehex$"),
		tok(KindSeparator, ":"),
		tok(KindInstruction, "poke"),
		tok(KindNumber, fmt.Sprintf("%d", start)),
		tok(KindSymbol, "+"),
		tok(core.KindIdentifier, "asmidx"),
		tok(KindSymbol, ","),
		tok(KindFunction, "val"),
		tok(KindSymbol, "("),
		tok(core.KindString, `"&h"`),
		tok(KindSymbol, "+"),
		tok(core.KindIdentifier, "asmbytehex$"),
		tok(KindSymbol, ")"),
		tok(KindSeparator, ":"),
		tok(KindInstruction, "next"),
		tok(core.KindIdentifier, "asmidx"),
		tok(KindSeparator, ":"),
		tok(KindInstruction, "defusr"),
		tok(KindSymbol, "="),
		tok(KindNumber, fmt.Sprintf("&H%X", exec)),
	}

	for chunkStart := 0; chunkStart < len(payload); chunkStart += incdataBytesPerLine {
		chunkEnd := min(chunkStart+incdataBytesPerLine, len(payload))
		toks = append(toks, tok(core.KindNewline, "\n"), tok(KindData, "data"))
		for i, b := range payload[chunkStart:chunkEnd] {
			if i > 0 {
				toks = append(toks, tok(KindSymbol, ","))
			}
			toks = append(toks, tok(core.KindSynthetic, fmt.Sprintf("%02X", b)))
		}
	}

	return toks, nil
}
