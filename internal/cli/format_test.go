package cli

import (
	"strings"
	"testing"
)

// TestFormatPressureScale checks the auto unit selection boundaries.
func TestFormatPressureScale(t *testing.T) {
	cases := []struct {
		pa   float64
		want string
	}{
		{1, "1 Pa"},
		{1008.9, "1.01 kPa"},
		{100000, "1 bar"},
		{1000000, "1 MPa"},
	}
	for _, c := range cases {
		got := FormatPressure(c.pa)
		if !strings.Contains(got, c.want) {
			t.Errorf("FormatPressure(%g) = %q, want it to contain %q", c.pa, got, c.want)
		}
	}
}

// TestFormatFlowUnits checks flow formatting output units.
func TestFormatFlowUnits(t *testing.T) {
	if got := FormatFlow(0.02); !strings.Contains(got, "L/min") {
		t.Errorf("FormatFlow(0.02) = %q, want L/min scale", got)
	}
	if got := FormatFlow(1); !strings.Contains(got, "m³/h") {
		t.Errorf("FormatFlow(1) = %q, want m³/h scale", got)
	}
	if got := FormatFlow(1e-5); !strings.Contains(got, "m³/s") {
		t.Errorf("FormatFlow(1e-5) = %q, want m³/s scale", got)
	}
}

// TestFormatCoreRatioPercent checks the core ratio rendering.
func TestFormatCoreRatioPercent(t *testing.T) {
	if got := FormatCoreRatio(0.25); got != "25.0%" {
		t.Errorf("FormatCoreRatio(0.25) = %q, want 25.0%%", got)
	}
}
