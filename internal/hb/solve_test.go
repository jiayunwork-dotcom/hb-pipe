package hb

import (
	"errors"
	"math"
	"testing"

	"hb-pipe/internal/fluid"
)

// rel returns the relative deviation of a from b, or the absolute
// deviation when b is zero.
func rel(a, b float64) float64 {
	if b == 0 {
		return a
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d / b
}

// mudModel returns the canonical drilling-mud fluid used across tests.
func mudModel() *fluid.Model {
	return fluid.New(8, 0.65, 0.75)
}

// TestFlowRateNewtonianHagenPoiseuille checks the n=1, τy=0 closed form
// against the explicit Hagen–Poiseuille gradient expression.
func TestFlowRateNewtonianHagenPoiseuille(t *testing.T) {
	m := fluid.Newtonian(0.65)
	const D = 0.127
	for _, tauW := range []float64{10, 30, 64.6446} {
		got := FlowRate(m, D, tauW)
		R := D / 2
		gradient := 4 * tauW / D
		want := math.Pi * math.Pow(R, 4) * gradient / (8 * 0.65)
		if rel(got, want) > 1e-12 {
			t.Errorf("FlowRate(τw=%g) = %g, want %g (Hagen–Poiseuille)", tauW, got, want)
		}
	}
}

// TestFlowRateZeroBelowYield checks Q=0 when τw≤τy.
func TestFlowRateZeroBelowYield(t *testing.T) {
	m := mudModel()
	for _, tauW := range []float64{8, 4, 0, -1} {
		got := FlowRate(m, 0.127, tauW)
		if got != 0 {
			t.Errorf("FlowRate(τw=%g) = %g, want 0 (not yielded)", tauW, got)
		}
	}
}

// TestFlowRateMonotonicInWallShear checks Q increases with τw.
func TestFlowRateMonotonicInWallShear(t *testing.T) {
	m := mudModel()
	prev := 0.0
	for _, tauW := range []float64{9, 12, 16, 32.0326, 64, 128} {
		got := FlowRate(m, 0.127, tauW)
		if got <= prev {
			t.Errorf("FlowRate(τw=%g) = %g, want > %g (monotonic)", tauW, got, prev)
		}
		prev = got
	}
}

// TestFlowRateMatchesPowerLawLimit cross-checks the general HB integral
// against the τy=0 power-law closed form.
func TestFlowRateMatchesPowerLawLimit(t *testing.T) {
	m := fluid.New(0, 2.0, 0.5)
	const D = 0.1
	for _, tauW := range []float64{20, 50, 100} {
		got := FlowRate(m, D, tauW)
		want := fluid.PowerLawFlowRate(m, D, tauW)
		if rel(got, want) > 1e-9 {
			t.Errorf("FlowRate(τw=%g) = %g, want %g (power-law limit)", tauW, got, want)
		}
	}
}

// TestSolveNewtonianReductionPoiseuille checks that n=1, τy=0 reduces to
// Δp/L = 128·μ·Q/(π·D⁴) with a zero core.
func TestSolveNewtonianReductionPoiseuille(t *testing.T) {
	m := fluid.Newtonian(0.65)
	const D, Q = 0.127, 0.02
	res, err := Solve(m, D, Q, DefaultOptions())
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	want := 128 * 0.65 * Q / (math.Pi * math.Pow(D, 4))
	if rel(res.DeltaPPerL, want) > 1e-12 {
		t.Errorf("DeltaPPerL = %g, want %g (Hagen–Poiseuille)", res.DeltaPPerL, want)
	}
	if res.CoreRadius != 0 {
		t.Errorf("CoreRadius = %g, want 0 (no yield core)", res.CoreRadius)
	}
	if !res.Flowing {
		t.Errorf("Flowing = false, want true")
	}
}

// TestSolveDoublingFlowRaisesWallShear checks the flow-doubling cross rule:
// τw and Δp/L must rise, sub-linearly for n<1 and linearly for n=1.
func TestSolveDoublingFlowRaisesWallShear(t *testing.T) {
	opts := DefaultOptions()
	const D = 0.127
	m := mudModel()
	base, err := Solve(m, D, 0.02, opts)
	if err != nil {
		t.Fatalf("Solve(base) = %v", err)
	}
	doubled, err := Solve(m, D, 0.04, opts)
	if err != nil {
		t.Fatalf("Solve(doubled) = %v", err)
	}
	if doubled.TauW <= base.TauW {
		t.Errorf("τw(2Q)=%g, want > τw(Q)=%g", doubled.TauW, base.TauW)
	}
	if doubled.DeltaPPerL <= base.DeltaPPerL {
		t.Errorf("Δp/L(2Q)=%g, want > Δp/L(Q)=%g", doubled.DeltaPPerL, base.DeltaPPerL)
	}
	if ratio := doubled.DeltaPPerL / base.DeltaPPerL; ratio >= 2 {
		t.Errorf("Δp/L rise ratio = %g, want < 2 (sub-linear, n<1)", ratio)
	}
	// Newtonian twin: doubling Q doubles Δp/L exactly.
	nm := fluid.Newtonian(0.65)
	nb, err := Solve(nm, D, 0.02, opts)
	if err != nil {
		t.Fatalf("Solve(newtonian base) = %v", err)
	}
	nd, err := Solve(nm, D, 0.04, opts)
	if err != nil {
		t.Fatalf("Solve(newtonian doubled) = %v", err)
	}
	if rel(nd.DeltaPPerL/nb.DeltaPPerL, 2) > 1e-12 {
		t.Errorf("Newtonian rise ratio = %g, want 2 (linear)", nd.DeltaPPerL/nb.DeltaPPerL)
	}
}

// TestSolveYieldIncreaseReducesFlowSamePressure checks that raising τy at a
// fixed Δp/L (fixed τw) lowers Q and grows the core.
func TestSolveYieldIncreaseReducesFlowSamePressure(t *testing.T) {
	const D, Q = 0.127, 0.02
	opts := DefaultOptions()
	m := mudModel()
	base, err := Solve(m, D, Q, opts)
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	m2 := m.WithTauY(0.9 * base.TauW)
	q2 := FlowRate(m2, D, base.TauW)
	if q2 >= Q {
		t.Errorf("Q(τy2) = %g, want < Q(base) = %g at same τw", q2, Q)
	}
	r0, err := CoreRadius(m2, D, base.TauW)
	if err != nil {
		t.Fatalf("CoreRadius() = %v", err)
	}
	if r0 <= base.CoreRadius {
		t.Errorf("r0(τy2) = %g, want > r0(base) = %g", r0, base.CoreRadius)
	}
}

// TestSolveZeroFlowNoFlowError checks that Q=0 fails visibly with ErrNoFlow.
func TestSolveZeroFlowNoFlowError(t *testing.T) {
	_, err := Solve(mudModel(), 0.127, 0, DefaultOptions())
	if err == nil {
		t.Errorf("Solve(Q=0) = nil, want no-flow error")
	}
	if !errors.Is(err, ErrNoFlow) {
		t.Errorf("Solve(Q=0) error = %v, want ErrNoFlow", err)
	}
}

// TestSolveZeroDiameterError checks that D=0 and D<0 are rejected.
func TestSolveZeroDiameterError(t *testing.T) {
	for _, d := range []float64{0, -0.127} {
		_, err := Solve(mudModel(), d, 0.02, DefaultOptions())
		if err == nil {
			t.Errorf("Solve(D=%g) = nil, want error", d)
		}
	}
}

// TestSolveNegativeFlowRateError checks that Q<0 is rejected.
func TestSolveNegativeFlowRateError(t *testing.T) {
	_, err := Solve(mudModel(), 0.127, -0.02, DefaultOptions())
	if err == nil {
		t.Errorf("Solve(Q<0) = nil, want error")
	}
}

// TestSolveCoreRadiusPositiveWithYield checks that a drilling-mud case with
// τw>τy yields a strictly positive core radius strictly inside the pipe.
func TestSolveCoreRadiusPositiveWithYield(t *testing.T) {
	res, err := Solve(mudModel(), 0.127, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	if res.CoreRadius <= 0 {
		t.Errorf("CoreRadius = %g, want > 0", res.CoreRadius)
	}
	if res.CoreToWall <= 0 || res.CoreToWall >= 1 {
		t.Errorf("CoreToWall = %g, want in (0,1)", res.CoreToWall)
	}
}

// TestSolveConvergenceContract checks the iteration contract:
// deterministic convergence, reproduced flow, and visible failure when the
// iteration budget is too small.
func TestSolveConvergenceContract(t *testing.T) {
	m := mudModel()
	const D, Q = 0.127, 0.02
	opts := DefaultOptions()
	res, err := Solve(m, D, Q, opts)
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	// The converged τw must reproduce the target flow rate.
	reproduced := FlowRate(m, D, res.TauW)
	if rel(reproduced, Q) > 1e-9 {
		t.Errorf("FlowRate(τw) = %g, want %g (converged)", reproduced, Q)
	}
	// Deterministic: same inputs give exactly the same τw.
	res2, err := Solve(m, D, Q, opts)
	if err != nil {
		t.Fatalf("Solve(repeat) = %v", err)
	}
	if res2.TauW != res.TauW {
		t.Errorf("τw(repeat) = %g, want %g (deterministic)", res2.TauW, res.TauW)
	}
	// A tiny iteration budget must fail visibly, never silently return a number.
	_, err = Solve(m, D, Q, opts.WithMaxIterations(2))
	if err == nil {
		t.Errorf("Solve(MaxIterations=2) = nil, want ErrNotConverged")
	}
	if !errors.Is(err, ErrNotConverged) {
		t.Errorf("Solve(MaxIterations=2) error = %v, want ErrNotConverged", err)
	}
}
