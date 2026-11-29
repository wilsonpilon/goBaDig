package msx

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// writeBasicBinFixture writes a minimal MSX-BASIC-header .bin (0xFE +
// start/end/exec little-endian + payload) - the same artifact a real
// `compile rotina.asm` using the ".BASIC" directive would have already
// produced before a .dmx using [INCDATA] gets compiled.
func writeBasicBinFixture(t *testing.T, path string, start, exec int, payload []byte) {
	t.Helper()
	end := start + len(payload)
	raw := []byte{
		0xFE,
		byte(start), byte(start >> 8),
		byte(end), byte(end >> 8),
		byte(exec), byte(exec >> 8),
	}
	raw = append(raw, payload...)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadBasicBinHeaderParsesAddressesAndPayload(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "rotina.bin")
	writeBasicBinFixture(t, binPath, 0x8000, 0x8010, []byte{0xC9, 0xFF, 0x00})

	start, end, exec, payload, err := readBasicBinHeader(binPath)
	if err != nil {
		t.Fatalf("readBasicBinHeader: %v", err)
	}
	if start != 0x8000 || end != 0x8003 || exec != 0x8010 {
		t.Fatalf("addresses = (%X, %X, %X), want (8000, 8003, 8010)", start, end, exec)
	}
	if string(payload) != "\xc9\xff\x00" {
		t.Fatalf("payload = %x, want c9ff00", payload)
	}
}

func TestReadBasicBinHeaderFailsWithoutTheMarkerByte(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "rotina.bin")
	if err := os.WriteFile(binPath, []byte{0xC9, 0xFF, 0x00}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, err := readBasicBinHeader(binPath); err == nil {
		t.Fatal("readBasicBinHeader without the 0xFE header: want error, got nil")
	}
}

func TestCompileFileExpandsIncdataToDataReadPokeLoop(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rotina.asm"), []byte(".ORG $8000\n.BASIC\n.START $8010\nRET\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 10 bytes: spans two "data" lines at 8 bytes/line.
	payload := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A}
	writeBasicBinFixture(t, filepath.Join(dir, "rotina.bin"), 0x8000, 0x8010, payload)

	dmxPath := filepath.Join(dir, "game.dmx")
	src := "x=1\n[INCDATA](\"rotina.asm\")\nprint USR(0)\n"
	if err := os.WriteFile(dmxPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	amxPath, _, err := CompileFile(dmxPath, nil, nil, nil)
	if err != nil {
		t.Fatalf("CompileFile: %v", err)
	}
	listing, err := os.ReadFile(amxPath)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.ToUpper(string(listing))
	t.Logf("listing:\n%s", listing)

	// "asmidx"/"asmbytehex$" get shortened to goBaDig's own
	// descending 2-letter aliases by the same variable-renaming pass
	// every ordinary identifier goes through (ver parser_test.go's
	// TestParseRenamesLongVariableToDescendingAlias) - this only
	// checks the surrounding structure/literals, not those names, and
	// confirms the SAME alias is reused for the loop counter in
	// FOR/POKE/NEXT via a captured backreference.
	re := regexp.MustCompile(`RESTORE \d+:FOR (\w+)=0 TO 9:READ (\w+)\$:POKE 32768\+(\w+),VAL\("&H"\+(\w+)\$\):NEXT (\w+):DEFUSR=&H8010`)
	m := re.FindStringSubmatch(got)
	if m == nil {
		t.Fatalf("listing does not match the expected restore/for/read/poke/next/defusr shape\nfull listing:\n%s", listing)
	}
	loopVar, strVar := m[1], m[2]
	if m[3] != loopVar || m[5] != loopVar {
		t.Fatalf("loop counter alias isn't reused across FOR/POKE/NEXT: %v", m)
	}
	if m[4] != strVar {
		t.Fatalf("string variable alias isn't reused across READ/VAL: %v", m)
	}
	for _, want := range []string{
		"DATA 01,02,03,04,05,06,07,08",
		"DATA 09,0A",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("listing does not contain %q\nfull listing:\n%s", want, listing)
		}
	}
}

func TestCompileFileFailsWhenIncdataAsmHasNotBeenCompiledYet(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rotina.asm"), []byte(".ORG $8000\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dmxPath := filepath.Join(dir, "game.dmx")
	src := "[INCDATA](\"rotina.asm\")\n"
	if err := os.WriteFile(dmxPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, err := CompileFile(dmxPath, nil, nil, nil)
	if err == nil {
		t.Fatal("CompileFile with no rotina.bin yet: want error, got nil")
	}
	if !strings.Contains(err.Error(), "rotina.bin") {
		t.Fatalf("error = %v, want it to name rotina.bin", err)
	}
}

func TestCompileFileFailsWhenIncdataBinHasNoBasicHeader(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "rotina.asm"), []byte(".ORG $8000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rotina.bin"), []byte{0xC9, 0xFF}, 0o644); err != nil {
		t.Fatal(err)
	}

	dmxPath := filepath.Join(dir, "game.dmx")
	src := "[INCDATA](\"rotina.asm\")\n"
	if err := os.WriteFile(dmxPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, err := CompileFile(dmxPath, nil, nil, nil)
	if err == nil {
		t.Fatal("CompileFile with a headerless rotina.bin: want error, got nil")
	}
	if !strings.Contains(err.Error(), "0xFE") {
		t.Fatalf("error = %v, want it to mention the missing 0xFE header", err)
	}
}
