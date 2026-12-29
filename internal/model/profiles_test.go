package model

import (
	"path/filepath"
	"testing"
)

func TestProfileStoreRoundTripAndUpdate(t *testing.T){
	store:=ProfileStore{Path:filepath.Join(t.TempDir(),"models.json")}
	p:=Profile{Provider:"openai-compatible",Model:"model-a",InputLimit:128000,OutputLimit:8192,WorkingBudget:32768}
	if err:=store.Put(p);err!=nil{t.Fatal(err)}
	got,ok,err:=store.Get("OPENAI-COMPATIBLE","MODEL-A");if err!=nil{t.Fatal(err)}
	if !ok||got.InputLimit!=128000||got.WorkingBudget!=32768{t.Fatalf("unexpected profile: %+v %v",got,ok)}
	p.InputLimit=256000
	if err:=store.Put(p);err!=nil{t.Fatal(err)}
	all,err:=store.Load();if err!=nil{t.Fatal(err)}
	if len(all)!=1||all[0].InputLimit!=256000{t.Fatalf("profile was duplicated or not updated: %+v",all)}
}
func TestProfileStoreRejectsInvalidLimits(t *testing.T){
	store:=ProfileStore{Path:filepath.Join(t.TempDir(),"models.json")}
	if err:=store.Put(Profile{Provider:"p",Model:"m",InputLimit:0});err==nil{t.Fatal("expected invalid input limit")}
}
