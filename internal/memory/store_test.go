package memory

import("context";"path/filepath";"testing")
func TestRetainRecallAndEpistemicType(t *testing.T){
	ctx:=context.Background();s,err:=Open(ctx,filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer s.Close()
	id,err:=s.Retain(ctx,Memory{Kind:KindInference,Content:"This is a tentative hypothesis",Source:"reflection",Confidence:.4});if err!=nil{t.Fatal(err)}
	got,err:=s.Recall(ctx,"tentative hypothesis",5);if err!=nil{t.Fatal(err)}
	if len(got)!=1||got[0].ID!=id||got[0].Kind!=KindInference||got[0].Confidence!=.4{t.Fatalf("unexpected recall: %#v",got)}
}
func TestZeroConfidenceIsPreserved(t *testing.T){
 s,err:=Open(context.Background(),filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer s.Close()
 id,err:=s.Retain(context.Background(),Memory{Kind:KindWorldFact,Content:"uncertain observation",Confidence:0});if err!=nil{t.Fatal(err)}
 got,err:=s.Recall(context.Background(),"uncertain observation",1);if err!=nil{t.Fatal(err)};if len(got)!=1||got[0].ID!=id||got[0].Confidence!=0{t.Fatalf("zero confidence was changed: %#v",got)}
}
func TestRejectsEmptyAndInvalidConfidence(t *testing.T){
	s,err:=Open(context.Background(),filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer s.Close()
	if _,err=s.Retain(context.Background(),Memory{Content:" "});err==nil{t.Fatal("expected empty content error")}
	if _,err=s.Retain(context.Background(),Memory{Content:"x",Confidence:1.1});err==nil{t.Fatal("expected confidence error")}
}
