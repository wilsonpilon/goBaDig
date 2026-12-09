// Package agent implements a provider-agnostic AI chat/tool-calling
// loop: a Provider talks to one AI backend's own wire format, Agent
// drives the multi-step conversation (user message -> model reply,
// possibly with tool calls -> tool results fed back -> repeat) until
// the model answers with plain text, and Executor is whoever actually
// runs a tool call (see tools.go for the sandboxed filesystem one).
// Nothing here knows about any specific provider's HTTP format or any
// UI - see internal/agent/providers/venice for the first Provider and
// internal/tui for the first caller.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
)

// Role is one message's speaker, using the same three roles every
// provider's chat-completions-style API agrees on (user/assistant/
// tool), even though the wire spelling differs per provider.
type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ToolCall is one invocation a model asked for: Arguments is the raw
// JSON object the model produced for Tool.Parameters's schema -
// Executor.Execute is the only thing that ever parses it.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Message is one turn of the conversation, provider-agnostic.
// ToolCalls is set on an assistant message that calls one or more
// tools instead of (or in addition to) answering in Content.
// ToolCallID is set on a RoleTool message: which ToolCall.ID it is
// the result of.
type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall
	ToolCallID string
}

// Tool describes one function the model may call. Parameters is a
// JSON Schema object, passed through to the provider's own wire
// format unchanged.
type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

// Response is one model turn: Text is whatever the model said (may be
// empty when it only calls tools), ToolCalls is what it asked to run.
type Response struct {
	Text      string
	ToolCalls []ToolCall
}

// Provider talks to one AI backend's chat/completions-style API,
// translating Message/Tool to and from its own wire format.
type Provider interface {
	Name() string
	Send(ctx context.Context, messages []Message, tools []Tool) (Response, error)
}

// Executor runs one tool call and returns its result as text, fed
// back to the model as a RoleTool message. It never returns an error:
// a failure (bad path, rejected write, ...) is reported back to the
// MODEL as the result text, so it can react, instead of aborting the
// whole turn.
type Executor interface {
	Execute(ctx context.Context, call ToolCall) string
}

// EventKind identifies which kind of step UserTurn just emitted via
// Agent.OnEvent - lets a caller (the TUI panel) show progress
// (which file is being read/written) instead of only the final text.
type EventKind int

const (
	EventAssistantText EventKind = iota
	EventToolCall
	EventToolResult
)

// Event is one step of UserTurn's loop. Text is set for
// EventAssistantText; Call for EventToolCall/EventToolResult; Result
// for EventToolResult.
type Event struct {
	Kind   EventKind
	Text   string
	Call   ToolCall
	Result string
}

// maxSteps bounds UserTurn's tool-calling loop: a model that keeps
// asking for another tool call forever (or a tool that always
// provokes another call) can never run past this many round trips.
const maxSteps = 12

// Agent drives one conversation against one Provider, with one fixed
// Tools/Exec pair. Zero value is not usable - build with New.
type Agent struct {
	Provider Provider
	Tools    []Tool
	Exec     Executor
	OnEvent  func(Event)

	messages []Message
}

// New builds an Agent ready for UserTurn, with an empty conversation.
func New(provider Provider, tools []Tool, exec Executor) *Agent {
	return &Agent{Provider: provider, Tools: tools, Exec: exec}
}

func (a *Agent) emit(e Event) {
	if a.OnEvent != nil {
		a.OnEvent(e)
	}
}

// UserTurn appends text as a new user message, then drives the
// tool-calling loop - executing every tool call the model asks for,
// in sequence, feeding each result back - until the model answers
// with no further tool calls, and returns that final text. Returns an
// error only for a Provider failure (network, auth, ...) or for
// exceeding maxSteps; a tool failure or a rejected write is instead
// folded into the conversation as that tool's result, so the model
// itself sees it and can respond.
func (a *Agent) UserTurn(ctx context.Context, text string) (string, error) {
	a.messages = append(a.messages, Message{Role: RoleUser, Content: text})
	for range maxSteps {
		resp, err := a.Provider.Send(ctx, a.messages, a.Tools)
		if err != nil {
			return "", fmt.Errorf("%s: %w", a.Provider.Name(), err)
		}
		a.messages = append(a.messages, Message{Role: RoleAssistant, Content: resp.Text, ToolCalls: resp.ToolCalls})

		if resp.Text != "" {
			a.emit(Event{Kind: EventAssistantText, Text: resp.Text})
		}
		if len(resp.ToolCalls) == 0 {
			return resp.Text, nil
		}

		for _, call := range resp.ToolCalls {
			a.emit(Event{Kind: EventToolCall, Call: call})
			result := a.Exec.Execute(ctx, call)
			a.emit(Event{Kind: EventToolResult, Call: call, Result: result})
			a.messages = append(a.messages, Message{Role: RoleTool, Content: result, ToolCallID: call.ID})
		}
	}
	return "", fmt.Errorf("agente: excedeu %d passos sem uma resposta final", maxSteps)
}
