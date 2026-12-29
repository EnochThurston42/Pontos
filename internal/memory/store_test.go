package memory

import("context";"path/filepath";"testing";"time")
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

func TestRecallRanksRelevanceBeforeRecency(t *testing.T) {
	ctx:=context.Background()
	s,err:=Open(ctx,filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer s.Close()
	old:=time.Now().UTC().Add(-90*24*time.Hour)
	if _,err:=s.Retain(ctx,Memory{Kind:KindWorldFact,Content:"Charge controller battery protection",Source:"manual",Confidence:.9,RecordedAt:old});err!=nil{t.Fatal(err)}
	if _,err:=s.Retain(ctx,Memory{Kind:KindWorldFact,Content:"Battery basics",Source:"recent",Confidence:1,RecordedAt:time.Now().UTC()});err!=nil{t.Fatal(err)}
	got,err:=s.Recall(ctx,"charge controller battery",1);if err!=nil{t.Fatal(err)}
	if len(got)!=1||got[0].Source!="manual"{t.Fatalf("relevance should outrank recency: %+v",got)}
}

func TestRecallRejectsStopwordOnlyQuery(t *testing.T) {
	s,err:=Open(context.Background(),filepath.Join(t.TempDir(),"memory.db"));if err!=nil{t.Fatal(err)};defer s.Close()
	if _,err:=s.Recall(context.Background(),"what and why",5);err==nil{t.Fatal("expected query validation error")}
}
