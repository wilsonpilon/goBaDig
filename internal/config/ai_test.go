package config

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestSetAndGetAIProvider(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.SetAIProvider("venice", "sk-test", "some-model"); err != nil {
		t.Fatal(err)
	}
	apiKey, model, err := store.GetAIProvider("venice")
	if err != nil {
		t.Fatal(err)
	}
	if apiKey != "sk-test" || model != "some-model" {
		t.Fatalf("GetAIProvider(venice) = (%q, %q), want (%q, %q)", apiKey, model, "sk-test", "some-model")
	}
}

func TestSetAIProviderUpdatesExistingRow(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.SetAIProvider("venice", "sk-old", "model-old"); err != nil {
		t.Fatal(err)
	}
	if err := store.SetAIProvider("venice", "sk-new", "model-new"); err != nil {
		t.Fatal(err)
	}
	apiKey, model, err := store.GetAIProvider("venice")
	if err != nil {
		t.Fatal(err)
	}
	if apiKey != "sk-new" || model != "model-new" {
		t.Fatalf("GetAIProvider(venice) after update = (%q, %q), want (%q, %q)", apiKey, model, "sk-new", "model-new")
	}
}

func TestGetAIProviderBeforeConfiguredReturnsErrNoAIProvider(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if _, _, err := store.GetAIProvider("venice"); !errors.Is(err, ErrNoAIProvider) {
		t.Fatalf("GetAIProvider(venice) before SetAIProvider: err = %v, want ErrNoAIProvider", err)
	}
}

func TestActiveAIProviderRoundTrips(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if _, err := store.ActiveAIProvider(); !errors.Is(err, ErrNoAIProvider) {
		t.Fatalf("ActiveAIProvider() before SetActiveAIProvider: err = %v, want ErrNoAIProvider", err)
	}
	if err := store.SetActiveAIProvider("venice"); err != nil {
		t.Fatal(err)
	}
	got, err := store.ActiveAIProvider()
	if err != nil {
		t.Fatal(err)
	}
	if got != "venice" {
		t.Fatalf("ActiveAIProvider() = %q, want %q", got, "venice")
	}
	if err := store.SetActiveAIProvider("claude"); err != nil {
		t.Fatal(err)
	}
	got, err = store.ActiveAIProvider()
	if err != nil {
		t.Fatal(err)
	}
	if got != "claude" {
		t.Fatalf("ActiveAIProvider() after switching = %q, want %q", got, "claude")
	}
}
