// Package venice implements agent.Provider on top of Venice AI's
// chat completions API (https://docs.venice.ai), which follows the
// same request/response shape as OpenAI's: messages/tools/tool_calls,
// a tool result fed back as {"role":"tool","tool_call_id",...}.
package venice

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/wilsonpilon/goBaDig/internal/agent"
)

// DefaultBaseURL is Venice AI's own API root.
const DefaultBaseURL = "https://api.venice.ai/api/v1"

// Provider implements agent.Provider against Venice AI. BaseURL and
// Client are only ever overridden by tests (a httptest.Server URL and
// a short-timeout client); real callers should leave them zero.
type Provider struct {
	APIKey  string
	Model   string
	BaseURL string
	Client  *http.Client
}

// New builds a Provider for one API key/model pair.
func New(apiKey, model string) *Provider {
	return &Provider{APIKey: apiKey, Model: model}
}

func (p *Provider) Name() string { return "venice" }

func (p *Provider) baseURL() string {
	if p.BaseURL != "" {
		return p.BaseURL
	}
	return DefaultBaseURL
}

func (p *Provider) client() *http.Client {
	if p.Client != nil {
		return p.Client
	}
	return &http.Client{Timeout: 60 * time.Second}
}

// --- wire format: Venice AI's OpenAI-compatible chat/completions ---

type wireMessage struct {
	Role       string         `json:"role"`
	Content    string         `json:"content"`
	ToolCalls  []wireToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

type wireToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"`
	Function wireFunctionCall `json:"function"`
}

type wireFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type wireTool struct {
	Type     string       `json:"type"`
	Function wireFunction `json:"function"`
}

type wireFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type wireRequest struct {
	Model    string        `json:"model"`
	Messages []wireMessage `json:"messages"`
	Tools    []wireTool    `json:"tools,omitempty"`
}

type wireResponse struct {
	Choices []struct {
		Message wireMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func toWireMessages(messages []agent.Message) []wireMessage {
	out := make([]wireMessage, len(messages))
	for i, m := range messages {
		wm := wireMessage{Role: string(m.Role), Content: m.Content, ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			wm.ToolCalls = append(wm.ToolCalls, wireToolCall{
				ID:       tc.ID,
				Type:     "function",
				Function: wireFunctionCall{Name: tc.Name, Arguments: tc.Arguments},
			})
		}
		out[i] = wm
	}
	return out
}

func toWireTools(tools []agent.Tool) []wireTool {
	out := make([]wireTool, len(tools))
	for i, t := range tools {
		out[i] = wireTool{Type: "function", Function: wireFunction{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.Parameters,
		}}
	}
	return out
}

// Send implements agent.Provider: POSTs /chat/completions and decodes
// the first choice back into a provider-agnostic agent.Response.
func (p *Provider) Send(ctx context.Context, messages []agent.Message, tools []agent.Tool) (agent.Response, error) {
	reqBody := wireRequest{Model: p.Model, Messages: toWireMessages(messages), Tools: toWireTools(tools)}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return agent.Response{}, fmt.Errorf("codificar requisicao: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL()+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return agent.Response{}, fmt.Errorf("montar requisicao: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.client().Do(req)
	if err != nil {
		return agent.Response{}, fmt.Errorf("chamar Venice AI: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return agent.Response{}, fmt.Errorf("ler resposta da Venice AI: %w", err)
	}

	var wireResp wireResponse
	if jsonErr := json.Unmarshal(body, &wireResp); jsonErr != nil {
		return agent.Response{}, fmt.Errorf("resposta invalida da Venice AI (HTTP %d): %s", resp.StatusCode, body)
	}
	if resp.StatusCode != http.StatusOK {
		if wireResp.Error != nil && wireResp.Error.Message != "" {
			return agent.Response{}, fmt.Errorf("Venice AI (HTTP %d): %s", resp.StatusCode, wireResp.Error.Message)
		}
		return agent.Response{}, fmt.Errorf("Venice AI (HTTP %d): %s", resp.StatusCode, body)
	}
	if len(wireResp.Choices) == 0 {
		return agent.Response{}, fmt.Errorf("Venice AI nao retornou nenhuma resposta")
	}

	msg := wireResp.Choices[0].Message
	out := agent.Response{Text: msg.Content}
	for _, tc := range msg.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, agent.ToolCall{ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments})
	}
	return out, nil
}
