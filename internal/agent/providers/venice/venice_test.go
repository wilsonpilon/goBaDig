package venice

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
	return &Provider{APIKey: "test-key", Model: "test-model", BaseURL: server.URL, Client: server.Client()}
}

func TestSendBuildsExpectedRequestBody(t *testing.T) {
	var gotBody wireRequest
	var gotAuth string
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ola"}}]}`))
	})

	messages := []agent.Message{{Role: agent.RoleUser, Content: "oi"}}
	tools := []agent.Tool{{Name: "read_file", Description: "le um arquivo", Parameters: json.RawMessage(`{"type":"object"}`)}}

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
	if gotBody.Model != "test-model" {
		t.Fatalf("request model = %q, want %q", gotBody.Model, "test-model")
	}
	if len(gotBody.Messages) != 1 || gotBody.Messages[0].Role != "user" || gotBody.Messages[0].Content != "oi" {
		t.Fatalf("request messages = %+v", gotBody.Messages)
	}
	if len(gotBody.Tools) != 1 || gotBody.Tools[0].Type != "function" || gotBody.Tools[0].Function.Name != "read_file" {
		t.Fatalf("request tools = %+v", gotBody.Tools)
	}
}

func TestSendParsesToolCallsFromResponse(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{
			"role":"assistant",
			"content":"",
			"tool_calls":[{"id":"call_1","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"a.go\"}"}}]
		}}]}`))
	})

	resp, err := p.Send(context.Background(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("resp.ToolCalls = %+v, want 1 entry", resp.ToolCalls)
	}
	call := resp.ToolCalls[0]
	if call.ID != "call_1" || call.Name != "read_file" || call.Arguments != `{"path":"a.go"}` {
		t.Fatalf("resp.ToolCalls[0] = %+v", call)
	}
}

func TestSendForwardsToolResultAsToolRoleMessage(t *testing.T) {
	var gotBody wireRequest
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"pronto"}}]}`))
	})

	messages := []agent.Message{
		{Role: agent.RoleUser, Content: "leia a.go"},
		{Role: agent.RoleAssistant, ToolCalls: []agent.ToolCall{{ID: "call_1", Name: "read_file", Arguments: `{"path":"a.go"}`}}},
		{Role: agent.RoleTool, Content: "package a", ToolCallID: "call_1"},
	}
	if _, err := p.Send(context.Background(), messages, nil); err != nil {
		t.Fatal(err)
	}

	if len(gotBody.Messages) != 3 {
		t.Fatalf("request messages = %+v, want 3", gotBody.Messages)
	}
	toolMsg := gotBody.Messages[2]
	if toolMsg.Role != "tool" || toolMsg.ToolCallID != "call_1" || toolMsg.Content != "package a" {
		t.Fatalf("tool result message = %+v", toolMsg)
	}
	assistantMsg := gotBody.Messages[1]
	if len(assistantMsg.ToolCalls) != 1 || assistantMsg.ToolCalls[0].Function.Name != "read_file" {
		t.Fatalf("assistant message tool_calls = %+v", assistantMsg.ToolCalls)
	}
}

func TestSendReturnsErrorOnHTTPFailure(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	})

	_, err := p.Send(context.Background(), nil, nil)
	if err == nil {
		t.Fatal("Send(): want an error for HTTP 401, got nil")
	}
}

func TestListFunctionModelsFiltersByCapability(t *testing.T) {
	p := newTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"model-a","model_spec":{"capabilities":{"supportsFunctionCalling":true}}},
			{"id":"model-b","model_spec":{"capabilities":{"supportsFunctionCalling":false}}}
		]}`))
	})

	got, err := p.ListFunctionModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "model-a" {
		t.Fatalf("ListFunctionModels() = %v, want [model-a]", got)
	}
}
