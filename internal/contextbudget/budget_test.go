package contextbudget

import "testing"

func TestCalculateSeparatesHardLimitAndWorkingBudget(t *testing.T) {
	plan, err := Calculate(Limits{InputTokens: 1_000_000, OutputTokens: 8192, Known: true}, Policy{
		InitialTokens: 32_000, MinimumTokens: 2048, MaximumTokens: 256_000,
		OutputReserve: 4096, ProtocolOverhead: 1000, SafetyMargin: 1000,
	})
	if err != nil { t.Fatal(err) }
	if plan.HardInputLimit != 1_000_000 || plan.WorkingBudget != 32_000 || plan.UsableInput != 25_904 {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	if plan.Estimated { t.Fatal("authoritative limit marked estimated") }
}

func TestCombinedLimitAndEstimatedFallback(t *testing.T) {
	plan, err := Calculate(Limits{InputTokens: 64_000, CombinedTokens: 65_536}, Policy{InitialTokens: 32_768, OutputReserve: 4096})
	if err != nil { t.Fatal(err) }
	if plan.HardInputLimit != 61_440 || !plan.Estimated { t.Fatalf("unexpected plan: %+v", plan) }
}

func TestAdjustIsBounded(t *testing.T) {
	if got := Adjust(32_000, 2048, 1_000_000, 30_000, false); got != 40_000 { t.Fatalf("expand: %d", got) }
	if got := Adjust(32_000, 2048, 64_000, 0, true); got != 24_000 { t.Fatalf("shrink: %d", got) }
	if got := Adjust(32_000, 2048, 64_000, 0, false); got != 28_800 { t.Fatalf("underuse: %d", got) }
	if got := Adjust(60_000, 2048, 64_000, 59_000, false); got != 64_000 { t.Fatalf("cap: %d", got) }
}

func TestEstimateTokens(t *testing.T) {
	if EstimateTokens("") != 0 || EstimateTokens("abcdefg") != 3 { t.Fatal("unexpected estimate") }
}
