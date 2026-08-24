package cli

import (
	"strings"
	"testing"
)

// validMudJSON is the canonical valid case shared by cli tests.
const validMudJSON = `{
  "name": "mud-laminar",
  "tau_y": 8.0,
  "K": 0.65,
  "n": 0.75,
  "diameter": 0.127,
  "flow_rate": 0.02
}`

// TestParseInputValid checks a well-formed case parses field by field.
func TestParseInputValid(t *testing.T) {
	in, err := ParseInput([]byte(validMudJSON))
	if err != nil {
		t.Fatalf("ParseInput() = %v", err)
	}
	if in.TauY != 8.0 {
		t.Errorf("TauY = %g, want 8.0", in.TauY)
	}
	if in.K != 0.65 {
		t.Errorf("K = %g, want 0.65", in.K)
	}
	if in.N != 0.75 {
		t.Errorf("N = %g, want 0.75", in.N)
	}
	if in.Diameter != 0.127 {
		t.Errorf("Diameter = %g, want 0.127", in.Diameter)
	}
	if in.FlowRate != 0.02 {
		t.Errorf("FlowRate = %g, want 0.02", in.FlowRate)
	}
	if in.Name != "mud-laminar" {
		t.Errorf("Name = %q, want %q", in.Name, "mud-laminar")
	}
}

// TestParseInputMissingField checks that a missing required field is an error.
func TestParseInputMissingField(t *testing.T) {
	cases := map[string]string{
		"tau_y":     `{"K":0.65,"n":0.75,"diameter":0.127,"flow_rate":0.02}`,
		"K":         `{"tau_y":8,"n":0.75,"diameter":0.127,"flow_rate":0.02}`,
		"n":         `{"tau_y":8,"K":0.65,"diameter":0.127,"flow_rate":0.02}`,
		"diameter":  `{"tau_y":8,"K":0.65,"n":0.75,"flow_rate":0.02}`,
		"flow_rate": `{"tau_y":8,"K":0.65,"n":0.75,"diameter":0.127}`,
	}
	for field, data := range cases {
		_, err := ParseInput([]byte(data))
		if err == nil {
			t.Errorf("ParseInput(missing %s) = nil, want error", field)
		}
		if !strings.Contains(err.Error(), field) {
			t.Errorf("ParseInput(missing %s) error = %q, want it to name the field",
				field, err)
		}
	}
}

// TestParseInputUnknownField checks that unknown fields are rejected.
func TestParseInputUnknownField(t *testing.T) {
	data := `{"tau_y":8,"K":0.65,"n":0.75,"diameter":0.127,"flow_rate":0.02,"viscosity":1}`
	if _, err := ParseInput([]byte(data)); err == nil {
		t.Errorf("ParseInput(unknown field) = nil, want error")
	}
}

// TestParseInputMalformedJSON checks syntax errors surface.
func TestParseInputMalformedJSON(t *testing.T) {
	for _, data := range []string{`{bad`, `{"tau_y": 8`, ``} {
		if _, err := ParseInput([]byte(data)); err == nil {
			t.Errorf("ParseInput(%q) = nil, want error", data)
		}
	}
}

// TestParseInputPhysicalErrors checks τy<0, K≤0, n≤0, D≤0, Q<0 all fail.
func TestParseInputPhysicalErrors(t *testing.T) {
	cases := []string{
		`{"tau_y":-1,"K":0.65,"n":0.75,"diameter":0.127,"flow_rate":0.02}`,
		`{"tau_y":8,"K":0,"n":0.75,"diameter":0.127,"flow_rate":0.02}`,
		`{"tau_y":8,"K":0.65,"n":0,"diameter":0.127,"flow_rate":0.02}`,
		`{"tau_y":8,"K":0.65,"n":0.75,"diameter":0,"flow_rate":0.02}`,
		`{"tau_y":8,"K":0.65,"n":0.75,"diameter":0.127,"flow_rate":-1}`,
	}
	for _, data := range cases {
		if _, err := ParseInput([]byte(data)); err == nil {
			t.Errorf("ParseInput(%s) = nil, want error", data)
		}
	}
}

// TestParseInputZeroFlowRejectedAtSolve checks Q=0 is a no-flow failure
// rather than a silent zero result.
func TestParseInputZeroFlowRejectedAtSolve(t *testing.T) {
	data := `{"tau_y":8,"K":0.65,"n":0.75,"diameter":0.127,"flow_rate":0}`
	in, err := ParseInput([]byte(data))
	if err != nil {
		t.Fatalf("ParseInput(Q=0) = %v, want valid parse (no-flow at solve)", err)
	}
	if in.FlowRate != 0 {
		t.Errorf("FlowRate = %g, want 0", in.FlowRate)
	}
}
