package hb

import (
	"testing"

	"hb-pipe/internal/fluid"
)

// TestCheckDoubleFlowPasses verifies the flow-doubling cross rule reports PASS.
func TestCheckDoubleFlowPasses(t *testing.T) {
	checks, err := RunChecks(mudModel(), 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("RunChecks() = %v", err)
	}
	found := false
	for _, c := range checks {
		if c.Name == "流量加倍 → τw 与 Δp/L 升高" {
			found = true
			if c.Status != CheckPass {
				t.Errorf("check %q = %s, want PASS (detail: %s)", c.Name, c.StatusText(), c.Detail)
			}
		}
	}
	if !found {
		t.Errorf("RunChecks() missing the flow-doubling rule")
	}
}

// TestCheckYieldCrossRulePasses verifies the yield-growth rule reports PASS
// for a fluid with yield stress.
func TestCheckYieldCrossRulePasses(t *testing.T) {
	checks, err := RunChecks(mudModel(), 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("RunChecks() = %v", err)
	}
	for _, c := range checks {
		if c.Name == "τy 接近 τw → 核变大、同 Δp/L 下 Q 下降" {
			if c.Status != CheckPass {
				t.Errorf("check %q = %s, want PASS (detail: %s)", c.Name, c.StatusText(), c.Detail)
			}
		}
	}
}

// TestCheckYieldCrossRuleSkipWhenNewtonian verifies the yield-core cross rule
// cannot be exercised for a fully Newtonian fluid (τy=0): it must report SKIP
// instead of a fabricated number.
func TestCheckYieldCrossRuleSkipWhenNewtonian(t *testing.T) {
	m := fluid.Newtonian(0.65)
	checks, err := RunChecks(m, 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("RunChecks() = %v", err)
	}
	found := false
	for _, c := range checks {
		if c.Name == "τy 接近 τw → 核变大、同 Δp/L 下 Q 下降" {
			found = true
			if c.Status != CheckSkip {
				t.Errorf("check %q = %s, want SKIP for τy=0 (detail: %s)",
					c.Name, c.StatusText(), c.Detail)
			}
		}
	}
	if !found {
		t.Errorf("RunChecks() missing the yield-growth rule")
	}
}

// TestCheckNewtonianReductionPasses verifies the Newtonian-reduction rule
// reports PASS for both Newtonian and non-Newtonian inputs.
func TestCheckNewtonianReductionPasses(t *testing.T) {
	fluidCases := []struct {
		name string
		m    *fluid.Model
	}{
		{"newtonian", fluid.Newtonian(0.65)},
		{"mud", mudModel()},
	}
	for _, fc := range fluidCases {
		checks, err := RunChecks(fc.m, 0.127, 0.02, DefaultOptions())
		if err != nil {
			t.Fatalf("RunChecks(%s) = %v", fc.name, err)
		}
		for _, c := range checks {
			if c.Name == "牛顿退化 → Δp/L = 128·μ·Q/(π·D⁴)" {
				if c.Status != CheckPass {
					t.Errorf("check %q (%s) = %s, want PASS (detail: %s)",
						c.Name, fc.name, c.StatusText(), c.Detail)
				}
			}
		}
	}
}

// TestCheckInvalidInputErrors checks that invalid inputs fail before any rule
// evaluation.
func TestCheckInvalidInputErrors(t *testing.T) {
	cases := []struct {
		name string
		m    *fluid.Model
		D    float64
		Q    float64
	}{
		{"negative k", fluid.New(8, -1, 0.75), 0.127, 0.02},
		{"zero diameter", mudModel(), 0, 0.02},
		{"negative flow", mudModel(), 0.127, -1},
	}
	for _, c := range cases {
		if _, err := RunChecks(c.m, c.D, c.Q, DefaultOptions()); err == nil {
			t.Errorf("RunChecks(%s) = nil, want error", c.name)
		}
	}
}
