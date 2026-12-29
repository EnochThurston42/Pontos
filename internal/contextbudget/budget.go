// Package contextbudget calculates per-request working context budgets.
// It deliberately separates a model's hard capacity from Pontos' adaptive
// working budget.
package contextbudget

import (
	"errors"
	"math"
)

type Limits struct {
	// InputTokens is the maximum accepted prompt size. Zero means unknown.
	InputTokens int
	// OutputTokens is the model's maximum generation size. Zero means unknown.
	OutputTokens int
	// CombinedTokens is a provider-enforced input+output ceiling, if any.
	CombinedTokens int
	// Known distinguishes authoritative metadata from a conservative estimate.
	Known bool
}

type Policy struct {
	InitialTokens int
	MinimumTokens int
	MaximumTokens int
	OutputReserve int
	ProtocolOverhead int
	SafetyMargin int
}

type Plan struct {
	HardInputLimit int
	WorkingBudget int
	UsableInput int
	OutputReserve int
	Overhead int
	SafetyMargin int
	Estimated bool
}

func (p Policy) Normalize() Policy {
	if p.MinimumTokens <= 0 { p.MinimumTokens = 2048 }
	if p.InitialTokens <= 0 { p.InitialTokens = 32768 }
	if p.MaximumTokens <= 0 { p.MaximumTokens = 256000 }
	if p.InitialTokens < p.MinimumTokens { p.InitialTokens = p.MinimumTokens }
	if p.MaximumTokens < p.InitialTokens { p.MaximumTokens = p.InitialTokens }
	if p.OutputReserve < 0 { p.OutputReserve = 0 }
	if p.ProtocolOverhead < 0 { p.ProtocolOverhead = 0 }
	if p.SafetyMargin < 0 { p.SafetyMargin = 0 }
	return p
}

// Calculate returns a prompt budget after reserving generation and overhead.
// Unknown limits are treated as estimated limits supplied by the caller;
// callers should pass a conservative fallback rather than a model-name guess.
func Calculate(l Limits, p Policy) (Plan, error) {
	p = p.Normalize()
	if l.InputTokens <= 0 { return Plan{}, errors.New("input token limit or conservative fallback is required") }
	if l.OutputTokens > 0 && p.OutputReserve > l.OutputTokens { p.OutputReserve = l.OutputTokens }
	hard := l.InputTokens
	if l.CombinedTokens > 0 {
		combinedInput := l.CombinedTokens - p.OutputReserve
		if combinedInput < hard { hard = combinedInput }
	}
	if hard <= 0 { return Plan{}, errors.New("output reservation exhausts model context") }
	working := p.InitialTokens
	if working > p.MaximumTokens { working = p.MaximumTokens }
	if working > hard { working = hard }
	usable := working - p.OutputReserve - p.ProtocolOverhead - p.SafetyMargin
	if usable < 0 { usable = 0 }
	return Plan{
		HardInputLimit: hard, WorkingBudget: working, UsableInput: usable,
		OutputReserve: p.OutputReserve, Overhead: p.ProtocolOverhead,
		SafetyMargin: p.SafetyMargin, Estimated: !l.Known,
	}, nil
}

// Adjust changes the soft working budget from observed request outcomes.
// Overflow shrinks aggressively; consistently low utilization can shrink
// modestly; high utilization permits bounded expansion.
func Adjust(current, minimum, maximum, used int, overflow bool) int {
	if minimum <= 0 { minimum = 2048 }
	if maximum < minimum { maximum = minimum }
	if current < minimum { current = minimum }
	if current > maximum { current = maximum }
	next := current
	switch {
	case overflow:
		next = int(math.Floor(float64(current) * 0.75))
	case used > 0 && used >= current*85/100:
		next = int(math.Ceil(float64(current) * 1.25))
	case used >= 0 && used < current/3:
		next = int(math.Floor(float64(current) * 0.9))
	default:
		return current
	}
	if next < minimum { return minimum }
	if next > maximum { return maximum }
	return next
}

// EstimateTokens is a deliberately conservative fallback, not a tokenizer.
// It assumes roughly one token per three UTF-8 bytes and rounds upward.
func EstimateTokens(text string) int {
	if text == "" { return 0 }
	return (len(text) + 2) / 3
}
