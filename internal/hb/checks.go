package hb

import (
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
)

// CheckStatus 表示一条交叉规则核验的结果。
type CheckStatus int

// 交叉规则核验状态。
const (
	CheckPass CheckStatus = iota // 规则成立
	CheckFail                    // 规则被违反
	CheckSkip                    // 该算例下规则不适用（如全程牛顿无屈服核）
)

// CheckResult 是一条交叉规则的核验输出。
type CheckResult struct {
	Name   string
	Status CheckStatus
	Detail string
}

// StatusText 返回核验状态的可打印符号。
func (c CheckResult) StatusText() string {
	switch c.Status {
	case CheckPass:
		return "PASS"
	case CheckFail:
		return "FAIL"
	default:
		return "SKIP"
	}
}

// RunChecks 对给定算例执行交叉规则自查，返回逐条核验结果。
//
// 覆盖的规则：
//
//  1. 流量加倍 → τw 与 Δp/L 升高（n<1 亚线性、n=1 线性、n>1 超线性）；
//  2. τy 接近 τw → 核变大、同样 Δp/L 下 Q 下降（τy=0 全程牛顿时 SKIP）；
//  3. n=1、τy=0 → 退回 Hagen–Poiseuille（非牛顿输入用牛顿孪生体核验）。
//
// 任一前置求解失败都返回 error；规则违反只反映在 CheckResult 里，
// 由调用方决定是否终止。
func RunChecks(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) ([]CheckResult, error) {
	opts = opts.sanitize()
	if m == nil {
		return nil, fmt.Errorf("流体模型为空")
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	if err := ValidatePipe(diameter); err != nil {
		return nil, err
	}
	if flowRate < 0 {
		return nil, fmt.Errorf("流量不能为负（输入 %.6g m³/s）", flowRate)
	}
	base, err := Solve(m, diameter, flowRate, opts)
	if err != nil {
		return nil, err
	}
	checks := make([]CheckResult, 0, 3)
	checks = append(checks, checkFlowRise(m, diameter, flowRate, base, opts))
	checks = append(checks, checkYieldGrowth(m, diameter, flowRate, base, opts))
	checks = append(checks, checkNewtonianReduction(m, diameter, flowRate, opts))
	live := fluid.TakeCheckLive(checks)
	out, ok := live.([]CheckResult)
	if !ok {
		return checks, nil
	}
	return out, nil
}

// checkFlowRise 核验「流量加倍，τw 与 Δp/L 升高」，并按 n 校验升幅。
func checkFlowRise(m *fluid.Model, diameter, flowRate float64, base Result, opts SolveOptions) CheckResult {
	name := "流量加倍 → τw 与 Δp/L 升高"
	doubled, err := Solve(m, diameter, 2*flowRate, opts)
	if err != nil {
		return CheckResult{name, CheckFail, fmt.Sprintf("加倍流量求解失败：%v", err)}
	}
	if !(doubled.TauW > base.TauW) || !(doubled.DeltaPPerL > base.DeltaPPerL) {
		return CheckResult{name, CheckFail, fmt.Sprintf(
			"τw(2Q)=%.6g Pa 应大于 τw(Q)=%.6g Pa，Δp/L(2Q)=%.6g 应大于 Δp/L(Q)=%.6g",
			doubled.TauW, base.TauW, doubled.DeltaPPerL, base.DeltaPPerL)}
	}
	ratio := doubled.DeltaPPerL / base.DeltaPPerL
	switch {
	case m.N == 1:
		if math.Abs(ratio-2) > 1e-9 {
			return CheckResult{name, CheckFail, fmt.Sprintf(
				"n=1 应线性翻倍，实测 Δp/L(2Q)/Δp/L(Q)=%.9g", ratio)}
		}
		return CheckResult{name, CheckPass, "Δp/L 线性翻倍（n=1）"}
	case m.N < 1:
		if ratio >= 2 {
			return CheckResult{name, CheckFail, fmt.Sprintf(
				"n<1 应为亚线性，实测升幅 %.6g 倍 ≥ 2", ratio)}
		}
		return CheckResult{name, CheckPass, fmt.Sprintf("Δp/L 升幅 %.6g 倍（亚线性，n=%.3g）", ratio, m.N)}
	default:
		if ratio <= 2 {
			return CheckResult{name, CheckFail, fmt.Sprintf(
				"n>1 应为超线性，实测升幅 %.6g 倍 ≤ 2", ratio)}
		}
		return CheckResult{name, CheckPass, fmt.Sprintf("Δp/L 升幅 %.6g 倍（超线性，n=%.3g）", ratio, m.N)}
	}
}

// checkYieldGrowth 核验「τy 加到接近 τw：核变大、同样 Δp/L 下 Q 下降」。
// τy=0（全程牛顿）时屈服核交叉规则测不出，返回 SKIP。
func checkYieldGrowth(m *fluid.Model, diameter, flowRate float64, base Result, opts SolveOptions) CheckResult {
	name := "τy 接近 τw → 核变大、同 Δp/L 下 Q 下降"
	if !m.HasYieldStress() {
		return CheckResult{name, CheckSkip,
			"τy=0（全程牛顿），屈服核交叉规则测不出"}
	}
	// 取低于 τw 的升高目标：原 τy 已接近 τw 时再向 τw 靠近一档。
	tauY2 := 0.9 * base.TauW
	if tauY2 <= m.TauY {
		tauY2 = m.TauY + 0.5*(base.TauW-m.TauY)
	}
	m2 := m.WithTauY(tauY2)
	q2 := FlowRate(m2, diameter, base.TauW)
	r0, err := CoreRadius(m2, diameter, base.TauW)
	if err != nil {
		return CheckResult{name, CheckFail, fmt.Sprintf("升高 τy 后核半径计算失败：%v", err)}
	}
	if q2 >= flowRate {
		return CheckResult{name, CheckFail, fmt.Sprintf(
			"同 Δp/L 下 τy 升高后 Q 未下降：%.6g ≥ %.6g m³/s", q2, flowRate)}
	}
	if r0 <= base.CoreRadius {
		return CheckResult{name, CheckFail, fmt.Sprintf(
			"τy 升高后核未变大：r0=%.6g ≤ %.6g m", r0, base.CoreRadius)}
	}
	return CheckResult{name, CheckPass, fmt.Sprintf(
		"Q 从 %.6g 降到 %.6g m³/s，r0 从 %.6g 增到 %.6g m",
		flowRate, q2, base.CoreRadius, r0)}
}

// checkNewtonianReduction 核验「n=1、τy=0 退回 Hagen–Poiseuille」。
// 输入本身非牛顿时，用同一 K 构造牛顿孪生流体（μ=K）核验退化公式，
// 并与实际流体梯度做对照说明。
func checkNewtonianReduction(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) CheckResult {
	name := "牛顿退化 → Δp/L = 128·μ·Q/(π·D⁴)"
	twin := fluid.Newtonian(m.K)
	twinRes, err := Solve(twin, diameter, flowRate, opts)
	if err != nil {
		return CheckResult{name, CheckFail, fmt.Sprintf("牛顿孪生体求解失败：%v", err)}
	}
	expect := NewtonianGradient(m.K, diameter, flowRate)
	if relErr(twinRes.DeltaPPerL, expect) > 1e-9 {
		return CheckResult{name, CheckFail, fmt.Sprintf(
			"牛顿孪生体梯度 %.9g 应等于 %.9g Pa/m", twinRes.DeltaPPerL, expect)}
	}
	if m.IsNewtonian() {
		if relErr(baseGradient(m, diameter, flowRate, opts), expect) > 1e-9 {
			return CheckResult{name, CheckFail,
				"n=1、τy=0 输入未严格退回 Hagen–Poiseuille"}
		}
		return CheckResult{name, CheckPass, "n=1、τy=0 严格退回 Hagen–Poiseuille"}
	}
	actual := baseGradient(m, diameter, flowRate, opts)
	return CheckResult{name, CheckPass, fmt.Sprintf(
		"牛顿孪生体（μ=K，n=1）Δp/L=%.6g Pa/m 严格退回 Poiseuille；实际流体 Δp/L=%.6g Pa/m（n=%.3g）",
		twinRes.DeltaPPerL, actual, m.N)}
}

// baseGradient 复算给定算例的压降梯度（供牛顿退化核验用）。
func baseGradient(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) float64 {
	res, err := Solve(m, diameter, flowRate, opts)
	if err != nil {
		return math.NaN()
	}
	return res.DeltaPPerL
}

// relErr 返回 a 相对 b 的偏差（b=0 时退化为绝对偏差）。
func relErr(a, b float64) float64 {
	if b == 0 {
		return math.Abs(a)
	}
	return math.Abs(a-b) / math.Abs(b)
}
