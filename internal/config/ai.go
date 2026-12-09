package config

import (
	"database/sql"
	"errors"
	"fmt"
)

// ErrNoAIProvider mirrors ErrNoActiveTheme/ErrOptionNotSet: returned
// by GetAIProvider/ActiveAIProvider when no provider has ever been
// configured.
var ErrNoAIProvider = errors.New("no AI provider is configured")

func createAISchema(db *sql.DB) error {
	const providers = `
CREATE TABLE IF NOT EXISTS ai_providers (
    provider TEXT PRIMARY KEY,
    api_key TEXT NOT NULL,
    model TEXT NOT NULL DEFAULT ''
);`
	if _, err := db.Exec(providers); err != nil {
		return fmt.Errorf("create ai_providers table: %w", err)
	}
	const active = `
CREATE TABLE IF NOT EXISTS ai_active_provider (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    provider TEXT NOT NULL
);`
	if _, err := db.Exec(active); err != nil {
		return fmt.Errorf("create ai_active_provider table: %w", err)
	}
	return nil
}

// SetAIProvider stores (or updates) one provider's API key and
// chosen model - the agent panel's own provider-setup form.
func (s *Store) SetAIProvider(provider, apiKey, model string) error {
	if _, err := s.db.Exec(`
INSERT INTO ai_providers (provider, api_key, model) VALUES (?, ?, ?)
ON CONFLICT(provider) DO UPDATE SET api_key = excluded.api_key, model = excluded.model`, provider, apiKey, model); err != nil {
		return fmt.Errorf("save AI provider %q: %w", provider, err)
	}
	return nil
}

// GetAIProvider reads back one provider's stored API key and model.
// Returns ErrNoAIProvider if it was never configured.
func (s *Store) GetAIProvider(provider string) (apiKey, model string, err error) {
	err = s.db.QueryRow(`SELECT api_key, model FROM ai_providers WHERE provider = ?`, provider).Scan(&apiKey, &model)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", fmt.Errorf("%w: %s", ErrNoAIProvider, provider)
	}
	if err != nil {
		return "", "", fmt.Errorf("load AI provider %q: %w", provider, err)
	}
	return apiKey, model, nil
}

// SetActiveAIProvider records which configured provider the agent
// panel should use by default the next time it opens.
func (s *Store) SetActiveAIProvider(provider string) error {
	if _, err := s.db.Exec(`
INSERT INTO ai_active_provider (id, provider) VALUES (1, ?)
ON CONFLICT(id) DO UPDATE SET provider = excluded.provider`, provider); err != nil {
		return fmt.Errorf("save active AI provider: %w", err)
	}
	return nil
}

// ActiveAIProvider returns the provider name set by
// SetActiveAIProvider. Returns ErrNoAIProvider if none was ever set.
func (s *Store) ActiveAIProvider() (string, error) {
	var provider string
	err := s.db.QueryRow(`SELECT provider FROM ai_active_provider WHERE id = 1`).Scan(&provider)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoAIProvider
	}
	if err != nil {
		return "", fmt.Errorf("load active AI provider: %w", err)
	}
	return provider, nil
}
