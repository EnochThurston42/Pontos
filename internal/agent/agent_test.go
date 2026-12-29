package agent

import (
	"context"
	"testing"
	"time"

	"github.com/EnochThurston42/Pontos/internal/contextbudget"
	"github.com/EnochThurston42/Pontos/internal/memory"
	"github.com/EnochThurston42/Pontos/internal/model"
)

type fakeProvider struct { got model.Generation }
func(f *fakeProvider)Name()string{return "fake"}
func(f *fakeProvider)Generate(_ context.Context,g model.Generation)(model.Result,error){f.got=g;return model.Result{Text:"answer"},nil}

type fakeMemory struct{ items []memory.Memory }
func(f fakeMemory)Recall(context.Context,string,int)([]memory.Memory,error){return f.items,nil}

func TestRunAssemblesBoundedRelevantContext(t *testing.T){
	p:=&fakeProvider{}
	mem:=fakeMemory{items:[]memory.Memory{
		{Kind:memory.KindWorldFact,Content:"The island has a small power grid",Source:"field-note",Confidence:.9,RecordedAt:time.Now()},
	}}
	a,err:=New(p,mem,Config{Model:"test-model",Limits:contextbudget.Limits{InputTokens:64000,Known:true},Budget:contextbudget.Policy{InitialTokens:32000,SafetyMargin:256},MaxOutputTokens:1000})
	if err!=nil{t.Fatal(err)}
	got,err:=a.Run(context.Background(),"Explain the island power grid")
	if err!=nil{t.Fatal(err)}
	if got.Response.Text!="answer"||got.MemoriesUsed!=1{t.Fatalf("unexpected run: %+v",got)}
	if len(p.got.Messages)!=2||!contains(p.got.Messages[1].Content,"small power grid"){t.Fatalf("memory not assembled: %+v",p.got.Messages)}
}
func TestRunRejectsEmptyTask(t *testing.T){
	a,err:=New(&fakeProvider{},fakeMemory{},Config{Model:"m",Limits:contextbudget.Limits{InputTokens:32000}})
	if err!=nil{t.Fatal(err)}
	if _,err=a.Run(context.Background()," ");err==nil{t.Fatal("expected empty task error")}
}
func contains(s,sub string)bool{for i:=0;i+len(sub)<=len(s);i++{if s[i:i+len(sub)]==sub{return true}};return false}


func TestRunKeepsGraphAssociatedMemoryWithoutLexicalOverlap(t *testing.T) {
	p := &fakeProvider{}
	mem := fakeMemory{items: []memory.Memory{
		{Kind: memory.KindWorldFact, Content: "Acme manufactures solar controllers", Source: "linked-entity", Confidence: .8, RecordedAt: time.Now()},
	}}
	a, err := New(p, mem, Config{Model: "test-model", Limits: contextbudget.Limits{InputTokens: 64000, Known: true}, Budget: contextbudget.Policy{InitialTokens: 32000}, MaxOutputTokens: 1000})
	if err != nil { t.Fatal(err) }
	got, err := a.Run(context.Background(), "What do we know about Alice?")
	if err != nil { t.Fatal(err) }
	if got.MemoriesUsed != 1 || !contains(p.got.Messages[1].Content, "Acme manufactures") {
		t.Fatalf("graph-associated evidence was discarded: %+v", got)
	}
}
