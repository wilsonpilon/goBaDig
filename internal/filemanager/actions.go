package filemanager

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/dialect"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zx81"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zxspectrum"
)

// compileSelected implements F2: compiles every entry tagged with
// Insert in the active panel (batch pre-processing - OUTLINE.md,
// Bloco 6, gap confirmed in the 2026-11-29 TUI/CLI parity audit), or
// just the highlighted entry when nothing is tagged - the single-file
// behavior this command always had.
func (fm *FileManager) compileSelected() {
	paths := fm.current().markedPaths()
	if len(paths) == 0 {
		path, ok := fm.current().selectedPath()
		if !ok {
			fm.setStatus(" selecione um arquivo pra compilar")
			return
		}
		paths = []string{path}
	}
	if len(paths) > 1 {
		fm.compileBatch(paths)
		return
	}
	msg, err := fm.compileOneFile(paths[0])
	if err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao compilar: %v", err))
		return
	}
	_ = fm.current().reload()
	fm.setStatus(" " + msg)
}

// compileBatch runs compileOneFile over every tagged path in order -
// one file's error doesn't stop the rest, since the whole point of
// batch pre-processing is to find out about every problem in one go,
// not just the first one. Results go to a scrollable log window
// (showBatchLog, dialogs.go) instead of the single status line, which
// can only ever hold one file's outcome.
func (fm *FileManager) compileBatch(paths []string) {
	lines := make([]string, 0, len(paths))
	ok, failed := 0, 0
	for _, path := range paths {
		base := filepath.Base(path)
		msg, err := fm.compileOneFile(path)
		if err != nil {
			failed++
			lines = append(lines, fmt.Sprintf("%s: erro: %v", base, err))
			continue
		}
		ok++
		lines = append(lines, fmt.Sprintf("%s: %s", base, msg))
	}
	fm.current().clearMarks()
	_ = fm.current().reload()
	_ = fm.other().reload()
	fm.setStatus(fmt.Sprintf(" lote: %d compilado(s), %d erro(s)", ok, failed))
	fm.showBatchLog(fmt.Sprintf("Compilacao em lote (%d arquivos)", len(paths)), lines)
}

// compileOneFile dispatches by extension: the three Dignified
// dialects go through dialect.CompileByExtension, ".asm" goes through
// ASMSX instead (Fase 4 of the autocomplete+man/help+ASMSX plan, ver
// OUTLINE.md), and ".azs"/".azx"/".amx" go through
// zxspectrum.DignifyFile/zx81.DignifyFile/msx.DignifyFile - the
// REVERSE direction, Classic back to Dignified (ver internal/
// platforms/zxspectrum|zx81|msx/dignify.go). None of ASMSX or the 3
// DignifieRs are part of dialect.CompileByExtension's own switch:
// ASMSX is an MSX-specific tool, not a Dignified dialect, and no
// DignifieR needs any persisted settings at all. Returns a short
// success message (no leading space/framing - callers add their own)
// shared by both the single-file F2 path and compileBatch above.
func (fm *FileManager) compileOneFile(path string) (string, error) {
	if strings.EqualFold(filepath.Ext(path), ".asm") {
		asmsxExe, err := msx.ResolveAsmsxPath(fm.store)
		if err != nil {
			return "", err
		}
		binPath, _, err := msx.CompileAsm(path, asmsxExe)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("compilado: %s", filepath.Base(binPath)), nil
	}
	if strings.EqualFold(filepath.Ext(path), ".azs") {
		dzsPath, err := zxspectrum.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dzsPath)), nil
	}
	if strings.EqualFold(filepath.Ext(path), ".azx") {
		dzxPath, err := zx81.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dzxPath)), nil
	}
	if strings.EqualFold(filepath.Ext(path), ".amx") {
		dmxPath, err := msx.DignifyFile(path)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("convertido: %s", filepath.Base(dmxPath)), nil
	}
	project, err := fm.store.ProjectForPath(path)
	if err != nil {
		return "", err
	}
	settings, msxParser, reports, err := dialect.ResolveCompileInputs(fm.store, project)
	if err != nil {
		return "", err
	}
	classicPath, binaryPath, err := dialect.CompileByExtension(path, settings, msxParser, reports)
	if err != nil {
		return "", err
	}
	if binaryPath == "" { // TK_TOKENIZE=false: listing only
		return fmt.Sprintf("compilado: %s", filepath.Base(classicPath)), nil
	}
	return fmt.Sprintf("compilado: %s + %s", filepath.Base(classicPath), filepath.Base(binaryPath)), nil
}

// executeSelected uses the platform's default emulator (empty
// backend name) - a per-project default emulator is explicitly out
// of scope for this round (see the plan's "Fora de escopo").
func (fm *FileManager) executeSelected() {
	path, ok := fm.current().selectedPath()
	if !ok {
		fm.setStatus(" selecione um arquivo pra executar")
		return
	}
	artifactPath, err := dialect.RunInEmulatorByExtension(path, "")
	if err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao executar: %v", err))
		return
	}
	_ = fm.current().reload()
	fm.setStatus(fmt.Sprintf(" executando %s no emulador", filepath.Base(artifactPath)))
}

func (fm *FileManager) editSelected() {
	path, ok := fm.current().selectedPath()
	if !ok {
		fm.setStatus(" selecione um arquivo pra editar")
		return
	}
	fm.onOpenInEditor(path)
}

// copySelected copies the active panel's selected entry into the
// other panel's current directory - a file via copyFile, or (since
// v1.64.0, closing the last gap the 2026-11-29 TUI/CLI parity audit
// found in Bloco 6) a whole directory tree via copyDir. Unlike
// moveSelected/promptDelete, this doesn't ask for confirmation - it
// never touches the source, so there's nothing destructive to
// confirm - but a directory copy DOES refuse outright when something
// already sits at the destination path, rather than silently merging
// into or overwriting it (a single file copy already overwrote
// silently before this round; left as is - the blast radius of one
// file is small, a whole tree's isn't).
func (fm *FileManager) copySelected() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus(" selecione um arquivo pra copiar")
		return
	}
	src := filepath.Join(fm.current().dir, e.name)
	dest := filepath.Join(fm.other().dir, e.name)
	if e.isDir {
		if _, err := os.Stat(dest); err == nil {
			fm.setStatus(fmt.Sprintf(" erro ao copiar: %q ja existe no destino", e.name))
			return
		}
		if err := copyDir(src, dest); err != nil {
			fm.setStatus(fmt.Sprintf(" erro ao copiar diretorio: %v", err))
			return
		}
		_ = fm.other().reload()
		fm.setStatus(fmt.Sprintf(" diretorio copiado para %s", dest))
		return
	}
	if err := copyFile(src, dest); err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao copiar: %v", err))
		return
	}
	_ = fm.other().reload()
	fm.setStatus(fmt.Sprintf(" copiado para %s", dest))
}

func (fm *FileManager) moveSelected() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus(" selecione algo pra mover")
		return
	}
	src := filepath.Join(fm.current().dir, e.name)
	dest := filepath.Join(fm.other().dir, e.name)
	fm.confirm(fmt.Sprintf("Mover \"%s\" para\n%s ?", e.name, fm.other().dir), func() {
		if err := os.Rename(src, dest); err != nil {
			fm.setStatus(fmt.Sprintf(" erro ao mover: %v", err))
			return
		}
		_ = fm.current().reload()
		_ = fm.other().reload()
		fm.setStatus(" movido")
	})
}

func (fm *FileManager) promptDelete() {
	e, ok := fm.current().selected()
	if !ok || e.isParent() {
		fm.setStatus(" selecione algo pra apagar")
		return
	}
	path := filepath.Join(fm.current().dir, e.name)
	fm.confirm(fmt.Sprintf("Apagar \"%s\" ?", e.name), func() {
		// os.Remove refuses a non-empty directory on its own, which
		// is exactly the "no recursive delete" restriction this
		// round wants - no extra check needed here.
		if err := os.Remove(path); err != nil {
			fm.setStatus(fmt.Sprintf(" erro ao apagar: %v", err))
			return
		}
		_ = fm.current().reload()
		fm.setStatus(" apagado")
	})
}

func (fm *FileManager) mkdir(name string) {
	if name == "" {
		return
	}
	path := filepath.Join(fm.current().dir, name)
	if err := os.Mkdir(path, 0o755); err != nil {
		fm.setStatus(fmt.Sprintf(" erro ao criar diretorio: %v", err))
		return
	}
	_ = fm.current().reload()
	fm.setStatus(fmt.Sprintf(" diretorio criado: %s", name))
}

// copyDir recursively copies src's entire tree into dest (dest itself
// is created, along with every subdirectory, via os.MkdirAll). The
// "already exists" guard lives in copySelected, not here, so a nested
// subdirectory that legitimately doesn't exist yet is just created
// without complaint - only the top-level destination's pre-existence
// is treated as an error.
func copyDir(src, dest string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dest, info.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		destPath := filepath.Join(dest, entry.Name())
		if entry.IsDir() {
			if err := copyDir(srcPath, destPath); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(srcPath, destPath); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
