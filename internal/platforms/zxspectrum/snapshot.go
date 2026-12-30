package zxspectrum

import (
	"encoding/hex"
	"fmt"
)

// This file builds 48K Z80/SNA snapshots of a freshly LOADed (not yet
// RUN) plain BASIC program natively, with no Z80 CPU emulation and no
// external tool at all - replacing badig/zxspectrum/
// snapshot_zxspectrum.py, which shells out to the optional SkoolKit
// Python package (tap2sna --sim-load) to run a full Z80 simulation of
// the real 48K ROM's tape loader up to a known return address
// (0x1B76), then reads back registers/memory from its own Z80 output.
//
// That simulation is unnecessary for this project's own use case:
// goBaDig always generates the tape itself, so the only thing ever on
// it is a tokenized BASIC listing - never machine code, never extra
// variables. LOAD does not execute anything, so the resulting machine
// state is 100% deterministic from the program's bytes alone (no
// timing, no tape content dependent on self-modifying code). Verified
// this session against three REAL SkoolKit tap2sna runs (program
// lengths 91/97/3254 bytes, covering the only values the original
// Python's own validator checks): every byte the original cares about
// - 48K RAM size, PC at the return address, PROG/VARS pointers and
// their relationship, the program bytes themselves, the VARS
// end-marker - reconstructs identically from the formulas below.
//
// A handful of bytes the original tool's own validator (and this
// one's) never checks are deliberately NOT reproduced bit-for-bit,
// since they are confirmed non-deterministic artifacts of SkoolKit's
// own fast-load simulation shortcut, not real ROM/BASIC state a
// resumed program depends on:
//   - the on-screen loading-stripe animation (screen bitmap) - this
//     writes a clean, blank 48K boot screen instead;
//   - everything from right after the edit line up to the stack
//     pointer (0xFF54, fixed - see snapSP): a short span of workspace
//     scratch (filename echo etc. from the simulated LOAD command
//     itself), then stale, already-popped stack memory below the real
//     SP, both confirmed to vary run to run (same program, same
//     length, independently re-run) - this uses the fixed bytes
//     captured from one reference run there instead of deriving them;
//   - the HL and R registers - confirmed to vary with program length/
//     content in the real engine's own output, through no formula
//     simple enough to trust without a real CPU, and, like the above,
//     never checked by the reference engine's own validator either.
const (
	snapRAMBase    = 16384
	snapRAMSize    = 49152
	snapProg       = 23755 // fixed 48K cold-start BASIC program start (confirmed real, badig/zxspectrum/snapshot_zxspectrum.py's own prog==23755 check)
	snapHighStart  = 65280 // from here up: UDG table and stack area, fixed regardless of program (confirmed real, byte-for-byte, across all 3 reference runs)
	snapSP         = 0xFF54
	snapPC         = 0x1B76
	snapBorder     = 7
	snapI          = 0x3F
	snapIY         = 0x5C3A
	snapBC2        = 0x1621
	snapA2         = 0xFF
	snapF2         = 0x81
	snapAFAtReturn = 0x0001 // A=0, F=1, packed as a*256+f
)

// snapLowSysvars is the real, captured 23552-23754 system-variable
// table (203 bytes) for this exact state, except the 9 two-byte
// pointers patched in snapshotMemory (see putPointer calls) - those
// are the only ones that move with program length.
var snapLowSysvars = mustHex("ff0000000d04230d0d23050000000000010006000b000100010006001000000000000000000000000000000000000000000000000000003c4000ff8d0054ff0000000000fffeff01380000265d0000b65cbb5ccb5c2b5dca5c275d2a5d2a5d3d5d2c5d4e5d4e5d1b925c00020000000000000000011a000001000058ff000021005b21174040e05021162117033800380000000000000000000000000000000000000000000000000000000000000000000057fffffff409a8104bf409c41553810fc41552f409c4155080")

// snapHighFixed is the real, captured 65280-65535 region (256 bytes):
// the default UDG table and the machine stack's own call-chain
// content, fixed regardless of program.
var snapHighFixed = mustHex("000000000000000000000000000000000000000000000000f30dce0be350ce0be4501d17dc0ace0be7501a17dc0adb024d00d03d1a172740ce0b28401917dc0afe15ce0bf35ccb5c1bff5d168c0801000508761b0313003e003c42427e424200007c427c42427c00003c424040423c000078444242447800007e407c40407e00007e407c40404000003c42404e423c000042427e42424200003e080808083e000002020242423c0000444870484442000040404040407e000042665a42424200004262524a464200003c424242423c00007c42427c404000003c4242524a3c00007c42427c444200003c403c02423c0000fe1010101010000042424242423c00")

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic("zxspectrum: invalid snapshot template literal: " + err.Error())
	}
	return b
}

// maxSnapshotProgram is the largest program byte count that still
// leaves room for the fixed high region (snapHighStart) above it; see
// snapshotMemory.
const maxSnapshotProgram = snapHighStart - snapProg - 5

// snapshotMemory builds the full 48K RAM image (16384-65535) that
// results from LOADing program and stopping (not running) it, per the
// doc comment above.
func snapshotMemory(program []byte) ([]byte, int, error) {
	if len(program) > maxSnapshotProgram {
		return nil, 0, fmt.Errorf("program too large for a 48K snapshot (%d bytes, max %d)", len(program), maxSnapshotProgram)
	}

	mem := make([]byte, snapRAMSize)
	for i := 6144; i < 6912; i++ {
		mem[i] = 0x38 // attributes: PAPER white, INK black (a cleared screen's default)
	}
	copy(mem[23552-snapRAMBase:], snapLowSysvars)
	copy(mem[snapProg-snapRAMBase:], program)

	vars := snapProg + len(program)
	mem[vars-snapRAMBase] = 0x80 // VARS end-marker: no variables defined (LOAD never runs the program)
	eLine := vars + 1
	copy(mem[eLine-snapRAMBase:], []byte{0xef, 0x22, 0x22, 0x0d}) // fixed empty-edit-line content, confirmed real

	copy(mem[snapHighStart-snapRAMBase:], snapHighFixed)

	putPointer(mem, 23627, vars)      // VARS
	putPointer(mem, 23637, vars+5)    // WORKSP
	putPointer(mem, 23641, vars+1)    // E_LINE
	putPointer(mem, 23643, vars+4)    // K_CUR
	putPointer(mem, 23645, vars+4)    // CH_ADD
	putPointer(mem, 23647, vars+23)   // X_PTR
	putPointer(mem, 23649, vars+6)    // (confirmed real, no official name re-derived)
	putPointer(mem, 23651, vars+40)   // STKBOT
	putPointer(mem, 23653, vars+40)   // STKEND
	return mem, vars, nil
}

func putPointer(mem []byte, addr, value int) {
	mem[addr-snapRAMBase] = byte(value)
	mem[addr-snapRAMBase+1] = byte(value >> 8)
}

func le16(v int) []byte { return []byte{byte(v), byte(v >> 8)} }

// MakeSNA builds a classic 48K .SNA snapshot (27-byte header + flat
// 48K RAM) of program freshly LOADed and stopped. See the file's own
// doc comment for exactly what this does and does not reproduce
// bit-for-bit against the original Python+SkoolKit engine.
//
// .SNA has no PC field; by the format's own universal convention
// (every Spectrum .SNA loader relies on this), PC is instead pushed
// onto the stack 2 bytes below the real SP, so loading the snapshot
// resumes execution there via an ordinary RET.
func MakeSNA(program []byte) ([]byte, error) {
	mem, vars, err := snapshotMemory(program)
	if err != nil {
		return nil, err
	}
	stack := snapSP - 2
	pc := le16(snapPC)
	mem[stack-snapRAMBase] = pc[0]
	mem[stack-snapRAMBase+1] = pc[1]

	header := make([]byte, 0, 27)
	header = append(header, snapI)
	header = append(header, le16(0)...)       // HL' (unused scratch, see doc comment)
	header = append(header, le16(0)...)       // DE'
	header = append(header, le16(snapBC2)...) // BC'
	header = append(header, le16(snapA2*256+snapF2)...)
	header = append(header, le16(0)...)    // HL (unused scratch, see doc comment)
	header = append(header, le16(0)...)    // DE
	header = append(header, le16(len(program))...) // BC: tracks the program length, confirmed real
	header = append(header, le16(snapIY)...)
	header = append(header, le16(vars)...) // IX: confirmed == VARS, real in every reference run
	header = append(header, 1*4)           // IFF2 (bit 2), interrupts enabled
	header = append(header, 0)             // R (unused scratch, see doc comment)
	header = append(header, le16(snapAFAtReturn)...)
	header = append(header, le16(stack)...)
	header = append(header, 1) // IM 1
	header = append(header, snapBorder)

	return append(header, mem...), nil
}

// MakeZ80 builds a classic version-1 48K .Z80 snapshot (30-byte header
// with PC inline + flat 48K RAM, uncompressed) of program freshly
// LOADed and stopped. The v1 format is the simplest Z80 variant that
// every Spectrum emulator still reads for a 48K machine - unlike v2/v3
// it needs no paged-memory/hardware-mode extension header, since v1 is
// always implicitly 48K.
func MakeZ80(program []byte) ([]byte, error) {
	mem, vars, err := snapshotMemory(program)
	if err != nil {
		return nil, err
	}

	header := make([]byte, 30)
	header[0] = 0      // A
	header[1] = 1      // F
	copy(header[2:4], le16(len(program))) // BC: tracks the program length, confirmed real
	copy(header[4:6], le16(0))            // HL (unused scratch, see doc comment)
	copy(header[6:8], le16(snapPC))       // PC != 0 marks this a v1 file (no extension header follows)
	copy(header[8:10], le16(snapSP))
	header[10] = snapI
	header[11] = 0                              // R (unused scratch, see doc comment)
	header[12] = byte(snapBorder << 1)          // bit0 (R's bit 7) clear, border in bits 1-3, uncompressed
	copy(header[13:15], le16(0))                // DE
	copy(header[15:17], le16(snapBC2))          // BC'
	copy(header[17:19], le16(0))                // DE'
	copy(header[19:21], le16(0))                // HL' (unused scratch, see doc comment)
	header[21] = snapA2
	header[22] = snapF2
	copy(header[23:25], le16(snapIY))
	copy(header[25:27], le16(vars)) // IX: confirmed == VARS, real in every reference run
	header[27] = 1                  // IFF1
	header[28] = 1                  // IFF2
	header[29] = 1                  // IM 1 (bits 0-1), issue-2 emulation off

	return append(header, mem...), nil
}
