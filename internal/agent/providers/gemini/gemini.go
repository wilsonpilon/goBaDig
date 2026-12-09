// Package gemini implements agent.Provider on top of the official
// Google Gemini Go SDK (google.golang.org/genai), using the plain
// client.Models.GenerateContent call (no automatic tool-use loop
// exists in this SDK the way the Anthropic one has a Tool Runner -
// the manual loop agent.Agent already drives is the only shape
// available here anyway).
package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"google.golang.org/genai"

	"github.com/wilsonpilon/goBaDig/internal/agent"
)

// DefaultModel is suggested when configuring this provider for the
// first time - Gemini 4 Carbon, Google's strongest reasoning model as
// of this writing, described by Google's own docs as built for
// "complex software engineering" work, which fits this agent's use
// case (reading/writing project files) better than the faster/
// cheaper Hydrogen or Flash tiers.
const DefaultModel = "gemini-4-carbon"

// Provider implements agent.Provider against the Gemini API.
// BaseURL/HTTPClient are only ever set by tests (a httptest.Server
// URL and its client); real callers should leave them zero.
type Provider struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

// New builds a Provider for one API key/model pair.
func New(apiKey, model string) *Provider {
	return &Provider{APIKey: apiKey, Model: model}
}

func (p *Provider) Name() string { return "gemini" }

func (p *Provider) client(ctx context.Context) (*genai.Client, error) {
	return genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  p.APIKey,
		Backend: genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{
			BaseURL: p.BaseURL,
		},
		HTTPClient: p.HTTPClient,
	})
}

// Send implements agent.Provider: calls Models.GenerateContent and
// decodes the response's text and function calls back into a
// provider-agnostic agent.Response.
func (p *Provider) Send(ctx context.Context, messages []agent.Message, tools []agent.Tool) (agent.Response, error) {
	client, err := p.client(ctx)
	if err != nil {
		return agent.Response{}, fmt.Errorf("criar cliente Gemini: %w", err)
	}

	var config *genai.GenerateContentConfig
	if geminiTools := toGeminiTools(tools); len(geminiTools) > 0 {
		config = &genai.GenerateContentConfig{Tools: geminiTools}
	}

	resp, err := client.Models.GenerateContent(ctx, p.Model, toGeminiContents(messages), config)
	if err != nil {
		return agent.Response{}, fmt.Errorf("chamar Gemini: %w", err)
	}

	out := agent.Response{Text: resp.Text()}
	for i, fc := range resp.FunctionCalls() {
		id := fc.ID
		if id == "" {
			// The plain Gemini API (unlike Vertex AI's agent
			// features) does not always hand back a call id - a
			// synthetic one just needs to round-trip through
			// toGeminiContents below so the matching
			// FunctionResponse can be built.
			id = fmt.Sprintf("%s-%d", fc.Name, i)
		}
		args, err := json.Marshal(fc.Args)
		if err != nil {
			args = []byte("{}")
		}
		out.ToolCalls = append(out.ToolCalls, agent.ToolCall{ID: id, Name: fc.Name, Arguments: string(args)})
	}
	return out, nil
}

// toGeminiContents translates the provider-agnostic conversation into
// Gemini's own Content/Part shape. agent.Message's RoleTool entries
// carry only a ToolCallID, not the tool's name, but Gemini's
// FunctionResponse needs Name (ID is optional and not always even
// returned by the model - see Send above) - idToName is built first
// from the preceding RoleAssistant messages' ToolCalls so each
// RoleTool entry can be translated on its own.
func toGeminiContents(messages []agent.Message) []*genai.Content {
	idToName := map[string]string{}
	for _, m := range messages {
		if m.Role != agent.RoleAssistant {
			continue
		}
		for _, tc := range m.ToolCalls {
			idToName[tc.ID] = tc.Name
		}
	}

	out := make([]*genai.Content, 0, len(messages))
	for _, m := range messages {
		switch m.Role {
		case agent.RoleUser:
			out = append(out, &genai.Content{Role: genai.RoleUser, Parts: []*genai.Part{{Text: m.Content}}})
		case agent.RoleAssistant:
			var parts []*genai.Part
			if m.Content != "" {
				parts = append(parts, &genai.Part{Text: m.Content})
			}
			for _, tc := range m.ToolCalls {
				var args map[string]any
				_ = json.Unmarshal([]byte(tc.Arguments), &args)
				parts = append(parts, &genai.Part{FunctionCall: &genai.FunctionCall{ID: tc.ID, Name: tc.Name, Args: args}})
			}
			out = append(out, &genai.Content{Role: genai.RoleModel, Parts: parts})
		case agent.RoleTool:
			out = append(out, &genai.Content{Role: genai.RoleUser, Parts: []*genai.Part{{FunctionResponse: &genai.FunctionResponse{
				ID:       m.ToolCallID,
				Name:     idToName[m.ToolCallID],
				Response: map[string]any{"output": m.Content},
			}}}})
		}
	}
	return out
}

// toGeminiTools translates agent.Tool's generic JSON Schema into
// Gemini's FunctionDeclaration.ParametersJsonSchema, which (unlike
// Claude's input_schema) accepts a raw JSON Schema value directly -
// no need to pick apart properties/required the way the Claude
// provider does.
func toGeminiTools(tools []agent.Tool) []*genai.Tool {
	if len(tools) == 0 {
		return nil
	}
	decls := make([]*genai.FunctionDeclaration, len(tools))
	for i, t := range tools {
		decls[i] = &genai.FunctionDeclaration{
			Name:                 t.Name,
			Description:          t.Description,
			ParametersJsonSchema: json.RawMessage(t.Parameters),
		}
	}
	return []*genai.Tool{{FunctionDeclarations: decls}}
}
