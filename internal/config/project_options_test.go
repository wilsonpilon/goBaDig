package config

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/options"
)

func TestSetProjectOptionThenGetProjectOptionRoundTrips(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatalf("SetProjectOption: %v", err)
	}
	value, err := store.GetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		t.Fatalf("GetProjectOption: %v", err)
	}
	if value != "500" {
		t.Fatalf("GetProjectOption() = %q, want %q", value, "500")
	}
}

func TestGetProjectOptionWithNoOverrideReturnsErrProjectOptionNotSet(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	_, err = store.GetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE")
	if !errors.Is(err, ErrProjectOptionNotSet) {
		t.Fatalf("GetProjectOption with no override: err = %v, want ErrProjectOptionNotSet", err)
	}
}

func TestSetProjectOptionRejectsInvalidValue(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "REM_HEADER", "maybe"); err == nil {
		t.Fatal("SetProjectOption(REM_HEADER, maybe): want error, got nil")
	}
}

func TestSetProjectOptionRejectsUnknownOption(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "NOT_A_REAL_OPTION", "1"); err == nil {
		t.Fatal("SetProjectOption(NOT_A_REAL_OPTION, 1): want error, got nil")
	}
}

func TestSetProjectOptionRejectsAnUnknownProject(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.SetProjectOption("NaoExiste", options.CategoryCore, "INITIAL_LINE", "500"); err == nil {
		t.Fatal("SetProjectOption for an unknown project: want error, got nil")
	}
}

func TestClearProjectOptionRevertsToNoOverride(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatal(err)
	}
	if err := store.ClearProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE"); err != nil {
		t.Fatalf("ClearProjectOption: %v", err)
	}
	_, err = store.GetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE")
	if !errors.Is(err, ErrProjectOptionNotSet) {
		t.Fatalf("GetProjectOption after ClearProjectOption: err = %v, want ErrProjectOptionNotSet", err)
	}
}

func TestClearProjectOptionIsANoOpWhenNothingWasSet(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.ClearProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE"); err != nil {
		t.Fatalf("ClearProjectOption with nothing set: %v", err)
	}
}

func TestListProjectOptionsReturnsOnlyThatProjectsOverrides(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("A", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProject("B", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("A", options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("B", options.CategoryCore, "INITIAL_LINE", "999"); err != nil {
		t.Fatal(err)
	}

	values, err := store.ListProjectOptions("A", options.CategoryCore)
	if err != nil {
		t.Fatalf("ListProjectOptions: %v", err)
	}
	if len(values) != 1 || values["INITIAL_LINE"] != "500" {
		t.Fatalf("ListProjectOptions(A) = %+v, want {INITIAL_LINE: 500}", values)
	}
}

func TestResolveOptionPrefersProjectOverrideOverGlobal(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "10"); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.SetProjectOption("MeuJogo", options.CategoryCore, "INITIAL_LINE", "500"); err != nil {
		t.Fatal(err)
	}

	value, err := store.ResolveOption("MeuJogo", options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		t.Fatalf("ResolveOption: %v", err)
	}
	if value != "500" {
		t.Fatalf("ResolveOption() = %q, want the project override %q", value, "500")
	}
}

func TestResolveOptionFallsBackToGlobalWhenNoOverride(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "10"); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProject("MeuJogo", t.TempDir(), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}

	value, err := store.ResolveOption("MeuJogo", options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		t.Fatalf("ResolveOption: %v", err)
	}
	if value != "10" {
		t.Fatalf("ResolveOption() = %q, want the global value %q", value, "10")
	}
}

func TestResolveOptionWithEmptyProjectUsesGlobalDirectly(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.EnsureOptionDefaults(options.CategoryCore, options.Catalog()); err != nil {
		t.Fatal(err)
	}
	if err := store.SetOption(options.CategoryCore, "INITIAL_LINE", "42"); err != nil {
		t.Fatal(err)
	}

	value, err := store.ResolveOption("", options.CategoryCore, "INITIAL_LINE")
	if err != nil {
		t.Fatalf("ResolveOption: %v", err)
	}
	if value != "42" {
		t.Fatalf("ResolveOption(\"\", ...) = %q, want the global value %q", value, "42")
	}
}

func TestProjectForPathFindsTheProjectContainingTheFile(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	projectDir := filepath.Join(t.TempDir(), "MeuJogo")
	if err := store.CreateProject("MeuJogo", projectDir, options.CategoryMSX); err != nil {
		t.Fatal(err)
	}

	file := filepath.Join(projectDir, "main.dmx")
	project, err := store.ProjectForPath(file)
	if err != nil {
		t.Fatalf("ProjectForPath: %v", err)
	}
	if project != "MeuJogo" {
		t.Fatalf("ProjectForPath(%s) = %q, want %q", file, project, "MeuJogo")
	}
}

func TestProjectForPathReturnsEmptyWhenNoProjectMatches(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.CreateProject("MeuJogo", filepath.Join(t.TempDir(), "MeuJogo"), options.CategoryMSX); err != nil {
		t.Fatal(err)
	}

	project, err := store.ProjectForPath(filepath.Join(t.TempDir(), "outro", "main.dmx"))
	if err != nil {
		t.Fatalf("ProjectForPath: %v", err)
	}
	if project != "" {
		t.Fatalf("ProjectForPath for an unrelated file = %q, want \"\"", project)
	}
}

func TestProjectForPathPicksTheLongestMatchingProject(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	root := t.TempDir()
	outerDir := filepath.Join(root, "Outer")
	innerDir := filepath.Join(outerDir, "Inner")
	if err := store.CreateProject("Outer", outerDir, options.CategoryMSX); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateProject("Inner", innerDir, options.CategoryMSX); err != nil {
		t.Fatal(err)
	}

	project, err := store.ProjectForPath(filepath.Join(innerDir, "main.dmx"))
	if err != nil {
		t.Fatalf("ProjectForPath: %v", err)
	}
	if project != "Inner" {
		t.Fatalf("ProjectForPath for a file under both projects = %q, want the more specific %q", project, "Inner")
	}
}
