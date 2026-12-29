// Package openai implements the common Chat Completions wire format.
// Provider-specific differences stay in this adapter rather than cognition.
package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/EnochThurston42/Pontos/internal/model"
)

type Config struct {
	BaseURL string
	APIPath string
	APIKey string
	Organization string
	Timeout time.Duration
	ExtraHeaders map[string]string
	TokenField string
}

type Client struct {
	config Config
	http *http.Client
}

func New(config Config) (*Client, error) {
	config.BaseURL = strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	if config.BaseURL == "" { return nil, errors.New("provider base URL is required") }
	if config.APIPath == "" { config.APIPath = "/chat/completions" }
	if !strings.HasPrefix(config.APIPath, "/") { config.APIPath = "/" + config.APIPath }
	if config.TokenField == "" { config.TokenField = "max_tokens" }
	if config.TokenField != "max_tokens" && config.TokenField != "max_completion_tokens" { return nil, errors.New("unsupported token field") }
	if config.Timeout <= 0 { config.Timeout = 90 * time.Second }
	return &Client{config:config, http:&http.Client{Timeout:config.Timeout}}, nil
}

func (c *Client) Name() string { return "openai-compatible" }

type requestMessage struct {
	Role string `json:"role"`
	Content string `json:"content"`
	Name string `json:"name,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
	ToolCalls []wireToolCall `json:"tool_calls,omitempty"`
}

type wireFunction struct {
	Name string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters json.RawMessage `json:"parameters,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}
type wireToolCall struct {
	ID string `json:"id"`
	Type string `json:"type,omitempty"`
	Function wireFunction `json:"function"`
}
type wireTool struct {
	Type string `json:"type"`
	Function wireFunction `json:"function"`
}

type wireRequest struct {
	Model string `json:"model"`
	Messages []requestMessage `json:"messages"`
	Temperature *float64 `json:"temperature,omitempty"`
	Stop []string `json:"stop,omitempty"`
	Tools []wireTool `json:"tools,omitempty"`
	ToolChoice string `json:"tool_choice,omitempty"`
}

type wireResponse struct {
	Model string `json:"model"`
	Choices []struct {
		Message struct { Content string `json:"content"`; ToolCalls []wireToolCall `json:"tool_calls"` } `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

type wireError struct { Error struct { Message string `json:"message"`; Type string `json:"type"`; Code string `json:"code"` } `json:"error"` }

func (c *Client) Generate(ctx context.Context, g model.Generation) (model.Result, error) {
	if err := model.ValidateGeneration(g); err != nil { return model.Result{}, err }
	payload := wireRequest{Model:g.Model, Temperature:g.Temperature, Stop:g.Stop}
	for _, m := range g.Messages {
		wm:=requestMessage{Role:string(m.Role),Content:m.Content,Name:m.Name,ToolCallID:m.ToolCallID}
		for _,tc:=range m.ToolCalls { wm.ToolCalls=append(wm.ToolCalls,wireToolCall{ID:tc.ID,Type:"function",Function:wireFunction{Name:tc.Name,Arguments:string(tc.Arguments)}}) }
		payload.Messages=append(payload.Messages,wm)
	}
	for _,tool:=range g.Tools { payload.Tools=append(payload.Tools,wireTool{Type:"function",Function:wireFunction{Name:tool.Name,Description:tool.Description,Parameters:tool.Parameters}}) }
	if len(payload.Tools)>0 { payload.ToolChoice="auto" }
	body, err := json.Marshal(payload)
	if err != nil { return model.Result{}, fmt.Errorf("encode request: %w", err) }
	var requestBody map[string]json.RawMessage
	if err := json.Unmarshal(body, &requestBody); err != nil { return model.Result{}, err }
	if g.MaxOutputTokens > 0 {
		value, _ := json.Marshal(g.MaxOutputTokens)
		requestBody[c.config.TokenField] = value
	}
	body, err = json.Marshal(requestBody)
	if err != nil { return model.Result{}, err }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.config.BaseURL+c.config.APIPath, bytes.NewReader(body))
	if err != nil { return model.Result{}, fmt.Errorf("create request: %w", err) }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.config.APIKey != "" { req.Header.Set("Authorization", "Bearer "+c.config.APIKey) }
	if c.config.Organization != "" { req.Header.Set("OpenAI-Organization", c.config.Organization) }
	for key, value := range c.config.ExtraHeaders { req.Header.Set(key, value) }
	resp, err := c.http.Do(req)
	if err != nil { return model.Result{}, fmt.Errorf("provider request: %w", err) }
	defer resp.Body.Close()
	const maxResponse = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil { return model.Result{}, fmt.Errorf("read provider response: %w", err) }
	if len(data) > maxResponse { return model.Result{}, errors.New("provider response exceeds 8 MiB") }
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr wireError
		if json.Unmarshal(data, &apiErr) == nil && apiErr.Error.Message != "" {
			return model.Result{}, fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, apiErr.Error.Message)
		}
		return model.Result{}, fmt.Errorf("provider returned HTTP %d", resp.StatusCode)
	}
	var decoded wireResponse
	if err := json.Unmarshal(data, &decoded); err != nil { return model.Result{}, fmt.Errorf("decode provider response: %w", err) }
	if len(decoded.Choices) == 0 { return model.Result{}, errors.New("provider response contains no choices") }
	result:=model.Result{
		Text:decoded.Choices[0].Message.Content,
		FinishReason:decoded.Choices[0].FinishReason,
		Model:decoded.Model,
		Usage:model.Usage{InputTokens:decoded.Usage.PromptTokens,OutputTokens:decoded.Usage.CompletionTokens,TotalTokens:decoded.Usage.TotalTokens},
	}
	for _,tc:=range decoded.Choices[0].Message.ToolCalls {
		result.ToolCalls=append(result.ToolCalls,model.ToolCall{ID:tc.ID,Name:tc.Function.Name,Arguments:json.RawMessage(tc.Function.Arguments)})
	}
	return result,nil
}
