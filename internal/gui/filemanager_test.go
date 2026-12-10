package gui

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/widget"

	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

func newGUITestStore(t *testing.T) *config.Store {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestFmCategorizeMatchesExtension(t *testing.T) {
	cases := map[string]fmCategory{
		"game.dmx":  fmCategorySource,
		"game.dzx":  fmCategorySource,
		"game.dzs":  fmCategorySource,
		"game.amx":  fmCategoryClassic,
		"game.azx":  fmCategoryClassic,
		"game.azs":  fmCategoryClassic,
		"game.bmx":  fmCategoryBinary,
		"game.tap":  fmCategoryBinary,
		"game.dsk":  fmCategoryBinary,
		"readme.md": fmCategoryOther,
	}
	for name, want := range cases {
		if got := fmCategorize(name); got != want {
			t.Errorf("fmCategorize(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestFilePanelLoadSortsDirsFirstThenCaseInsensitive(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "zzz"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"b.dmx", "A.dmx"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	fm := &FileManager{status: widget.NewLabel("")}
	p := newFilePanel(fm, 0)
	fm.panels[0] = p
	fm.panels[1] = newFilePanel(fm, 1)
	if err := p.load(dir); err != nil {
		t.Fatalf("load: %v", err)
	}

	var names []string
	for _, e := range p.entries {
		names = append(names, e.name)
	}
	want := []string{"..", "zzz", "A.dmx", "b.dmx"}
	if len(names) != len(want) {
		t.Fatalf("entries = %v, want %v", names, want)
	}
	for i, name := range want {
		if names[i] != name {
			t.Errorf("entries[%d] = %q, want %q", i, names[i], name)
		}
	}
}

func TestFileManagerEnterSelectedNavigatesIntoAndOutOfDirectory(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	fm := &FileManager{status: widget.NewLabel("")}
	p := newFilePanel(fm, 0)
	fm.panels[0] = p
	fm.panels[1] = newFilePanel(fm, 1)
	if err := p.load(root); err != nil {
		t.Fatal(err)
	}
	_ = fm.panels[1].load(root)

	// "sub" sorts after ".." (a directory, case-insensitive order).
	idx := -1
	for i, e := range p.entries {
		if e.name == "sub" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("expected a 'sub' entry, got %v", p.entries)
	}
	p.selectRow(idx)
	fm.enterSelected()

	abs, err := filepath.Abs(sub)
	if err != nil {
		t.Fatal(err)
	}
	if p.dir != abs {
		t.Fatalf("after enterSelected, dir = %q, want %q", p.dir, abs)
	}

	// First entry after entering "sub" is "..".
	p.selectRow(0)
	fm.enterSelected()
	absRoot, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	if p.dir != absRoot {
		t.Fatalf("after enterSelected on '..', dir = %q, want %q", p.dir, absRoot)
	}
}

// TestFileRowDoubleTappedNavigatesEvenWhenAlreadySelected is the
// regression test for the bug widget.List's own Select had: tapping
// an already-selected row a second time never re-fired OnSelected, so
// double-click-to-open silently did nothing no matter how it was
// timed. fileRow.DoubleTapped doesn't go through that - it's called
// directly by the desktop driver, selected row or not.
func TestFileRowDoubleTappedNavigatesEvenWhenAlreadySelected(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	fm := &FileManager{status: widget.NewLabel("")}
	fm.panels[0] = newFilePanel(fm, 0)
	fm.panels[1] = newFilePanel(fm, 1)
	if err := fm.panels[0].load(root); err != nil {
		t.Fatal(err)
	}
	_ = fm.panels[1].load(root)

	idx := -1
	for i, e := range fm.panels[0].entries {
		if e.name == "sub" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("expected a 'sub' entry, got %v", fm.panels[0].entries)
	}
	row := fm.panels[0].rows[idx]

	// Single tap: selects, does not navigate.
	row.Tapped(nil)
	if fm.panels[0].dir != mustAbs(t, root) {
		t.Fatalf("a single tap should not navigate, dir = %q", fm.panels[0].dir)
	}

	// Second tap on the SAME, already-selected row, via DoubleTapped -
	// exactly what the desktop driver calls when it recognizes the
	// second click as a double click.
	row.DoubleTapped(nil)
	if fm.panels[0].dir != mustAbs(t, sub) {
		t.Fatalf("DoubleTapped on an already-selected row should navigate, dir = %q, want %q", fm.panels[0].dir, mustAbs(t, sub))
	}
}

func mustAbs(t *testing.T, path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func TestCopyFileCopiesContentAndCopyDirCopiesTree(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src.dmx")
	if err := os.WriteFile(src, []byte("10 PRINT 1"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(root, "dest.dmx")
	if err := copyFile(src, dest); err != nil {
		t.Fatalf("copyFile: %v", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "10 PRINT 1" {
		t.Fatalf("copied content = %q, %v", data, err)
	}

	srcDir := filepath.Join(root, "srcdir")
	if err := os.MkdirAll(filepath.Join(srcDir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "nested", "f.dmx"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	destDir := filepath.Join(root, "destdir")
	if err := copyDir(srcDir, destDir); err != nil {
		t.Fatalf("copyDir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(destDir, "nested", "f.dmx")); err != nil {
		t.Fatalf("expected copied nested file: %v", err)
	}

	if err := copyDir(srcDir, destDir); err == nil {
		t.Fatal("copyDir into an existing destination should fail, got nil error")
	}
}


func TestFilePanelToggleMarkTagsEntryAndAdvancesSelection(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.dmx", "b.dmx"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fm := &FileManager{status: widget.NewLabel("")}
	p := newFilePanel(fm, 0)
	fm.panels[0] = p
	fm.panels[1] = newFilePanel(fm, 1)
	if err := p.load(dir); err != nil {
		t.Fatal(err)
	}

	idx := -1
	for i, e := range p.entries {
		if e.name == "a.dmx" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatalf("expected an a.dmx entry, got %v", p.entries)
	}
	p.selectRow(idx)
	p.toggleMark()

	if !p.marked["a.dmx"] {
		t.Fatalf("expected a.dmx to be marked")
	}
	if p.selectedRow != idx+1 {
		t.Fatalf("selectedRow after toggleMark = %d, want %d (advanced by one)", p.selectedRow, idx+1)
	}

	paths := p.markedPaths()
	want, _ := filepath.Abs(filepath.Join(dir, "a.dmx"))
	if len(paths) != 1 || paths[0] != want {
		t.Fatalf("markedPaths() = %v, want [%q]", paths, want)
	}

	p.clearMarks()
	if len(p.marked) != 0 {
		t.Fatalf("expected marks cleared, got %v", p.marked)
	}
	if paths := p.markedPaths(); paths != nil {
		t.Fatalf("markedPaths() after clearMarks = %v, want nil", paths)
	}
}

func TestFilePanelLoadIntoDifferentDirectoryClearsMarks(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.dmx"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	fm := &FileManager{status: widget.NewLabel("")}
	p := newFilePanel(fm, 0)
	fm.panels[0] = p
	fm.panels[1] = newFilePanel(fm, 1)
	if err := p.load(root); err != nil {
		t.Fatal(err)
	}
	for i, e := range p.entries {
		if e.name == "a.dmx" {
			p.selectRow(i)
		}
	}
	p.toggleMark()
	if len(p.marked) == 0 {
		t.Fatal("expected a.dmx to be marked before navigating away")
	}

	if err := p.load(sub); err != nil {
		t.Fatal(err)
	}
	if len(p.marked) != 0 {
		t.Fatalf("expected marks cleared after navigating to a different directory, got %v", p.marked)
	}
}

func TestGUICreateProjectThenListAppearsInProjectsList(t *testing.T) {
	store := newGUITestStore(t)
	parent := t.TempDir()
	fm := &FileManager{store: store, status: widget.NewLabel("")}
	fm.panels[0] = newFilePanel(fm, 0)
	fm.panels[1] = newFilePanel(fm, 1)
	_ = fm.panels[0].load(parent)

	fm.createProject("MeuJogo", parent, options.CategoryMSX)

	projects, err := store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Name != "MeuJogo" {
		t.Fatalf("ListProjects() = %+v, want one project named MeuJogo", projects)
	}
	wantDir, _ := filepath.Abs(filepath.Join(parent, "MeuJogo"))
	if fm.current().dir != wantDir {
		t.Fatalf("active panel dir = %q, want %q", fm.current().dir, wantDir)
	}
	starter := filepath.Join(wantDir, "main.dmx")
	if _, err := os.Stat(starter); err != nil {
		t.Fatalf("expected starter file %s: %v", starter, err)
	}
}

func TestGUICreateProjectRejectsEmptyName(t *testing.T) {
	store := newGUITestStore(t)
	parent := t.TempDir()
	fm := &FileManager{store: store, status: widget.NewLabel("")}
	fm.panels[0] = newFilePanel(fm, 0)
	fm.panels[1] = newFilePanel(fm, 1)
	_ = fm.panels[0].load(parent)

	fm.createProject("", parent, options.CategoryMSX)

	projects, err := store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 0 {
		t.Fatalf("expected no project created, got %+v", projects)
	}
}