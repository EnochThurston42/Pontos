package learning
import "testing"
func TestProposalRequiresRepeatedReliableEvidence(t *testing.T){xs:=[]Experience{{"summarize","extract headings",OutcomeSuccess,zero()},{"summarize","extract headings",OutcomeSuccess,zero()},{"summarize","extract headings",OutcomeSuccess,zero()},{"summarize","extract headings",OutcomeSuccess,zero()},{"summarize","extract headings",OutcomeFailure,zero()}};p,err:=Propose(xs,3);if err!=nil{t.Fatal(err)};if p.Supporting!=5||p.SuccessRate!=.8{t.Fatalf("%+v",p)}}
func TestRejectWeakEvidence(t *testing.T){if _,err:=Propose([]Experience{{TaskKey:"x",Procedure:"y",Outcome:OutcomeSuccess}},3);err==nil{t.Fatal("expected evidence threshold")}}
