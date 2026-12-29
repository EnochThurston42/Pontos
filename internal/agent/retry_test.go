package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EnochThurston42/Pontos/internal/contextbudget"
	"github.com/EnochThurston42/Pontos/internal/memory"
	"github.com/EnochThurston42/Pontos/internal/model"
)

type overflowOnceProvider struct{calls int;requests []model.Generation}
func(p *overflowOnceProvider)Name()string{return "overflow-once"}
func(p *overflowOnceProvider)Generate(_ context.Context,g model.Generation)(model.Result,error){
	p.calls++;p.requests=append(p.requests,g)
	if p.calls==1{return model.Result{},errors.New("maximum context length exceeded")}
	return model.Result{Text:"reassembled"},nil
}

func TestContextOverflowReassemblesOnceWithoutMemories(t *testing.T){
	provider:=&overflowOnceProvider{}
	memories:=fakeMemory{items:[]memory.Memory{{Kind:memory.KindWorldFact,Content:"island electrical grid details",Source:"note",Confidence:.9,RecordedAt:time.Now()}}}
	a,err:=New(provider,memories,Config{Model:"m",Limits:contextbudget.Limits{InputTokens:64000},Budget:contextbudget.Policy{InitialTokens:32000,MaximumTokens:64000,OutputReserve:1024},MaxOutputTokens:1024})
	if err!=nil{t.Fatal(err)}
	got,err:=a.Run(context.Background(),"Explain island electrical grid")
	if err!=nil{t.Fatal(err)}
	if provider.calls!=2{t.Fatalf("expected one retry, got %d calls",provider.calls)}
	if got.Response.Text!="reassembled"||got.MemoriesUsed!=0{t.Fatalf("unexpected result: %+v",got)}
	if got.Context.WorkingBudget>=32000{t.Fatalf("retry budget did not shrink: %+v",got.Context)}
	if len(provider.requests[0].Messages[1].Content)<=len(provider.requests[1].Messages[1].Content){t.Fatal("retry did not remove retrieved memory context")}
}
