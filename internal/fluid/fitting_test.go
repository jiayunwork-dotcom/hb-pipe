package fluid

import (
	"math"
	"testing"
)

// TestFitPowerLawRecoversParameters checks that two-point fitting returns the
// exact K and n of the generating model.
func TestFitPowerLawRecoversParameters(t *testing.T) {
	m := New(0, 0.65, 0.75)
	p1 := Point{Gamma: 10, Tau: m.ShearStress(10)}
	p2 := Point{Gamma: 100, Tau: m.ShearStress(100)}
	k, n, err := FitPowerLaw(p1, p2)
	if err != nil {
		t.Fatalf("FitPowerLaw() = %v", err)
	}
	if rel(k, 0.65) > 1e-9 {
		t.Errorf("K = %g, want 0.65", k)
	}
	if rel(n, 0.75) > 1e-9 {
		t.Errorf("n = %g, want 0.75", n)
	}
}

// TestFitPowerLawRejectsBadPoints checks that invalid points fail visibly.
func TestFitPowerLawRejectsBadPoints(t *testing.T) {
	cases := []struct {
		name string
		p1   Point
		p2   Point
	}{
		{"zero shear rate", Point{0, 10}, Point{100, 50}},
		{"negative stress", Point{10, -1}, Point{100, 50}},
		{"duplicate shear rate", Point{10, 10}, Point{10, 50}},
	}
	for _, c := range cases {
		if _, _, err := FitPowerLaw(c.p1, c.p2); err == nil {
			t.Errorf("FitPowerLaw(%s) = nil, want error", c.name)
		}
	}
}

// TestFitHerschelBulkleyRecoversParameters checks that three-point fitting
// recovers τy, K and n of a known Herschel–Bulkley model.
func TestFitHerschelBulkleyRecoversParameters(t *testing.T) {
	m := New(8, 0.65, 0.75)
	ps := []Point{
		{Gamma: 10, Tau: m.ShearStress(10)},
		{Gamma: 50, Tau: m.ShearStress(50)},
		{Gamma: 200, Tau: m.ShearStress(200)},
	}
	tauY, k, n, err := FitHerschelBulkley(ps[0], ps[1], ps[2], 500)
	if err != nil {
		t.Fatalf("FitHerschelBulkley() = %v", err)
	}
	if rel(tauY, 8) > 1e-6 {
		t.Errorf("τy = %g, want 8", tauY)
	}
	if rel(k, 0.65) > 1e-6 {
		t.Errorf("K = %g, want 0.65", k)
	}
	if rel(n, 0.75) > 1e-6 {
		t.Errorf("n = %g, want 0.75", n)
	}
	// The recovered model must reproduce the input data points.
	fitted := New(tauY, k, n)
	for i, p := range ps {
		got := fitted.ShearStress(p.Gamma)
		if rel(got, p.Tau) > 1e-9 {
			t.Errorf("fitted ShearStress(point %d) = %g, want %g", i, got, p.Tau)
		}
	}
}

// TestFitHerschelBulkleyRejectsInconsistentData checks that data which cannot
// yield a valid yield stress fails instead of producing nonsense parameters.
func TestFitHerschelBulkleyRejectsInconsistentData(t *testing.T) {
	// Collinear points already yield n₁₂=n₂₃ at τy=0, so the fitter treats
	// them as power-law (no error). Use a deliberately impossible case:
	// τ decreasing while γ̇ increases cannot be shear-thinning with τy=0.
	_, _, _, err := FitHerschelBulkley(
		Point{Gamma: 10, Tau: 100},
		Point{Gamma: 50, Tau: 20},
		Point{Gamma: 200, Tau: 5},
		200,
	)
	if err == nil {
		t.Errorf("FitHerschelBulkley(inconsistent) = nil, want error")
	}
}

// TestFitHerschelBulkleyNeedsThreePoints checks the minimum point count.
func TestFitHerschelBulkleyNeedsThreePoints(t *testing.T) {
	_, _, _, err := FitHerschelBulkley(
		Point{Gamma: 10, Tau: 100},
		Point{Gamma: 50, Tau: 200},
		Point{Gamma: 200, Tau: 500},
		0,
	)
	if err != nil {
		t.Fatalf("FitHerschelBulkley() = %v, want to succeed with three points", err)
	}
}

// TestGeneralizedReynoldsFinite checks the Metzner–Reed number is finite and
// positive for a shear-thinning drilling mud.
func TestGeneralizedReynoldsFinite(t *testing.T) {
	m := New(8, 0.65, 0.75)
	re := GeneralizedReynoldsNumber(m, 0.127, 1.57882, 1200)
	if math.IsInf(re, 0) || math.IsNaN(re) || re <= 0 {
		t.Errorf("Re_MR = %g, want finite positive", re)
	}
}
