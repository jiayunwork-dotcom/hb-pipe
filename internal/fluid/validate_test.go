package fluid

import (
	"math"
	"strings"
	"testing"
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

// TestValidateNegativeTauY checks that a negative yield stress is rejected.
func TestValidateNegativeTauY(t *testing.T) {
	m := New(-1.0, 0.65, 0.75)
	err := m.Validate()
	if err == nil {
		t.Errorf("Validate() = nil, want error for τy<0")
	}
	if !strings.Contains(err.Error(), "τy") {
		t.Errorf("Validate() error = %q, want it to mention τy", err)
	}
}

// TestValidateNonPositiveK checks that K=0 and K<0 are rejected.
func TestValidateNonPositiveK(t *testing.T) {
	for _, k := range []float64{0, -0.5} {
		m := New(8, k, 0.75)
		err := m.Validate()
		if err == nil {
			t.Errorf("Validate() = nil, want error for K=%g", k)
		}
	}
}

// TestValidateNonPositiveN checks that n=0 and n<0 are rejected.
func TestValidateNonPositiveN(t *testing.T) {
	for _, n := range []float64{0, -1.0} {
		m := New(8, 0.65, n)
		err := m.Validate()
		if err == nil {
			t.Errorf("Validate() = nil, want error for n=%g", n)
		}
	}
}

// TestValidateZeroTauYAllowed checks that a power-law fluid (τy=0) is legal.
func TestValidateZeroTauYAllowed(t *testing.T) {
	m := New(0, 0.65, 0.75)
	if err := m.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil for τy=0", err)
	}
}

// TestValidateValidModel checks that a canonical drilling-mud model passes.
func TestValidateValidModel(t *testing.T) {
	m := New(8, 0.65, 0.75)
	if err := m.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

// TestShearStressMatchesConstitutiveDefinition checks τ=τy+K·γ̇^n.
func TestShearStressMatchesConstitutiveDefinition(t *testing.T) {
	m := New(8, 0.65, 0.75)
	for _, gamma := range []float64{10, 50, 100} {
		got := m.ShearStress(gamma)
		want := 8 + 0.65*math.Pow(gamma, 0.75)
		if rel(got, want) > 1e-12 {
			t.Errorf("ShearStress(%g) = %g, want %g", gamma, got, want)
		}
	}
}

// TestShearRateInvertsShearStress checks the inverse constitutive round trip.
func TestShearRateInvertsShearStress(t *testing.T) {
	m := New(8, 0.65, 0.75)
	for _, gamma := range []float64{10, 50, 100} {
		tau := m.ShearStress(gamma)
		back, err := m.ShearRate(tau)
		if err != nil {
			t.Errorf("ShearRate(%g) = %v", tau, err)
			continue
		}
		if rel(back, gamma) > 1e-9 {
			t.Errorf("ShearRate(ShearStress(%g)) = %g, want %g", gamma, back, gamma)
		}
	}
}

// TestShearRateRejectedBelowYield checks that τ≤τy yields an error.
func TestShearRateRejectedBelowYield(t *testing.T) {
	m := New(8, 0.65, 0.75)
	for _, tau := range []float64{8, 4, 0} {
		_, err := m.ShearRate(tau)
		if err == nil {
			t.Errorf("ShearRate(%g) = nil, want error (not yielded)", tau)
		}
	}
}

// TestNewtonianApparentViscosityConstant checks η=μ for n=1, τy=0.
func TestNewtonianApparentViscosityConstant(t *testing.T) {
	m := Newtonian(0.65)
	for _, gamma := range []float64{1, 10, 100, 1000} {
		got := m.ApparentViscosity(gamma)
		if rel(got, 0.65) > 1e-12 {
			t.Errorf("ApparentViscosity(%g) = %g, want 0.65 (Newtonian)", gamma, got)
		}
	}
	if got := m.ApparentViscosity(0); got != 0.65 {
		t.Errorf("ApparentViscosity(0) = %g, want 0.65", got)
	}
}

// TestPowerLawFlowRateClosedForm checks the τy=0 pipe flow closed form.
func TestPowerLawFlowRateClosedForm(t *testing.T) {
	m := New(0, 2.0, 0.5)
	tauW := 50.0
	diameter := 0.1
	R := diameter / 2
	got := PowerLawFlowRate(m, diameter, tauW)
	want := 0.5 / (3*0.5 + 1) * math.Pi * R * R * R *
		math.Pow(tauW/2.0, 2.0)
	if rel(got, want) > 1e-12 {
		t.Errorf("PowerLawFlowRate() = %g, want %g", got, want)
	}
}

// TestUnitConversionsRoundTrip checks Pa/bar/psi and flow unit round trips.
func TestUnitConversionsRoundTrip(t *testing.T) {
	for _, pa := range []float64{1, 1008.9, 1e6} {
		if got := KPaToPa(PaToKPa(pa)); rel(got, pa) > 1e-12 {
			t.Errorf("Pa↔kPa round trip = %g, want %g", got, pa)
		}
		if got := BarToPa(PaToBar(pa)); rel(got, pa) > 1e-12 {
			t.Errorf("Pa↔bar round trip = %g, want %g", got, pa)
		}
		if got := PSIToPa(PaToPSI(pa)); rel(got, pa) > 1e-9 {
			t.Errorf("Pa↔psi round trip = %g, want %g", got, pa)
		}
	}
	for _, q := range []float64{0.02, 1e-3, 100} {
		if got := LPMMToM3PerS(M3PerSToLPM(q)); rel(got, q) > 1e-9 {
			t.Errorf("m³/s↔L/min round trip = %g, want %g", got, q)
		}
		if got := GPMToM3PerS(M3PerSToGPM(q)); rel(got, q) > 1e-9 {
			t.Errorf("m³/s↔gpm round trip = %g, want %g", got, q)
		}
	}
}
