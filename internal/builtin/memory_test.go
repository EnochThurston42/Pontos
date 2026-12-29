package builtin

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/EnochThurston42/Pontos/internal/capability"
	"github.com/EnochThurston42/Pontos/internal/memory"
)

func TestMemoryRecallCapability(t *testing.T){
	ctx:=context.Background()
	store,err:=memory.Open(ctx,filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer store.Close()
	if _,err:=store.Retain(ctx,memory.Memory{Kind:memory.KindWorldFact,Content:"Solar charge controller regulates battery charging",Source:"manual",Confidence:.9});err!=nil{t.Fatal(err)}
	registry:=capability.New()
	if err:=RegisterMemoryTools(registry,store);err!=nil{t.Fatal(err)}
	if err:=registry.SetPermission("memory:read",true);err!=nil{t.Fatal(err)}
	out,err:=registry.Execute(ctx,"memory_recall",[]byte(`{"query":"charge controller"}`));if err!=nil{t.Fatal(err)}
	if !contains(string(out),"Solar charge controller"){t.Fatalf("unexpected output: %s",out)}
	if _,err:=registry.Execute(ctx,"memory_recall",[]byte(`{"query":""}`));err==nil{t.Fatal("expected empty query error")}
}
func contains(s,sub string)bool{for i:=0;i+len(sub)<=len(s);i++{if s[i:i+len(sub)]==sub{return true}};return false}
