package zxspectrum

import (
	"os"
	"testing"
)

// TestSnapshotMemoryFormulas locks down every address formula derived
// against the real SkoolKit tap2sna engine this session (three real
// runs, program lengths 91/97/3254 bytes - see snapshot.go's own doc
// comment).
func TestSnapshotMemoryFormulas(t *testing.T) {
	program := make([]byte, 97)
	for i := range program {
		program[i] = byte(i)
	}
	mem, vars, err := snapshotMemory(program)
	if err != nil {
		t.Fatalf("snapshotMemory: %v", err)
	}
	if len(mem) != snapRAMSize {
		t.Fatalf("len(mem) = %d, want %d", len(mem), snapRAMSize)
	}
	if vars != snapProg+len(program) {
		t.Fatalf("vars = %d, want %d", vars, snapProg+len(program))
	}
	get16 := func(addr int) int {
		return int(mem[addr-snapRAMBase]) | int(mem[addr-snapRAMBase+1])<<8
	}
	for _, tc := range []struct {
		addr, want int
	}{
		{23627, vars},
		{23637, vars + 5},
		{23641, vars + 1},
		{23643, vars + 4},
		{23645, vars + 4},
		{23647, vars + 23},
		{23649, vars + 6},
		{23651, vars + 40},
		{23653, vars + 40},
	} {
		if got := get16(tc.addr); got != tc.want {
			t.Errorf("pointer at %d = %d, want %d", tc.addr, got, tc.want)
		}
	}
	if mem[vars-snapRAMBase] != 0x80 {
		t.Errorf("VARS end-marker = %#x, want 0x80", mem[vars-snapRAMBase])
	}
	eLine := vars + 1
	if got, want := mem[eLine-snapRAMBase:eLine-snapRAMBase+4], []byte{0xef, 0x22, 0x22, 0x0d}; string(got) != string(want) {
		t.Errorf("E_LINE content = % x, want % x", got, want)
	}
}

// TestMakeSNARejectsOversizedProgram checks the 48K size guard that
// protects the fixed high region (snapHighStart) from being
// overwritten by too large a program.
func TestMakeSNARejectsOversizedProgram(t *testing.T) {
	if _, err := MakeSNA(make([]byte, maxSnapshotProgram+1)); err == nil {
		t.Fatalf("MakeSNA: expected an error for an oversized program")
	}
	if _, err := MakeSNA(make([]byte, maxSnapshotProgram)); err != nil {
		t.Fatalf("MakeSNA: unexpected error at the exact size limit: %v", err)
	}
}

// TestMakeSNAMatchesRealSkoolKitRun compares this package's own
// MakeSNA against a REAL SkoolKit tap2sna run (badig/zxspectrum/
// snapshot_zxspectrum.py's own build(), run for real this session -
// testdata/snapshot-hello-real.sna, and the exact 97-byte tokenized
// program block extracted from that same real run's own input tape,
// testdata/snapshot-hello-program.bin) everywhere the two are expected
// to agree: every property the original tool's own validator checks,
// plus every other byte confirmed deterministic against two more real
// runs at different lengths (91 and 3254 bytes - see snapshot.go).
// The only excluded bytes are the ones snapshot.go's own doc comment
// names as confirmed non-deterministic artifacts of SkoolKit's fast-
// load simulation (HL, R, the screen bitmap, and the short post-edit-
// line workspace-scratch span) - never checked by the original
// engine's own validator either.
func TestMakeSNAMatchesRealSkoolKitRun(t *testing.T) {
	real, err := os.ReadFile("testdata/snapshot-hello-real.sna")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	program, err := os.ReadFile("testdata/snapshot-hello-program.bin")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	if len(program) != 97 {
		t.Fatalf("len(program) = %d, want 97 (the real reference run's own program length)", len(program))
	}
	got, err := MakeSNA(program)
	if err != nil {
		t.Fatalf("MakeSNA: %v", err)
	}
	if len(got) != len(real) {
		t.Fatalf("len(got) = %d, len(real) = %d", len(got), len(real))
	}

	vars := snapProg + len(program)
	excluded := func(offset int) bool {
		switch {
		case offset < 27: // header: exclude HL (9-10) and R (20)
			return offset == 9 || offset == 10 || offset == 20
		default: // RAM, header-relative offset 27 = address 16384
			addr := snapRAMBase + (offset - 27)
			screen := addr >= 16384 && addr < 22528
			// workspace scratch + stale, already-popped stack memory
			// below the real SP - both confirmed non-deterministic,
			// see snapshot.go's own doc comment.
			workspaceAndStaleStack := addr >= vars+5 && addr < snapSP
			return screen || workspaceAndStaleStack
		}
	}

	diffs := 0
	for i := range got {
		if excluded(i) {
			continue
		}
		if got[i] != real[i] {
			if diffs < 10 {
				t.Errorf("byte %d: got %#02x, real %#02x", i, got[i], real[i])
			}
			diffs++
		}
	}
	if diffs > 0 {
		t.Fatalf("%d unexpected differing bytes (outside the documented exclusions)", diffs)
	}
}

// TestMakeZ80HeaderAndRAM checks the version-1 .Z80 header's field
// layout/values and that its RAM matches MakeSNA's own (both build
// from the same snapshotMemory) for the same program.
func TestMakeZ80HeaderAndRAM(t *testing.T) {
	program, err := os.ReadFile("testdata/snapshot-hello-program.bin")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	z80, err := MakeZ80(program)
	if err != nil {
		t.Fatalf("MakeZ80: %v", err)
	}
	if len(z80) != 30+snapRAMSize {
		t.Fatalf("len(z80) = %d, want %d", len(z80), 30+snapRAMSize)
	}
	header, ram := z80[:30], z80[30:]

	get16 := func(off int) int { return int(header[off]) | int(header[off+1])<<8 }
	if pc := get16(6); pc != snapPC {
		t.Errorf("PC = %#x, want %#x (must be non-zero, or every v1 reader treats this as a v2/v3 file)", pc, snapPC)
	}
	if sp := get16(8); sp != snapSP {
		t.Errorf("SP = %#x, want %#x", sp, snapSP)
	}
	vars := snapProg + len(program)
	if ix := get16(25); ix != vars {
		t.Errorf("IX = %d, want %d (VARS)", ix, vars)
	}
	if bc := get16(2); bc != len(program) {
		t.Errorf("BC = %d, want %d (len(program))", bc, len(program))
	}
	border := (header[12] >> 1) & 7
	if border != snapBorder {
		t.Errorf("border = %d, want %d", border, snapBorder)
	}

	sna, err := MakeSNA(program)
	if err != nil {
		t.Fatalf("MakeSNA: %v", err)
	}
	// Exclude the 2 bytes at stack-2: unlike .SNA (which has no PC
	// field and so relies on PC being pushed there), .Z80 v1 stores PC
	// directly in its header and leaves that RAM untouched.
	ramCopy, snaRAMCopy := append([]byte{}, ram...), append([]byte{}, sna[27:]...)
	stackOff := snapSP - 2 - snapRAMBase
	ramCopy[stackOff], ramCopy[stackOff+1] = 0, 0
	snaRAMCopy[stackOff], snaRAMCopy[stackOff+1] = 0, 0
	if string(ramCopy) != string(snaRAMCopy) {
		t.Errorf("MakeZ80 and MakeSNA produced different RAM for the same program")
	}
}
