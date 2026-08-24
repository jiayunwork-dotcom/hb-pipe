package hb

import (
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
)

// GradientSensitivity 计算工作点处压降梯度对流量的一阶敏感性
// d(Δp/L)/dQ（Pa·s/m⁴），用中心差分近似。
//
// 流量加倍规则（Δp/L 随 Q 单调升、n<1 亚线性）可量化为
// 该导数的对数导数 d ln(Δp/L)/d ln Q < 1。
func GradientSensitivity(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) (float64, error) {
	opts = opts.sanitize()
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if err := ValidatePipe(diameter); err != nil {
		return 0, err
	}
	if flowRate <= 0 {
		return 0, fmt.Errorf("流量必须为正才能做敏感性分析（给定 %.6g m³/s）", flowRate)
	}
	step := 1e-4 * flowRate
	hi, err := Solve(m, diameter, flowRate+step, opts)
	if err != nil {
		return 0, err
	}
	lo, err := Solve(m, diameter, flowRate-step, opts)
	if err != nil {
		return 0, err
	}
	return (hi.DeltaPPerL - lo.DeltaPPerL) / (2 * step), nil
}

// LogarithmicGradientSensitivity 返回对数敏感性 d ln(Δp/L)/d ln Q。
// n<1 时该值 <1（亚线性），n=1 时等于 1，n>1 时 >1。
func LogarithmicGradientSensitivity(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) (float64, error) {
	deriv, err := GradientSensitivity(m, diameter, flowRate, opts)
	if err != nil {
		return 0, err
	}
	res, err := Solve(m, diameter, flowRate, opts)
	if err != nil {
		return 0, err
	}
	if res.DeltaPPerL <= 0 || flowRate <= 0 {
		return 0, fmt.Errorf("工作点处 Δp/L 或 Q 非正，无法取对数")
	}
	return deriv * flowRate / res.DeltaPPerL, nil
}

// FlowSensitivityToTauY 计算固定壁面剪应力下流量对屈服应力的敏感性
// dQ/dτy（m⁵/(N·s)），用中心差分近似。应为负：τy 升高流量下降。
func FlowSensitivityToTauY(m *fluid.Model, diameter, tauW, delta float64) (float64, error) {
	if m == nil {
		return 0, fmt.Errorf("流体模型为空")
	}
	if tauW <= m.TauY || delta <= 0 {
		return 0, fmt.Errorf(
			"需要 τw>τy 与正步长才能做敏感性分析（τw=%.6g, τy=%.6g, Δ=%.6g）",
			tauW, m.TauY, delta)
	}
	if m.TauY+delta >= tauW {
		return 0, fmt.Errorf("步长 %.6g Pa 使 τy 越过 τw=%.6g Pa", delta, tauW)
	}
	qHi := FlowRate(m.WithTauY(m.TauY+delta), diameter, tauW)
	qLo := FlowRate(m.WithTauY(m.TauY-delta), diameter, tauW)
	return (qHi - qLo) / (2 * delta), nil
}

// SublinearityRatio 返回 Δp/L(2Q)/Δp/L(Q)。n<1 时 <2，n=1 时 =2。
func SublinearityRatio(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) (float64, error) {
	base, err := Solve(m, diameter, flowRate, opts)
	if err != nil {
		return 0, err
	}
	doubled, err := Solve(m, diameter, 2*flowRate, opts)
	if err != nil {
		return 0, err
	}
	return doubled.DeltaPPerL / base.DeltaPPerL, nil
}

// SensitivityText 把对数敏感性格式化成一行可读说明。
func SensitivityText(logSens float64) string {
	switch {
	case math.Abs(logSens-1) < 1e-9:
		return "对数敏感性 = 1（牛顿线性）"
	case logSens < 1:
		return fmt.Sprintf("对数敏感性 = %.4f < 1（剪切变稀，亚线性）", logSens)
	default:
		return fmt.Sprintf("对数敏感性 = %.4f > 1（剪切增稠，超线性）", logSens)
	}
}
