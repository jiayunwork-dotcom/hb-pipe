package cli

import (
	"bytes"
	"strings"
	"testing"

	"hb-pipe/internal/hb"
)

// TestRenderDropContainsCoreValues checks the report carries τw, r0, Δp/L
// and the flow status.
func TestRenderDropContainsCoreValues(t *testing.T) {
	in, err := ParseInput([]byte(validMudJSON))
	if err != nil {
		t.Fatalf("ParseInput() = %v", err)
	}
	res, err := hb.Solve(in.Fluid(), in.Diameter, in.FlowRate, hb.DefaultOptions())
	if err != nil {
		t.Fatalf("Solve() = %v", err)
	}
	out := RenderDrop(in, res)
	for _, want := range []string{"τw", "r0", "Δp/L", "流动"} {
		if !strings.Contains(out, want) {
			t.Errorf("RenderDrop() missing %q in output:\n%s", want, out)
		}
	}
}

// TestRenderDropNotFlowing explains the no-flow case visibly.
func TestRenderDropNotFlowing(t *testing.T) {
	in, err := ParseInput([]byte(validMudJSON))
	if err != nil {
		t.Fatalf("ParseInput() = %v", err)
	}
	// Q=0 forces τw≤τy; the renderer only sees a solved Result here,
	// so build a synthetic non-flowing result.
	res := hb.Result{TauW: 0, CoreRadius: 0, DeltaPPerL: 0, Flowing: false}
	out := RenderDrop(in, res)
	if !strings.Contains(out, "未流动") {
		t.Errorf("RenderDrop() = %q, want no-flow explanation", out)
	}
}

// TestRenderChecksListsRules checks PASS/SKIP markers are rendered.
func TestRenderChecksListsRules(t *testing.T) {
	in, err := ParseInput([]byte(validMudJSON))
	if err != nil {
		t.Fatalf("ParseInput() = %v", err)
	}
	checks, err := hb.RunChecks(in.Fluid(), in.Diameter, in.FlowRate, hb.DefaultOptions())
	if err != nil {
		t.Fatalf("RunChecks() = %v", err)
	}
	out := RenderChecks(in, checks)
	if !strings.Contains(out, "PASS") {
		t.Errorf("RenderChecks() = %q, want at least one PASS marker", out)
	}
	if !strings.Contains(out, "牛顿退化") {
		t.Errorf("RenderChecks() = %q, want the Newtonian-reduction rule", out)
	}
}

// TestLoadFileMissingReturnsError checks a missing path fails visibly.
func TestLoadFileMissingReturnsError(t *testing.T) {
	_, err := LoadInput("/nonexistent/hb-pipe/case.json")
	if err == nil {
		t.Errorf("LoadInput(missing file) = nil, want error")
	}
}

// TestReadFromBuffer checks stdin-style reading from an io.Reader.
func TestReadFromBuffer(t *testing.T) {
	in, err := ReadFrom(bytes.NewReader([]byte(validMudJSON)))
	if err != nil {
		t.Fatalf("ReadFrom() = %v", err)
	}
	if in.FlowRate != 0.02 {
		t.Errorf("FlowRate = %g, want 0.02", in.FlowRate)
	}
}

// TestReadFromEmptyInput checks empty stdin fails visibly.
func TestReadFromEmptyInput(t *testing.T) {
	if _, err := ReadFrom(bytes.NewReader(nil)); err == nil {
		t.Errorf("ReadFrom(empty) = nil, want error")
	}
}

// TestFailMessageFormatting checks the user-facing error text.
func TestFailMessageFormatting(t *testing.T) {
	if got := FailMessage("drop", baseError("read failed")); !strings.Contains(got, "drop 失败") {
		t.Errorf("FailMessage() = %q, want it to name the subcommand", got)
	}
	base := "某错误"
	if got := InvalidInputMessage(baseError(base)); !strings.Contains(got, "非法输入") {
		t.Errorf("InvalidInputMessage() = %q, want 非法输入 marker", got)
	}
}

// baseError wraps a plain string into an error for message tests.
type baseError string

func (e baseError) Error() string { return string(e) }
