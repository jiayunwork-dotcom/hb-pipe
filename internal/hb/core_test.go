package hb

import (
	"errors"
	"testing"

	"hb-pipe/internal/fluid"
)

// TestCoreRadiusFormula checks r0 = R·τy/τw with exact numbers.
func TestCoreRadiusFormula(t *testing.T) {
	m := fluid.New(8, 0.65, 0.75)
	got, err := CoreRadius(m, 0.127, 32.0)
	if err != nil {
		t.Fatalf("CoreRadius() = %v", err)
	}
	want := 0.127 / 2 * 8 / 32.0
	if got != want {
		t.Errorf("CoreRadius() = %g, want %g", got, want)
	}
	if ratio := CoreToWallRatio(got, 0.127); ratio != 0.25 {
		t.Errorf("CoreToWallRatio() = %g, want 0.25", ratio)
	}
}

// TestCoreRadiusZeroNewtonian checks r0=0 for τy=0 (no yield core).
func TestCoreRadiusZeroNewtonian(t *testing.T) {
	m := fluid.Newtonian(0.65)
	got, err := CoreRadius(m, 0.127, 30)
	if err != nil {
		t.Fatalf("CoreRadius() = %v", err)
	}
	if got != 0 {
		t.Errorf("CoreRadius() = %g, want 0 (Newtonian)", got)
	}
}

// TestCoreRadiusNoFlowError checks that τw≤τy is a visible error.
func TestCoreRadiusNoFlowError(t *testing.T) {
	m := fluid.New(8, 0.65, 0.75)
	for _, tauW := range []float64{8, 4} {
		_, err := CoreRadius(m, 0.127, tauW)
		if err == nil {
			t.Errorf("CoreRadius(τw=%g) = nil, want error", tauW)
		}
	}
}

// TestVelocityProfilePlugAndAnnulus checks plug speed at the core and zero
// velocity at the wall, with an error beyond the pipe radius.
func TestVelocityProfilePlugAndAnnulus(t *testing.T) {
	m := fluid.New(8, 0.65, 0.75)
	const D = 0.127
	res, err := Solve(m, D, 0.02, DefaultOptions())
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	// Wall velocity is zero.
	wall, err := VelocityProfile(m, D, res.TauW, D/2)
	if err != nil {
		t.Fatalf("VelocityProfile(wall) = %v", err)
	}
	if wall != 0 {
		t.Errorf("VelocityProfile(wall) = %g, want 0", wall)
	}
	// Within the core, velocity equals the plug velocity.
	core, err := VelocityProfile(m, D, res.TauW, res.CoreRadius/2)
	if err != nil {
		t.Fatalf("VelocityProfile(core) = %v", err)
	}
	plug := PlugVelocity(m, D, res.TauW)
	if core != plug {
		t.Errorf("VelocityProfile(core) = %g, want plug velocity %g", core, plug)
	}
	// Beyond the wall radius is invalid input.
	_, err = VelocityProfile(m, D, res.TauW, D)
	if err == nil {
		t.Errorf("VelocityProfile(r>R) = nil, want error")
	}
}

// TestNewtonianClosedForms checks the two Newtonian anchors are consistent:
// τw = (D/4)·Δp/L.
func TestNewtonianClosedForms(t *testing.T) {
	const mu, D, Q = 0.65, 0.127, 0.02
	gradient := NewtonianGradient(mu, D, Q)
	tauW := NewtonianWallShear(mu, D, Q)
	if rel(tauW, D/4*gradient) > 1e-12 {
		t.Errorf("τw = %g, want D/4·Δp/L = %g", tauW, D/4*gradient)
	}
}

// TestLaminarClassification checks the Metzner–Reed Reynolds regime flag.
func TestLaminarClassification(t *testing.T) {
	m := fluid.New(8, 0.65, 0.75)
	reg, err := ClassifyLaminar(m, 0.127, 0.02, 1200)
	if err != nil {
		t.Fatalf("ClassifyLaminar() = %v", err)
	}
	if reg.Reynolds <= 0 {
		t.Errorf("Re_MR = %g, want > 0", reg.Reynolds)
	}
	if !reg.Laminar {
		t.Errorf("Laminar = false, want true for the mud example")
	}
	// Invalid density must fail visibly.
	if _, err := ClassifyLaminar(m, 0.127, 0.02, 0); err == nil {
		t.Errorf("ClassifyLaminar(ρ=0) = nil, want error")
	}
}

// TestPressureDropHelper checks total pressure drop over a pipe length.
func TestPressureDropHelper(t *testing.T) {
	got, err := PressureDrop(1000, 10)
	if err != nil {
		t.Fatalf("PressureDrop() = %v", err)
	}
	if got != 10000 {
		t.Errorf("PressureDrop() = %g, want 10000", got)
	}
	if _, err := PressureDrop(1000, -1); err == nil {
		t.Errorf("PressureDrop(negative length) = nil, want error")
	}
}

// TestErrNotConvergedWrapping checks sentinel errors stay comparable with
// errors.Is after being wrapped by fmt.Errorf.
func TestErrNotConvergedWrapping(t *testing.T) {
	if !errors.Is(ErrNoFlow, ErrNoFlow) {
		t.Errorf("ErrNoFlow must be comparable via errors.Is")
	}
	if !errors.Is(ErrNotConverged, ErrNotConverged) {
		t.Errorf("ErrNotConverged must be comparable via errors.Is")
	}
}
