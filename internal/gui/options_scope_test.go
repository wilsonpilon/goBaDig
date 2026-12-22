package gui

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

func TestOptionScopesListGlobalAndMatchingProjects(t *testing.T) {
	store := newGUITestStore(t)
	dir := t.TempDir()
	for name, dialectID := range map[string]string{"jogo": options.CategoryMSX, "demo": options.CategoryZX81} {
		if err := store.CreateProject(name, filepath.Join(dir, name), dialectID); err != nil {
			t.Fatal(err)
		}
	}

	labels, projects, err := optionScopes(store, options.CategoryMSX)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(labels, []string{globalScopeLabel, "jogo"}) || !slices.Equal(projects, []string{"", "jogo"}) {
		t.Errorf("MSX scopes = %v / %v, want global + the MSX project only", labels, projects)
	}

	labels, _, _ = optionScopes(store, options.CategoryCore)
	if len(labels) != 3 {
		t.Errorf("the shared category applies to every project, got %v", labels)
	}
}

func TestProjectScopeShowsEffectiveValuesAndWritesOverrides(t *testing.T) {
	store := newGUITestStore(t)
	if err := store.CreateProject("jogo", filepath.Join(t.TempDir(), "jogo"), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "100"); err != nil {
		t.Fatal(err)
	}

	values, err := optionValues(store, "jogo", options.CategoryCore)
	if err != nil || values["INITIAL_LINE"] != "100" {
		t.Fatalf("a project with no override must show the inherited global value, got %q, %v", values["INITIAL_LINE"], err)
	}

	fields := options.ForCategory(options.CategoryCore)
	_, read := buildOptionsFormItems(options.CategoryCore, map[string]string{"INITIAL_LINE": "7"})
	if err := applyOptions(store, "jogo", options.CategoryCore, fields, read); err != nil {
		t.Fatal(err)
	}
	if values, _ = optionValues(store, "jogo", options.CategoryCore); values["INITIAL_LINE"] != "7" {
		t.Errorf("project value = %q, want its override 7", values["INITIAL_LINE"])
	}
	if values, _ = optionValues(store, "", options.CategoryCore); values["INITIAL_LINE"] != "100" {
		t.Errorf("global value = %q, a project Apply must not touch it", values["INITIAL_LINE"])
	}

	if err := revertOptions(store, "jogo", options.CategoryCore, fields); err != nil {
		t.Fatal(err)
	}
	if values, _ = optionValues(store, "jogo", options.CategoryCore); values["INITIAL_LINE"] != "100" {
		t.Errorf("after Reverter the project must inherit 100 again, got %q", values["INITIAL_LINE"])
	}
}

func TestApplyOptionsNamesTheRejectedField(t *testing.T) {
	store := newGUITestStore(t)
	fields := options.ForCategory(options.CategoryCore)
	_, read := buildOptionsFormItems(options.CategoryCore, map[string]string{"LINE_INCREMENT": "0"})
	err := applyOptions(store, "", options.CategoryCore, fields, read)
	if err == nil || !strings.Contains(err.Error(), "LINE_INCREMENT") {
		t.Fatalf("err = %v, want one naming LINE_INCREMENT", err)
	}
}

func TestShowCompileFailureReportsTheErrorPosition(t *testing.T) {
	store := newGUITestStore(t)
	fm := NewFileManager(nil, store, nil)

	diagnostic := core.Diagnostic{
		Message: "invalid declared variable",
		Pos: &core.Position{
			Source: []core.Line{{Number: 0, Text: "PROGRAM"}, {Number: 7, Text: "declare 5", File: filepath.Join("proj", "main.dmx")}},
			Line:   1, Column: 9,
		},
	}
	fm.showCompileFailure(fmt.Errorf("compile main.dmx: %w", diagnostic))
	want := "erro em main.dmx, linha 7, coluna 9: invalid declared variable"
	if got := fm.status.Text; got != want {
		t.Errorf("status = %q, want %q", got, want)
	}

	fm.showCompileFailure(errors.New("msxbas2rom not found\nset BAS2ROM_PATH"))
	if got := fm.status.Text; got != "erro ao compilar: msxbas2rom not found" {
		t.Errorf("an unlocated error shows only its first line in the status, got %q", got)
	}
}

func TestEmulatorBackendsFollowTheFileExtension(t *testing.T) {
	if got := EmulatorBackends("jogo.DMX"); len(got) == 0 || got[0] != "openmsx" {
		t.Errorf("MSX backends = %v, want openmsx first", got)
	}
	if got := EmulatorBackends("rotina.asm"); got != nil {
		t.Errorf("an .asm has no emulator, got %v", got)
	}
}
