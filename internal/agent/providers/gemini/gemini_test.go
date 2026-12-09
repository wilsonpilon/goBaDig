package gemini

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wilsonpilon/goBaDig/internal/agent"
)

func newTestProvider(t *testing.T, handler http.HandlerFunc) *Provider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return &Provider{APIKey: "test-key", Model: "test-model", BaseURL: server.URL, HTTPClient: server.Client()}
}

func TestSendBuildsExpectedRequest(t *testing.T) {
	var gotBody map[string]any
	var gotAPIKey string
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		gotAPIKey = r.Header.Get("x-goog-api-key")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"ola"}]}}]}`))
	})

	messages := []agent.Message{{Role: agent.RoleUser, Content: "oi"}}
	tools := []agent.Tool{{Name: "read_file", Description: "le um arquivo", Parameters: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`)}}

	resp, err := p.Send(context.Background(), messages, tools)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "ola" {
		t.Fatalf("resp.Text = %q, want %q", resp.Text, "ola")
	}
	if gotAPIKey != "test-key" {
		t.Fatalf("x-goog-api-key header = %q, want %q", gotAPIKey, "test-key")
	}
	contents, _ := gotBody["contents"].([]any)
	if len(contents) != 1 {
		t.Fatalf("request contents = %v, want 1 entry", gotBody["contents"])
	}
	toolsSent, _ := gotBody["tools"].([]any)
	if len(toolsSent) != 1 {
		t.Fatalf("request tools = %v, want 1 entry", gotBody["tools"])
	}
	toolDef, _ := toolsSent[0].(map[string]any)
	decls, _ := toolDef["functionDeclarations"].([]any)
	if len(decls) != 1 {
		t.Fatalf("request tools[0].functionDeclarations = %v, want 1 entry", toolDef["functionDeclarations"])
	}
	decl, _ := decls[0].(map[string]any)
	if decl["name"] != "read_file" {
		t.Fatalf("request tools[0].functionDeclarations[0].name = %v, want %q", decl["name"], "read_file")
	}
	schema, _ := decl["parametersJsonSchema"].(map[string]any)
	if schema["type"] != "object" {
		t.Fatalf("request tools[0].functionDeclarations[0].parametersJsonSchema = %v, want type=object", schema)
	}
}

func TestSendParsesFunctionCallFromResponse(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[
			{"functionCall":{"id":"call_1","name":"read_file","args":{"path":"a.go"}}}
		]}}]}`))
	})

	resp, err := p.Send(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("resp.ToolCalls = %+v, want 1 entry", resp.ToolCalls)
	}
	call := resp.ToolCalls[0]
	if call.ID != "call_1" || call.Name != "read_file" {
		t.Fatalf("resp.ToolCalls[0] = %+v", call)
	}
	var args map[string]string
	if err := json.Unmarshal([]byte(call.Arguments), &args); err != nil {
		t.Fatalf("unmarshal arguments: %v", err)
	}
	if args["path"] != "a.go" {
		t.Fatalf("resp.ToolCalls[0].Arguments = %q, want path=a.go", call.Arguments)
	}
}

func TestSendSynthesizesIDWhenModelOmitsOne(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[
			{"functionCall":{"name":"list_files","args":{"path":""}}}
		]}}]}`))
	})

	resp, err := p.Send(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls) != 1 || resp.ToolCalls[0].ID == "" {
		t.Fatalf("resp.ToolCalls = %+v, want 1 entry with a non-empty synthesized ID", resp.ToolCalls)
	}
}

func TestSendBuildsFunctionResponseFromToolMessage(t *testing.T) {
	var gotBody map[string]any
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"role":"model","parts":[{"text":"pronto"}]}}]}`))
	})

	messages := []agent.Message{
		{Role: agent.RoleUser, Content: "leia a.go"},
		{Role: agent.RoleAssistant, ToolCalls: []agent.ToolCall{
			{ID: "t1", Name: "read_file", Arguments: `{"path":"a.go"}`},
		}},
		{Role: agent.RoleTool, Content: "package a", ToolCallID: "t1"},
	}
	if _, err := p.Send(context.Background(), messages, nil); err != nil {
		t.Fatal(err)
	}

	contents, _ := gotBody["contents"].([]any)
	if len(contents) != 3 {
		t.Fatalf("request contents = %v, want 3 entries", contents)
	}
	toolContent, _ := contents[2].(map[string]any)
	parts, _ := toolContent["parts"].([]any)
	part, _ := parts[0].(map[string]any)
	fr, _ := part["functionResponse"].(map[string]any)
	if fr["name"] != "read_file" {
		t.Fatalf("functionResponse.name = %v, want %q (looked up from the assistant's tool call by id)", fr["name"], "read_file")
	}
}

func TestSendReturnsErrorOnHTTPFailure(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":401,"message":"invalid api key","status":"UNAUTHENTICATED"}}`))
	})

	_, err := p.Send(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("Send(): want an error for HTTP 401, got nil")
	}
}
