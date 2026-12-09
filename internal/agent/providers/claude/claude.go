// Package claude implements agent.Provider on top of the official
// Anthropic Go SDK (Messages API), using the manual tool-use loop
// (not the SDK's automatic Tool Runner): every write_file call needs
// the user's explicit approval before the conversation continues
// (see agent.ToolExecutor.Confirm), which the automatic runner has
// no hook for pausing on - the manual loop is exactly what the SDK's
// own docs recommend for that case.
package claude

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/wilsonpilon/goBaDig/internal/agent"
)

// DefaultModel is suggested when configuring this provider for the
// first time - Claude Opus 5.5, the current default/most capable
// generally available model.
const DefaultModel = "claude-opus-5-5"

// defaultMaxTokens bounds one non-streaming request. This provider
// does not stream (same v1 scope decision as
// internal/agent/providers/venice), so it stays within the range
// that avoids hitting the SDK's own HTTP timeout for a non-streaming
// call.
const defaultMaxTokens = 16000

// Provider implements agent.Provider against Claude's Messages API.
// BaseURL/HTTPClient are only ever set by tests (a httptest.Server
// URL and its client); real callers should leave them zero.
type Provider struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient option.HTTPClient
}

// New builds a Provider for one API key/model pair.
func New(apiKey, model string) *Provider {
	return &Provider{APIKey: apiKey, Model: model}
}

func (p *Provider) Name() string { return "claude" }

func (p *Provider) client() anthropic.Client {
	opts := []option.RequestOption{option.WithAPIKey(p.APIKey)}
	if p.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(p.BaseURL))
	}
	if p.HTTPClient != nil {
		opts = append(opts, option.WithHTTPClient(p.HTTPClient))
	}
	return anthropic.NewClient(opts...)
}

// Send implements agent.Provider: POSTs /v1/messages and decodes the
// response's content blocks back into a provider-agnostic
// agent.Response (TextBlock -> Text, ToolUseBlock -> ToolCalls).
func (p *Provider) Send(ctx context.Context, messages []agent.Message, tools []agent.Tool) (agent.Response, error) {
	client := p.client()
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.Model),
		MaxTokens: defaultMaxTokens,
		Messages:  toClaudeMessages(messages),
		Tools:     toClaudeTools(tools),
	})
	if err != nil {
		return agent.Response{}, fmt.Errorf("chamar Claude: %w", err)
	}

	var out agent.Response
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.TextBlock:
			out.Text += b.Text
		case anthropic.ToolUseBlock:
			out.ToolCalls = append(out.ToolCalls, agent.ToolCall{ID: b.ID, Name: b.Name, Arguments: string(b.Input)})
		}
	}
	return out, nil
}

// toClaudeMessages translates the provider-agnostic conversation into
// Claude's own Messages shape. The one real translation: Claude wants
// every tool_result answering one assistant turn's tool_use calls
// combined into a SINGLE user message - splitting them across several
// messages "trains Claude to stop making parallel calls", per
// Anthropic's own docs - but agent.Agent appends one RoleTool
// agent.Message per call, so consecutive RoleTool entries here are
// coalesced into one user message before moving on.
func toClaudeMessages(messages []agent.Message) []anthropic.MessageParam {
	var out []anthropic.MessageParam
	for i := 0; i < len(messages); {
		m := messages[i]
		switch m.Role {
		case agent.RoleUser:
			out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
			i++
		case agent.RoleAssistant:
			var blocks []anthropic.ContentBlockParamUnion
			if m.Content != "" {
				blocks = append(blocks, anthropic.NewTextBlock(m.Content))
			}
			for _, tc := range m.ToolCalls {
				blocks = append(blocks, anthropic.ContentBlockParamUnion{OfToolUse: &anthropic.ToolUseBlockParam{
					ID:    tc.ID,
					Name:  tc.Name,
					Input: json.RawMessage(tc.Arguments),
				}})
			}
			out = append(out, anthropic.NewAssistantMessage(blocks...))
			i++
		case agent.RoleTool:
			var blocks []anthropic.ContentBlockParamUnion
			for i < len(messages) && messages[i].Role == agent.RoleTool {
				blocks = append(blocks, anthropic.NewToolResultBlock(messages[i].ToolCallID, messages[i].Content, false))
				i++
			}
			out = append(out, anthropic.NewUserMessage(blocks...))
		default:
			i++
		}
	}
	return out
}

// toClaudeTools translates agent.Tool's generic JSON Schema
// (type/properties/required) into Claude's ToolInputSchemaParam -
// every schema in agent.Tools() has exactly that shape.
func toClaudeTools(tools []agent.Tool) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, len(tools))
	for i, t := range tools {
		var schema struct {
			Properties any      `json:"properties"`
			Required   []string `json:"required"`
		}
		_ = json.Unmarshal(t.Parameters, &schema)
		out[i] = anthropic.ToolUnionParam{OfTool: &anthropic.ToolParam{
			Name:        t.Name,
			Description: anthropic.String(t.Description),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: schema.Properties,
				Required:   schema.Required,
			},
		}}
	}
	return out
}
