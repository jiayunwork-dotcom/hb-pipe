package hb

import (
	"errors"
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
)

// PlugVelocity 返回未屈服芯部的整体平动速度 u_plug（m/s）。
//
//	u_plug = (R/τw)·K^(−1/n)·(n/(n+1))·(τw−τy)^(1+1/n)
//
// τw ≤ τy 时无流动，返回 0。
func PlugVelocity(m *fluid.Model, diameter, tauW float64) float64 {
	R := diameter / 2
	if m == nil || diameter <= 0 || tauW <= m.TauY || tauW <= 0 {
		return 0
	}
	a := 1 / m.N
	A := tauW - m.TauY
	scale := math.Pow(m.K, -a) * m.N / (m.N + 1)
	return (R / tauW) * scale * math.Pow(A, a+1)
}

// VelocityProfile 计算径向位置 r（0 ≤ r ≤ R）处的流速（m/s）。
//
// r ≤ r0 处返回芯部平动速度，r > r0 处按剪切本构积分。超出管壁或
// τw ≤ τy 时返回 error，绝不返回无意义的数值。
func VelocityProfile(m *fluid.Model, diameter, tauW, r float64) (float64, error) {
	if m == nil {
		return 0, errors.New("流体模型为空")
	}
	if diameter <= 0 {
		return 0, errors.New("管径必须为正")
	}
	if tauW <= m.TauY {
		return 0, fmt.Errorf("τw=%.6g Pa ≤ τy=%.6g Pa，无流动", tauW, m.TauY)
	}
	R := diameter / 2
	if r < 0 || r > R {
		return 0, fmt.Errorf("径向位置 r=%.6g m 超出管壁 0..%.6g m", r, R)
	}
	if r <= R*m.TauY/tauW {
		return PlugVelocity(m, diameter, tauW), nil
	}
	a := 1 / m.N
	A := tauW - m.TauY
	tauR := tauW * r / R
	scale := math.Pow(m.K, -a) * m.N / (m.N + 1)
	return (R / tauW) * scale * (math.Pow(A, a+1) - math.Pow(tauR-m.TauY, a+1)), nil
}

// BulkAverageVelocity 由流量与截面积求平均流速 v̄ = Q/(π·R²)。
func BulkAverageVelocity(flowRate, diameter float64) float64 {
	R := diameter / 2
	return flowRate / (math.Pi * R * R)
}

// IsWithinCore 报告径向位置 r 是否落在未屈服核（r ≤ r0）内。
// τw ≤ τy 时整管未屈服，恒返回 true。
func IsWithinCore(tauY, tauW, r, diameter float64) bool {
	R := diameter / 2
	if tauW <= tauY {
		return true
	}
	return r <= R*tauY/tauW
}
