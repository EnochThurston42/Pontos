package learning

import("errors";"fmt";"strings";"time")
type Outcome string
const(OutcomeSuccess Outcome="success";OutcomeFailure Outcome="failure")
type Experience struct{TaskKey,Procedure string;Outcome Outcome;At time.Time}
type Proposal struct{TaskKey,Procedure string;Supporting,Failures int;SuccessRate float64;Rationale string;CreatedAt time.Time;Status string}
// Propose requires repeated observations and a high success rate; it never activates a skill.
func Propose(xs []Experience,minimum int)(Proposal,error){
	if minimum<3{minimum=3};counts:=map[string]map[Outcome]int{}
	for _,e:=range xs{k:=strings.TrimSpace(e.TaskKey)+"\x00"+strings.TrimSpace(e.Procedure);if strings.TrimSpace(e.TaskKey)==""||strings.TrimSpace(e.Procedure)==""{continue};if e.Outcome!=OutcomeSuccess&&e.Outcome!=OutcomeFailure{continue};if counts[k]==nil{counts[k]=map[Outcome]int{}};counts[k][e.Outcome]++}
	var key string;best:=0;for k,c:=range counts{n:=c[OutcomeSuccess]+c[OutcomeFailure];if n>best{key,best=k,n}}
	if best<minimum{return Proposal{},errors.New("insufficient repeated evidence")}
	parts:=strings.SplitN(key,"\x00",2);c:=counts[key];success,fail:=c[OutcomeSuccess],c[OutcomeFailure];rate:=float64(success)/float64(best)
	if rate<.8{return Proposal{},fmt.Errorf("procedure reliability %.0f%% is below 80%%",rate*100)}
	return Proposal{TaskKey:parts[0],Procedure:parts[1],Supporting:best,Failures:fail,SuccessRate:rate,Rationale:fmt.Sprintf("%d successes and %d failures across %d attempts; evaluation required before adoption",success,fail,best),CreatedAt:time.Now().UTC(),Status:"proposed"},nil
}
func Approve(p Proposal,reviewer string)(Proposal,error){if p.Status!="proposed"{return p,errors.New("only proposed changes can be approved")};if strings.TrimSpace(reviewer)==""{return p,errors.New("reviewer required")};p.Status="approved";return p,nil}
