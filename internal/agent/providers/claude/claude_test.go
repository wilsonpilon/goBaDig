package claude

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
	var gotAuth, gotVersion string
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotVersion = r.Header.Get("anthropic-version")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"test-model","content":[{"type":"text","text":"ola"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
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
	if gotAuth != "Bearer test-key" {
		t.Fatalf("Authorization header = %q, want %q", gotAuth, "Bearer test-key")
	}
	if gotVersion == "" {
		t.Fatal("anthropic-version header was not sent")
	}
	if gotBody["model"] != "test-model" {
		t.Fatalf("request model = %v, want %q", gotBody["model"], "test-model")
	}
	msgs, _ := gotBody["messages"].([]any)
	if len(msgs) != 1 {
		t.Fatalf("request messages = %v, want 1 entry", gotBody["messages"])
	}
	toolsSent, _ := gotBody["tools"].([]any)
	if len(toolsSent) != 1 {
		t.Fatalf("request tools = %v, want 1 entry", gotBody["tools"])
	}
	toolDef, _ := toolsSent[0].(map[string]any)
	if toolDef["name"] != "read_file" {
		t.Fatalf("request tools[0].name = %v, want %q", toolDef["name"], "read_file")
	}
	schema, _ := toolDef["input_schema"].(map[string]any)
	if schema["type"] != "object" {
		t.Fatalf("request tools[0].input_schema = %v, want type=object", schema)
	}
}

func TestSendParsesToolUseFromResponse(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"test-model","content":[
			{"type":"tool_use","id":"toolu_1","name":"read_file","input":{"path":"a.go"}}
		],"stop_reason":"tool_use","usage":{"input_tokens":1,"output_tokens":1}}`))
	})

	resp, err := p.Send(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("resp.ToolCalls = %+v, want 1 entry", resp.ToolCalls)
	}
	call := resp.ToolCalls[0]
	if call.ID != "toolu_1" || call.Name != "read_file" || call.Arguments != `{"path":"a.go"}` {
		t.Fatalf("resp.ToolCalls[0] = %+v", call)
	}
}

func TestSendCoalescesConsecutiveToolResultsIntoOneUserMessage(t *testing.T) {
	var gotBody map[string]any
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"test-model","content":[{"type":"text","text":"pronto"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`))
	})

	messages := []agent.Message{
		{Role: agent.RoleUser, Content: "liste e leia"},
		{Role: agent.RoleAssistant, ToolCalls: []agent.ToolCall{
			{ID: "t1", Name: "list_files", Arguments: `{"path":""}`},
			{ID: "t2", Name: "read_file", Arguments: `{"path":"a.go"}`},
		}},
		{Role: agent.RoleTool, Content: "a.go", ToolCallID: "t1"},
		{Role: agent.RoleTool, Content: "package a", ToolCallID: "t2"},
	}
	if _, err := p.Send(context.Background(), messages, nil); err != nil {
		t.Fatal(err)
	}

	msgs, _ := gotBody["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("request messages = %v, want 3 entries (user, assistant, one coalesced tool-result user)", msgs)
	}
	toolResultMsg, _ := msgs[2].(map[string]any)
	if toolResultMsg["role"] != "user" {
		t.Fatalf("messages[2].role = %v, want %q", toolResultMsg["role"], "user")
	}
	content, _ := toolResultMsg["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("messages[2].content = %v, want 2 tool_result blocks coalesced into one message", content)
	}
}

func TestSendReturnsErrorOnHTTPFailure(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	})

	_, err := p.Send(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("Send(): want an error for HTTP 401, got nil")
	}
}
