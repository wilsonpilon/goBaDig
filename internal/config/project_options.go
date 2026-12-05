package config

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/options"
)

// ErrProjectOptionNotSet mirrors ErrOptionNotSet, one level up: a
// project has no override for (category, key) - the caller (always
// ResolveOption, below) is expected to fall back to the global value
// in that case, same as GetOption's own ErrOptionNotSet contract.
var ErrProjectOptionNotSet = errors.New("project option is not set")

func createProjectOptionSchema(db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS project_options (
    project  TEXT NOT NULL,
    category TEXT NOT NULL,
    key      TEXT NOT NULL,
    value    TEXT NOT NULL,
    PRIMARY KEY (project, category, key),
    FOREIGN KEY (project) REFERENCES projects(name) ON DELETE CASCADE
);`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("create project_options table: %w", err)
	}
	return nil
}

// SetProjectOption validates raw against category/key's catalog Field
// (same as SetOption) and stores it as project's own override for that
// option - a value that wins over the global one (ResolveOption,
// below) for THIS project only, from here on. project must already be
// a saved project (Store.CreateProject) - checked explicitly here
// (ProjectExists) so an unknown project surfaces as a clear error
// instead of project_options' own FOREIGN KEY violation.
func (s *Store) SetProjectOption(project, category, key, raw string) error {
	exists, err := s.ProjectExists(project)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("unknown project %q", project)
	}
	field, ok := options.Find(category, key)
	if !ok {
		return fmt.Errorf("unknown option %s.%s", category, key)
	}
	if err := options.Validate(category, field.Key, raw); err != nil {
		return err
	}
	if _, err := s.db.Exec(`
INSERT INTO project_options (project, category, key, value) VALUES (?, ?, ?, ?)
ON CONFLICT(project, category, key) DO UPDATE SET value = excluded.value`,
		project, category, field.Key, raw); err != nil {
		return fmt.Errorf("save project option %s/%s.%s: %w", project, category, field.Key, err)
	}
	return nil
}

// GetProjectOption reads project's own override for (category, key),
// if any - ErrProjectOptionNotSet when there is none (the normal case
// for most options on most projects), never falling back to the
// global value itself: that fallback is ResolveOption's job, so a
// caller that genuinely wants "just this project's own row" (the
// options panel, to tell an override apart from an inherited value)
// still has a way to ask for it.
func (s *Store) GetProjectOption(project, category, key string) (string, error) {
	var value string
	err := s.db.QueryRow(`SELECT value FROM project_options WHERE project = ? AND category = ? AND key = ?`,
		project, category, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s/%s.%s", ErrProjectOptionNotSet, project, category, key)
	}
	if err != nil {
		return "", fmt.Errorf("load project option %s/%s.%s: %w", project, category, key, err)
	}
	return value, nil
}

// ClearProjectOption removes project's own override for (category,
// key), reverting it back to inheriting the global value - a no-op
// (not an error) when there was no override to begin with, same
// idempotent spirit as os.MkdirAll on an already-existing directory
// elsewhere in this package.
func (s *Store) ClearProjectOption(project, category, key string) error {
	if _, err := s.db.Exec(`DELETE FROM project_options WHERE project = ? AND category = ? AND key = ?`,
		project, category, key); err != nil {
		return fmt.Errorf("clear project option %s/%s.%s: %w", project, category, key, err)
	}
	return nil
}

// ListProjectOptions returns every override project currently has
// stored for category, as key -> value - the project-scoped
// equivalent of ListOptions, used by the options panel to tell which
// fields are overridden before it resolves each one's displayed value
// (ResolveOption would hide that distinction, folding an override and
// an inherited global value into the same plain string).
func (s *Store) ListProjectOptions(project, category string) (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM project_options WHERE project = ? AND category = ?`,
		project, category)
	if err != nil {
		return nil, fmt.Errorf("list project options for %s/%s: %w", project, category, err)
	}
	defer rows.Close()

	out := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("read project option for %s/%s: %w", project, category, err)
		}
		out[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate project options for %s/%s: %w", project, category, err)
	}
	return out, nil
}

// ResolveOption resolves (category, key) with per-project override: a
// non-empty project wins with its own GetProjectOption value if it has
// one, otherwise (or when project is "", meaning "no project in
// scope") this falls back to the global GetOption - the single place
// CompileSettings/ReportSettings/MSXParserOptions/TranslateUnicode
// all route through instead of calling GetOption directly, so every
// compile-time option resolution gets project overrides automatically,
// with no caller needing its own fallback logic.
func (s *Store) ResolveOption(project, category, key string) (string, error) {
	if project != "" {
		value, err := s.GetProjectOption(project, category, key)
		if err == nil {
			return value, nil
		}
		if !errors.Is(err, ErrProjectOptionNotSet) {
			return "", err
		}
	}
	return s.GetOption(category, key)
}

// ProjectForPath reports the saved project (Store.CreateProject) whose
// own directory is an ancestor of path, if any - the automatic link
// between "a file lives inside project X's folder" and "compiling it
// uses project X's option overrides" that every compile call site
// (CLI's runCompile, the console's executeCompile, the file manager's
// compileSelected) relies on, so a per-project override just works
// once the project exists, without the user having to name the
// project again at compile time. When path sits under more than one
// project's directory (nested projects, an edge case this project
// never actively prevents), the one with the LONGEST matching
// directory wins - the more specific project, same tie-break
// principle as a filesystem path lookup.
func (s *Store) ProjectForPath(path string) (string, error) {
	absPath, err := absPathForProjectLookup(path)
	if err != nil {
		return "", err
	}
	projects, err := s.ListProjects()
	if err != nil {
		return "", err
	}
	best := ""
	bestLen := -1
	for _, p := range projects {
		absProject, err := absPathForProjectLookup(p.Path)
		if err != nil {
			continue
		}
		if !isWithinDir(absPath, absProject) {
			continue
		}
		if len(absProject) > bestLen {
			best = p.Name
			bestLen = len(absProject)
		}
	}
	return best, nil
}

// absPathForProjectLookup resolves path to an absolute, cleaned form
// for ProjectForPath's own comparisons - filepath.Abs already cleans,
// but naming this separately keeps both call sites (the file being
// compiled, each candidate project's own stored Path) visibly going
// through the exact same normalization.
func absPathForProjectLookup(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path for %s: %w", path, err)
	}
	return abs, nil
}

// isWithinDir reports whether path is dir itself or sits somewhere
// inside it - both absolute, cleaned paths (ver
// absPathForProjectLookup). Comparison is case-insensitive: Windows'
// own filesystem is, and this project's projects table only ever
// holds Windows paths in practice (ver CLAUDE.md, this machine is the
// only one this code runs on today).
func isWithinDir(path, dir string) bool {
	path = strings.ToLower(path)
	dir = strings.ToLower(strings.TrimSuffix(dir, string(filepath.Separator)))
	if path == dir {
		return true
	}
	return strings.HasPrefix(path, dir+string(filepath.Separator))
}
