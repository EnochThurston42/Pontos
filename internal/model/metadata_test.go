package model

import "testing"

func TestCatalogMetadataPrecedence(t *testing.T){
	c:=NewCatalog()
	if err:=c.SetUserOverride("provider","model",MetadataRecord{Info:ModelInfo{InputLimit:9000},Confidence:.8});err!=nil{t.Fatal(err)}
	if err:=c.SetCatalog("provider","model",MetadataRecord{Info:ModelInfo{InputLimit:12000},Confidence:.9});err!=nil{t.Fatal(err)}
	if err:=c.SetDeployment("provider","model",MetadataRecord{Info:ModelInfo{InputLimit:16000},Confidence:1});err!=nil{t.Fatal(err)}
	got,err:=c.Resolve("provider","model",32000,2048);if err!=nil{t.Fatal(err)}
	if got.Info.InputLimit!=16000||got.Source!=SourceDeployment{t.Fatalf("deployment metadata should win: %+v",got)}
}
func TestCatalogUsesExplicitFallbackForUnknownModel(t *testing.T){
	c:=NewCatalog()
	got,err:=c.Resolve("provider","unlisted-model",32000,2048);if err!=nil{t.Fatal(err)}
	if got.Info.InputLimit!=32000||got.Info.MetadataKnown||got.Source!=SourceEstimated{t.Fatalf("fallback should be marked estimated: %+v",got)}
	if _,err:=c.Resolve("provider","unlisted-model",0,0);err==nil{t.Fatal("expected missing fallback error")}
}
func TestCatalogRejectsInvalidMetadata(t *testing.T){
	c:=NewCatalog()
	if err:=c.SetCatalog("provider","model",MetadataRecord{Info:ModelInfo{InputLimit:0},Confidence:1});err==nil{t.Fatal("expected invalid limit")}
}

func TestUserOverrideTakesPrecedenceOverCatalog(t *testing.T) {
	c:=NewCatalog()
	if err:=c.SetCatalog("p","m",MetadataRecord{Info:ModelInfo{InputLimit:100000},Confidence:.9});err!=nil{t.Fatal(err)}
	if err:=c.SetUserOverride("p","m",MetadataRecord{Info:ModelInfo{InputLimit:64000},Confidence:1});err!=nil{t.Fatal(err)}
	got,err:=c.Resolve("p","m",32000,2048);if err!=nil{t.Fatal(err)}
	if got.Info.InputLimit!=64000||got.Source!=SourceUserOverride{t.Fatalf("explicit override should win: %+v",got)}
}
