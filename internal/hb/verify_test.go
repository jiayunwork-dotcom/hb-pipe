package hb

import (
	"testing"

	"hb-pipe/internal/fluid"
)

// TestVerifyFlowRateIntegrationMatches checks that Simpson integration of the
// velocity profile reproduces the analytic FlowRate within 1e-6 relative error.
func TestVerifyFlowRateIntegrationMatches(t *testing.T) {
	m := mudModel()
	const D = 0.127
	opts := DefaultOptions()
	res, err := Solve(m, D, 0.02, opts)
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	dev, err := VerifyFlowRateByIntegration(m, D, res.TauW, 4000)
	if err != nil {
		t.Fatalf("VerifyFlowRateByIntegration() = %v", err)
	}
	if dev < 0 {
		dev = -dev
	}
	if dev > 1e-6 {
		t.Errorf("integration deviation = %g, want < 1e-6", dev)
	}
}

// TestVerifyFlowRateRejectsBadSegments checks segment validation.
func TestVerifyFlowRateRejectsBadSegments(t *testing.T) {
	m := mudModel()
	for _, n := range []int{0, 3, 5} {
		if _, err := VerifyFlowRateByIntegration(m, 0.127, 32, n); err == nil {
			t.Errorf("VerifyFlowRateByIntegration(segments=%d) = nil, want error", n)
		}
	}
}

// TestBuckinghamReinerMatchesGeneralIntegral checks that the n=1 HB general
// integral reduces exactly to the Buckingham–Reiner closed form.
func TestBuckinghamReinerMatchesGeneralIntegral(t *testing.T) {
	// Bingham plastic: n=1, K=μ, τy>0.
	m := fluid.New(8, 0.65, 1)
	const D = 0.127
	for _, tauW := range []float64{20, 32, 64} {
		got := FlowRate(m, D, tauW)
		want := BuckinghamReinerFlowRate(m, D, tauW)
		if rel(got, want) > 1e-12 {
			t.Errorf("FlowRate(τw=%g) = %g, want %g (Buckingham–Reiner)", tauW, got, want)
		}
	}
}

// TestBinghamRatioLimits checks the yield correction factor endpoints.
func TestBinghamRatioLimits(t *testing.T) {
	if got := BinghamRatio(0, 10); got != 1 {
		t.Errorf("BinghamRatio(τy=0) = %g, want 1", got)
	}
	if got := BinghamRatio(10, 10); got != 0 {
		t.Errorf("BinghamRatio(τy=τw) = %g, want 0", got)
	}
	if got := BinghamRatio(10, 5); got != 0 {
		t.Errorf("BinghamRatio(τy>τw) = %g, want 0", got)
	}
}

// TestGradientSensitivitySublinear checks d ln(Δp/L)/d ln Q < 1 for n<1.
func TestGradientSensitivitySublinear(t *testing.T) {
	logSens, err := LogarithmicGradientSensitivity(mudModel(), 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("LogarithmicGradientSensitivity() = %v", err)
	}
	if logSens >= 1 {
		t.Errorf("log-sensitivity = %g, want < 1 for n=0.75", logSens)
	}
	if logSens <= 0 {
		t.Errorf("log-sensitivity = %g, want > 0 (Δp/L rises with Q)", logSens)
	}
}

// TestFlowSensitivityToTauYNegative checks dQ/dτy < 0 at fixed τw.
func TestFlowSensitivityToTauYNegative(t *testing.T) {
	m := mudModel()
	res, err := Solve(m, 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	deriv, err := FlowSensitivityToTauY(m, 0.127, res.TauW, 0.1*res.TauW)
	if err != nil {
		t.Fatalf("FlowSensitivityToTauY() = %v", err)
	}
	if deriv >= 0 {
		t.Errorf("dQ/dτy = %g, want < 0 (yield rise cuts flow)", deriv)
	}
}

// TestSublinearityRatioBounds checks the doubling ratio ordering.
func TestSublinearityRatioBounds(t *testing.T) {
	ratio, err := SublinearityRatio(mudModel(), 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("SublinearityRatio() = %v", err)
	}
	if ratio >= 2 {
		t.Errorf("ratio = %g, want < 2 for n=0.75", ratio)
	}
	// Newtonian twin gives exactly 2.
	nm := fluid.Newtonian(0.65)
	ratioN, err := SublinearityRatio(nm, 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("SublinearityRatio(newtonian) = %v", err)
	}
	if rel(ratioN, 2) > 1e-12 {
		t.Errorf("Newtonian ratio = %g, want 2", ratioN)
	}
}
