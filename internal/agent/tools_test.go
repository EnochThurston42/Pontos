package agent

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/EnochThurston42/Pontos/internal/capability"
	"github.com/EnochThurston42/Pontos/internal/contextbudget"
	"github.com/EnochThurston42/Pontos/internal/memory"
	"github.com/EnochThurston42/Pontos/internal/model"
)

type sequenceProvider struct { results []model.Result; requests []model.Generation }
func(p *sequenceProvider)Name()string{return "sequence"}
func(p *sequenceProvider)Generate(_ context.Context,g model.Generation)(model.Result,error){
	p.requests=append(p.requests,g)
	result:=p.results[0];p.results=p.results[1:]
	return result,nil
}

func TestAgentExecutesCapabilityThenContinues(t *testing.T){
	registry:=capability.New()
	err:=registry.Register(capability.Spec{
		Name:"lookup",Description:"A test lookup",Enabled:true,
		InputSchema:json.RawMessage(`{"type":"object","properties":{"key":{"type":"string"}},"required":["key"]}`),
		Run:func(_ context.Context,input []byte)([]byte,error){return []byte(`{"value":"found"}`),nil},
	})
	if err!=nil{t.Fatal(err)}
	provider:=&sequenceProvider{results:[]model.Result{
		{ToolCalls:[]model.ToolCall{{ID:"call-1",Name:"lookup",Arguments:json.RawMessage(`{"key":"x"}`)}}},
		{Text:"The lookup found it."},
	}}
	agent,err:=New(provider,fakeMemory{},Config{Model:"m",Limits:contextbudget.Limits{InputTokens:32000},Capabilities:registry})
	if err!=nil{t.Fatal(err)}
	got,err:=agent.Run(context.Background(),"Find the value")
	if err!=nil{t.Fatal(err)}
	if got.Response.Text!="The lookup found it."{t.Fatalf("unexpected response: %+v",got.Response)}
	if len(provider.requests)!=2{t.Fatalf("expected two model calls, got %d",len(provider.requests))}
	last:=provider.requests[1]
	if len(last.Messages)<4||last.Messages[len(last.Messages)-1].Role!=model.RoleTool||last.Messages[len(last.Messages)-1].ToolCallID!="call-1"{t.Fatalf("tool result was not returned to model: %+v",last.Messages)}
	if len(last.Tools)!=1||last.Tools[0].Name!="lookup"{t.Fatalf("tool schema not exposed: %+v",last.Tools)}
}
