package agent

import (
	"context"
	"errors"
	"testing"
)

// fakeProvider replays a fixed sequence of Response values, one per
// Send call - no network, no real wire format.
type fakeProvider struct {
	responses []Response
	calls     int
	err       error
}

func (p *fakeProvider) Name() string { return "fake" }

func (p *fakeProvider) Send(_ context.Context, _ []Message, _ []Tool) (Response, error) {
	if p.err != nil {
		return Response{}, p.err
	}
	if p.calls >= len(p.responses) {
		return Response{}, errors.New("fakeProvider: ran out of canned responses")
	}
	resp := p.responses[p.calls]
	p.calls++
	return resp, nil
}

// fakeExecutor records every call it is handed and returns a fixed
// result string per call name.
type fakeExecutor struct {
	results map[string]string
	calls   []ToolCall
}

func (e *fakeExecutor) Execute(_ context.Context, call ToolCall) string {
	e.calls = append(e.calls, call)
	return e.results[call.Name]
}

func TestUserTurnReturnsTextWhenNoToolCalls(t *testing.T) {
	provider := &fakeProvider{responses: []Response{{Text: "ola!"}}}
	a := New(provider, nil, &fakeExecutor{})

	got, err := a.UserTurn(context.Background(), "oi")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ola!" {
		t.Fatalf("UserTurn() = %q, want %q", got, "ola!")
	}
}

func TestUserTurnExecutesEachToolCallAndFeedsResultBack(t *testing.T) {
	provider := &fakeProvider{responses: []Response{
		{ToolCalls: []ToolCall{
			{ID: "1", Name: "list_files", Arguments: `{"path":""}`},
			{ID: "2", Name: "read_file", Arguments: `{"path":"a.go"}`},
		}},
		{Text: "pronto"},
	}}
	exec := &fakeExecutor{results: map[string]string{
		"list_files": "a.go\nb.go",
		"read_file":  "package a",
	}}
	a := New(provider, Tools(), exec)

	got, err := a.UserTurn(context.Background(), "liste e leia")
	if err != nil {
		t.Fatal(err)
	}
	if got != "pronto" {
		t.Fatalf("UserTurn() = %q, want %q", got, "pronto")
	}
	if len(exec.calls) != 2 {
		t.Fatalf("executed %d tool calls, want 2: %+v", len(exec.calls), exec.calls)
	}
	if exec.calls[0].Name != "list_files" || exec.calls[1].Name != "read_file" {
		t.Fatalf("tool calls executed out of order: %+v", exec.calls)
	}
}

func TestUserTurnStopsAfterMaxStepsIfModelNeverFinishes(t *testing.T) {
	responses := make([]Response, 0, maxSteps+1)
	for range maxSteps + 1 {
		responses = append(responses, Response{ToolCalls: []ToolCall{{ID: "1", Name: "list_files"}}})
	}
	provider := &fakeProvider{responses: responses}
	exec := &fakeExecutor{results: map[string]string{"list_files": "ok"}}
	a := New(provider, Tools(), exec)

	_, err := a.UserTurn(context.Background(), "nunca pare")
	if err == nil {
		t.Fatal("UserTurn(): want an error after exceeding maxSteps, got nil")
	}
}

func TestUserTurnReturnsProviderError(t *testing.T) {
	wantErr := errors.New("boom")
	provider := &fakeProvider{err: wantErr}
	a := New(provider, nil, &fakeExecutor{})

	_, err := a.UserTurn(context.Background(), "oi")
	if !errors.Is(err, wantErr) {
		t.Fatalf("UserTurn() err = %v, want it to wrap %v", err, wantErr)
	}
}

func TestUserTurnEmitsEventsForEachStep(t *testing.T) {
	provider := &fakeProvider{responses: []Response{
		{ToolCalls: []ToolCall{{ID: "1", Name: "read_file", Arguments: `{"path":"a.go"}`}}},
		{Text: "pronto"},
	}}
	exec := &fakeExecutor{results: map[string]string{"read_file": "conteudo"}}
	a := New(provider, Tools(), exec)

	var kinds []EventKind
	a.OnEvent = func(e Event) { kinds = append(kinds, e.Kind) }

	if _, err := a.UserTurn(context.Background(), "leia"); err != nil {
		t.Fatal(err)
	}
	want := []EventKind{EventToolCall, EventToolResult, EventAssistantText}
	if len(kinds) != len(want) {
		t.Fatalf("emitted %v events, want %v", kinds, want)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("event[%d] = %v, want %v (full: %v)", i, kinds[i], want[i], kinds)
		}
	}
}
