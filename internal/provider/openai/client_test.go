package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/EnochThurston42/Pontos/internal/model"
)

func TestGenerateNormalizesChatCompletion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" { t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path) }
		if r.Header.Get("Authorization") != "Bearer test-key" { t.Error("authorization header missing") }
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil { t.Error(err) }
		if body["max_tokens"] != float64(120) { t.Errorf("max_tokens not sent: %#v", body) }
		_, _ = w.Write([]byte(`{"model":"resolved-model","choices":[{"message":{"content":"hello from model"},"finish_reason":"stop"}],"usage":{"prompt_tokens":12,"completion_tokens":4,"total_tokens":16}}`))
	}))
	defer server.Close()
	client, err := New(Config{BaseURL:server.URL+"/v1", APIKey:"test-key"})
	if err != nil { t.Fatal(err) }
	result, err := client.Generate(context.Background(), model.Generation{Model:"alias", MaxOutputTokens:120, Messages:[]model.Message{{Role:model.RoleUser,Content:"hello"}}})
	if err != nil { t.Fatal(err) }
	if result.Text != "hello from model" || result.Model != "resolved-model" || result.Usage.TotalTokens != 16 { t.Fatalf("unexpected result: %+v", result) }
}

func TestGenerateHandlesHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized); _, _ = w.Write([]byte(`{"error":{"message":"invalid key"}}`)) }))
	defer server.Close()
	client, _ := New(Config{BaseURL:server.URL})
	_, err := client.Generate(context.Background(), model.Generation{Model:"x",Messages:[]model.Message{{Role:model.RoleUser,Content:"hello"}}})
	if err == nil { t.Fatal("expected HTTP error") }
}

func TestGenerateMapsToolCalls(t *testing.T) {
	server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		var body struct{Tools []struct{Type string `json:"type"`;Function struct{Name string `json:"name"`} `json:"function"`} `json:"tools"`;ToolChoice string `json:"tool_choice"`}
		if err:=json.NewDecoder(r.Body).Decode(&body);err!=nil{t.Error(err)}
		if len(body.Tools)!=1||body.Tools[0].Function.Name!="memory_recall"||body.ToolChoice!="auto"{t.Errorf("tool schema not sent: %+v",body)}
		_,_=w.Write([]byte(`{"model":"m","choices":[{"message":{"content":"","tool_calls":[{"id":"call-1","type":"function","function":{"name":"memory_recall","arguments":"{\"query\":\"battery\"}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":20,"completion_tokens":8,"total_tokens":28}}`))
	}))
	defer server.Close()
	client,err:=New(Config{BaseURL:server.URL});if err!=nil{t.Fatal(err)}
	result,err:=client.Generate(context.Background(),model.Generation{
		Model:"m",Messages:[]model.Message{{Role:model.RoleUser,Content:"search memory"}},
		Tools:[]model.ToolDefinition{{Name:"memory_recall",Parameters:json.RawMessage(`{"type":"object"}`)}},
	})
	if err!=nil{t.Fatal(err)}
	if len(result.ToolCalls)!=1||result.ToolCalls[0].Name!="memory_recall"||string(result.ToolCalls[0].Arguments)!=`{"query":"battery"}`{t.Fatalf("unexpected tool calls: %+v",result.ToolCalls)}
}
