package venice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
)

type modelsResponse struct {
	Data []struct {
		ID   string `json:"id"`
		Spec struct {
			Capabilities struct {
				SupportsFunctionCalling bool `json:"supportsFunctionCalling"`
			} `json:"capabilities"`
		} `json:"model_spec"`
	} `json:"data"`
}

// ListFunctionModels returns the IDs of every text model Venice AI
// reports as capable of function/tool calling (GET
// /models?type=text, filtered on model_spec.capabilities.
// supportsFunctionCalling), sorted. Used only by the TUI's provider
// setup form, so the user can pick a model instead of typing its ID
// from memory.
func (p *Provider) ListFunctionModels(ctx context.Context) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL()+"/models?type=text", nil)
	if err != nil {
		return nil, fmt.Errorf("montar requisicao: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.APIKey)

	resp, err := p.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("chamar Venice AI: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta da Venice AI: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Venice AI (HTTP %d): %s", resp.StatusCode, body)
	}

	var parsed modelsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("resposta invalida da Venice AI: %w", err)
	}

	var models []string
	for _, m := range parsed.Data {
		if m.Spec.Capabilities.SupportsFunctionCalling {
			models = append(models, m.ID)
		}
	}
	sort.Strings(models)
	return models, nil
}
