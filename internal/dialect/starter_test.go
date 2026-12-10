package dialect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStarterProgramCompilesForEveryKnownExtension writes
// StarterProgram's own output for each dialect to a temp ".dmx"/
// ".dzx"/".dzs" file and compiles it through CompileByExtension with
// no store-backed settings at all (nil/nil/nil, same as any other
// CompileFile caller that hasn't resolved persisted options - see
// CompileByExtension's own doc comment) - the same check this
// function's own doc comment claims, just automated instead of a
// one-off `go run ./cmd/goBaDig` by hand.
func TestStarterProgramCompilesForEveryKnownExtension(t *testing.T) {
	for _, ext := range []string{".dmx", ".dzx", ".dzs"} {
		t.Run(ext, func(t *testing.T) {
			program := StarterProgram(ext)
			if strings.TrimSpace(program) == "" {
				t.Fatalf("StarterProgram(%q) is empty", ext)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "main"+ext)
			if err := os.WriteFile(path, []byte(program), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, _, err := CompileByExtension(path, nil, nil, nil); err != nil {
				t.Fatalf("CompileByExtension(%q): %v\nprogram:\n%s", path, err, program)
			}
		})
	}
}

func TestStarterProgramMentionsHelloWorld(t *testing.T) {
	for _, ext := range []string{".dmx", ".dzx", ".dzs"} {
		if !strings.Contains(strings.ToUpper(StarterProgram(ext)), "HELLO WORLD") {
			t.Errorf("StarterProgram(%q) doesn't contain HELLO WORLD: %q", ext, StarterProgram(ext))
		}
	}
}

func TestStarterProgramUnknownExtensionReturnsEmpty(t *testing.T) {
	if got := StarterProgram(".txt"); got != "" {
		t.Fatalf("StarterProgram(%q) = %q, want empty", ".txt", got)
	}
}
