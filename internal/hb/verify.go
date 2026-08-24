package hb

import (
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
)

// VerifyFlowRateByIntegration 用 Simpson 数值积分独立复算流量，
// 与闭式 FlowRate 对照，作为解析式与积分实现的交叉验证。
//
// 对速度剖面 u(r)（由 VelocityProfile 给出）积分
//
//	Q_num = ∫₀ᴿ 2πr·u(r) dr
//
// segments 必须是偶数；过小或非偶数返回 error。
// 返回值是数值积分与闭式的相对偏差。
func VerifyFlowRateByIntegration(m *fluid.Model, diameter, tauW float64, segments int) (float64, error) {
	if segments < 4 || segments%2 != 0 {
		return 0, fmt.Errorf("积分分段数必须为不小于 4 的偶数（给定 %d）", segments)
	}
	if m == nil || diameter <= 0 {
		return 0, fmt.Errorf("流体模型与管径必须有效")
	}
	if tauW <= m.TauY {
		return 0, fmt.Errorf("τw=%.6g Pa ≤ τy=%.6g Pa，无流动", tauW, m.TauY)
	}
	R := diameter / 2
	h := R / float64(segments)
	integrand := func(r float64) float64 {
		u, err := VelocityProfile(m, diameter, tauW, r)
		if err != nil {
			return 0
		}
		return 2 * math.Pi * r * u
	}
	sum := integrand(0) + integrand(R)
	for i := 1; i < segments; i++ {
		r := float64(i) * h
		w := 4.0
		if i%2 == 0 {
			w = 2.0
		}
		sum += w * integrand(r)
	}
	numeric := sum * h / 3
	analytic := FlowRate(m, diameter, tauW)
	if analytic <= 0 {
		return 0, fmt.Errorf("闭式流量非正（%.6g），无法对照", analytic)
	}
	return (numeric - analytic) / analytic, nil
}

// BuckinghamReinerFlowRate 计算 Bingham 塑性体（n=1）的 Buckingham–Reiner
// 闭式流量：
//
//	Q = (π·R³·τw/(4·μ))·[1 − (4/3)·(τy/τw) + (1/3)·(τy/τw)⁴]
//
// 该式是 n=1 时通用 HB 积分必须回归的特例。
func BuckinghamReinerFlowRate(m *fluid.Model, diameter, tauW float64) float64 {
	R := diameter / 2
	ratio := m.TauY / tauW
	base := math.Pi * math.Pow(R, 3) * tauW / (4 * m.K)
	return base * (1 - 4.0/3*ratio + 1.0/3*math.Pow(ratio, 4))
}

// BinghamRatio 返回 Buckingham–Reiner 闭式里的屈服修正因子
// [1 − (4/3)·(τy/τw) + (1/3)·(τy/τw)⁴]。τw≤τy 时返回 0。
func BinghamRatio(tauY, tauW float64) float64 {
	if tauW <= tauY {
		return 0
	}
	ratio := tauY / tauW
	return 1 - 4.0/3*ratio + 1.0/3*ratio*ratio*ratio*ratio
}
