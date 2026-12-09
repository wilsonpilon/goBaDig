package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestToolExecutorListFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	e := NewToolExecutor(root, nil)

	got := e.Execute(context.Background(), ToolCall{Name: "list_files", Arguments: `{"path":""}`})
	if got != "a.go\nsub/" {
		t.Fatalf("list_files = %q, want %q", got, "a.go\nsub/")
	}
}

func TestToolExecutorReadFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := NewToolExecutor(root, nil)

	got := e.Execute(context.Background(), ToolCall{Name: "read_file", Arguments: `{"path":"a.go"}`})
	if got != "package a" {
		t.Fatalf("read_file = %q, want %q", got, "package a")
	}
}

func TestToolExecutorRejectsPathEscapingRoot(t *testing.T) {
	root := t.TempDir()
	e := NewToolExecutor(root, nil)

	got := e.Execute(context.Background(), ToolCall{Name: "read_file", Arguments: `{"path":"../outside.txt"}`})
	if got[:5] != "erro:" {
		t.Fatalf("read_file(../outside.txt) = %q, want an error", got)
	}
}

func TestToolExecutorRejectsDotGit(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git", "config"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := NewToolExecutor(root, nil)

	got := e.Execute(context.Background(), ToolCall{Name: "read_file", Arguments: `{"path":".git/config"}`})
	if got[:5] != "erro:" {
		t.Fatalf("read_file(.git/config) = %q, want an error", got)
	}
}

func TestToolExecutorWriteFileAsksForConfirmation(t *testing.T) {
	root := t.TempDir()
	var gotPath, gotOld, gotNew string
	var gotExisted bool
	e := NewToolExecutor(root, func(path string, existed bool, oldContent, newContent string) bool {
		gotPath, gotExisted, gotOld, gotNew = path, existed, oldContent, newContent
		return true
	})

	got := e.Execute(context.Background(), ToolCall{Name: "write_file", Arguments: `{"path":"novo.txt","content":"ola"}`})
	if got != "gravado com sucesso (arquivo novo criado)" {
		t.Fatalf("write_file result = %q", got)
	}
	if gotPath != "novo.txt" || gotExisted || gotOld != "" || gotNew != "ola" {
		t.Fatalf("Confirm called with (%q, %v, %q, %q)", gotPath, gotExisted, gotOld, gotNew)
	}
	content, err := os.ReadFile(filepath.Join(root, "novo.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "ola" {
		t.Fatalf("file content = %q, want %q", content, "ola")
	}
}

func TestToolExecutorWriteFileRejectedByUserDoesNotWrite(t *testing.T) {
	root := t.TempDir()
	e := NewToolExecutor(root, func(string, bool, string, string) bool { return false })

	got := e.Execute(context.Background(), ToolCall{Name: "write_file", Arguments: `{"path":"novo.txt","content":"ola"}`})
	if got != "rejeitado pelo usuario: nenhuma alteracao foi gravada" {
		t.Fatalf("write_file result = %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "novo.txt")); !os.IsNotExist(err) {
		t.Fatalf("file should not have been created, stat err = %v", err)
	}
}

func TestToolExecutorWriteFileReportsExistingContentToConfirm(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("velho"), 0o644); err != nil {
		t.Fatal(err)
	}
	var gotExisted bool
	var gotOld string
	e := NewToolExecutor(root, func(_ string, existed bool, oldContent, _ string) bool {
		gotExisted, gotOld = existed, oldContent
		return true
	})

	e.Execute(context.Background(), ToolCall{Name: "write_file", Arguments: `{"path":"a.txt","content":"novo"}`})
	if !gotExisted || gotOld != "velho" {
		t.Fatalf("Confirm existed/old = %v/%q, want true/%q", gotExisted, gotOld, "velho")
	}
}
