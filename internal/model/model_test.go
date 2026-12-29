package model

import "testing"

func TestValidateGeneration(t *testing.T) {
	temp := 0.7
	if err := ValidateGeneration(Generation{Model:"model-x", Messages:[]Message{{Role:RoleUser, Content:"hello"}}, Temperature:&temp}); err != nil { t.Fatal(err) }
	if err := ValidateGeneration(Generation{Messages:[]Message{{Role:RoleUser, Content:"hello"}}}); err == nil { t.Fatal("expected missing model error") }
	if err := ValidateGeneration(Generation{Model:"x", Messages:[]Message{{Role:"developer", Content:"hello"}}}); err == nil { t.Fatal("expected invalid role error") }
}
