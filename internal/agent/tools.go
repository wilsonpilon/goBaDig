package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Tools returns the fixed v1 tool set offered to every provider:
// list_files/read_file/write_file. Every path argument is relative to
// whatever root ToolExecutor was built with - the model never sees
// or chooses that root itself.
func Tools() []Tool {
	return []Tool{
		{
			Name:        "list_files",
			Description: "Lista arquivos e diretorios sob um caminho relativo a raiz do projeto (vazio = raiz).",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"Caminho relativo a raiz do projeto; vazio para listar a raiz"}}}`),
		},
		{
			Name:        "read_file",
			Description: "Le o conteudo completo de um arquivo de texto, caminho relativo a raiz do projeto.",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`),
		},
		{
			Name:        "write_file",
			Description: "Cria um arquivo novo ou substitui por completo o conteudo de um arquivo existente, caminho relativo a raiz do projeto. O usuario precisa aprovar antes da gravacao acontecer de fato.",
			Parameters:  json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"]}`),
		},
	}
}

// Confirm is asked by write_file before anything is actually written
// to disk. existed/oldContent describe what is there today (existed
// is false and oldContent is "" for a brand-new file). Returning
// false rejects the write - the model still gets a tool result either
// way, so it can react (try something else, explain why, ask the
// user).
type Confirm func(path string, existed bool, oldContent, newContent string) bool

// ToolExecutor implements Executor for the Tools() set, resolving
// every path argument against Root and refusing anything that
// escapes it (via ".." or an absolute path) or reaches into ".git" -
// the agent's read/create/alter capability is sandboxed to one
// chosen folder, never the rest of the filesystem.
type ToolExecutor struct {
	Root    string
	Confirm Confirm
}

// NewToolExecutor builds a ToolExecutor rooted at root. confirm may
// be nil (write_file then always proceeds without asking) - callers
// that want the "always confirm writes" behavior must pass one.
func NewToolExecutor(root string, confirm Confirm) *ToolExecutor {
	return &ToolExecutor{Root: root, Confirm: confirm}
}

var errEscapesRoot = fmt.Errorf("caminho sai da raiz do projeto")
var errInsideGit = fmt.Errorf("caminho dentro de .git nao e permitido")

// resolve joins rel onto e.Root and rejects any result that escapes
// it or lands inside a ".git" directory anywhere along the way.
func (e *ToolExecutor) resolve(rel string) (string, error) {
	root, err := filepath.Abs(e.Root)
	if err != nil {
		return "", err
	}
	full, err := filepath.Abs(filepath.Join(root, rel))
	if err != nil {
		return "", err
	}
	if full != root && !strings.HasPrefix(full, root+string(filepath.Separator)) {
		return "", errEscapesRoot
	}
	relToRoot := strings.TrimPrefix(strings.TrimPrefix(full, root), string(filepath.Separator))
	if slices.Contains(strings.Split(relToRoot, string(filepath.Separator)), ".git") {
		return "", errInsideGit
	}
	return full, nil
}

// Execute implements Executor: dispatches call.Name to the matching
// Tools() handler, parsing call.Arguments as a flat string map (every
// Tools() schema only ever uses string properties).
func (e *ToolExecutor) Execute(_ context.Context, call ToolCall) string {
	var args map[string]string
	if call.Arguments != "" {
		if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
			return fmt.Sprintf("erro: argumentos invalidos: %v", err)
		}
	}
	switch call.Name {
	case "list_files":
		return e.listFiles(args["path"])
	case "read_file":
		return e.readFile(args["path"])
	case "write_file":
		return e.writeFile(args["path"], args["content"])
	default:
		return fmt.Sprintf("erro: ferramenta desconhecida %q", call.Name)
	}
}

func (e *ToolExecutor) listFiles(rel string) string {
	dir, err := e.resolve(rel)
	if err != nil {
		return "erro: " + err.Error()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "erro: " + err.Error()
	}
	var names []string
	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return "(vazio)"
	}
	sort.Strings(names)
	return strings.Join(names, "\n")
}

func (e *ToolExecutor) readFile(rel string) string {
	path, err := e.resolve(rel)
	if err != nil {
		return "erro: " + err.Error()
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "erro: " + err.Error()
	}
	return string(content)
}

func (e *ToolExecutor) writeFile(rel, content string) string {
	path, err := e.resolve(rel)
	if err != nil {
		return "erro: " + err.Error()
	}
	old, readErr := os.ReadFile(path)
	existed := readErr == nil

	if e.Confirm != nil && !e.Confirm(rel, existed, string(old), content) {
		return "rejeitado pelo usuario: nenhuma alteracao foi gravada"
	}

	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "erro: " + err.Error()
		}
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "erro: " + err.Error()
	}
	if existed {
		return "gravado com sucesso (arquivo existente substituido)"
	}
	return "gravado com sucesso (arquivo novo criado)"
}
