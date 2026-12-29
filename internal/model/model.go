// Package model defines the provider-neutral contract used by Pontos cognition.
package model

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

type Role string

const (
	RoleSystem Role = "system"
	RoleUser Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool Role = "tool"
)

type ToolDefinition struct {
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters json.RawMessage `json:"parameters"`
}

type ToolCall struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type Message struct {
	Role Role `json:"role"`
	Content string `json:"content"`
	Name string `json:"name,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

type Generation struct {
	Model string
	Messages []Message
	MaxOutputTokens int
	Temperature *float64
	Stop []string
	Tools []ToolDefinition
}

type Usage struct {
	InputTokens int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens int `json:"total_tokens"`
}

type Result struct {
	Text string
	FinishReason string
	Usage Usage
	Model string
	ToolCalls []ToolCall
}

type Capabilities struct {
	Streaming bool
	ToolCalls bool
	JSONOutput bool
	Vision bool
	Embeddings bool
}

type ModelInfo struct {
	ID string
	Provider string
	InputLimit int
	OutputLimit int
	CombinedLimit int
	Tokenizer string
	MetadataSource string
	MetadataKnown bool
	Capabilities Capabilities
}

// Provider is intentionally small: cognition must not depend on vendor SDKs.
type Provider interface {
	Name() string
	Generate(context.Context, Generation) (Result, error)
}

func ValidateGeneration(g Generation) error {
	if strings.TrimSpace(g.Model) == "" { return errors.New("model ID is required") }
	if len(g.Messages) == 0 { return errors.New("at least one message is required") }
	for i, m := range g.Messages {
		switch m.Role {
		case RoleSystem, RoleUser, RoleAssistant, RoleTool:
		default: return errors.New("message has unsupported role at index " + itoa(i))
		}
		if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls)==0 { return errors.New("message content is empty at index " + itoa(i)) }
	}
	if g.MaxOutputTokens < 0 { return errors.New("maximum output tokens cannot be negative") }
	if g.Temperature != nil && (*g.Temperature < 0 || *g.Temperature > 2) { return errors.New("temperature must be between 0 and 2") }
	for _,tool:=range g.Tools { if strings.TrimSpace(tool.Name)=="" { return errors.New("tool name is required") }; if !json.Valid(tool.Parameters) { return errors.New("tool parameters must be valid JSON") } }
	return nil
}

func itoa(n int) string {
	if n == 0 { return "0" }
	var b [20]byte
	i := len(b)
	for n > 0 { i--; b[i] = byte('0' + n%10); n /= 10 }
	return string(b[i:])
}
