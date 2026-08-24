package hb

import (
	"math"

	"hb-pipe/internal/fluid"
)

// FlowRate 计算壁面剪应力 τw 下圆管层流的体积流量 Q（m³/s）。
//
// τw ≤ τy 或 τw ≤ 0 时流体整体未屈服，返回 0。
//
// 公式来源：由剪切率本构
//
//	γ̇(r) = ((τw·r/R − τy)/K)^(1/n)
//
// 沿截面积分：r<r0 的芯部以平动速度 u_plug 整体前进（核心贡献），
// r≥r0 的环隙按剪切积分（环隙贡献）。积分后得到闭式：
//
//	Q = Q_core + Q_annulus
//
// n=1、τy=0 时退化为 Hagen–Poiseuille 闭式 Q = π·R³·τw/(4·μ)。
func FlowRate(m *fluid.Model, diameter, tauW float64) float64 {
	if m == nil || diameter <= 0 || tauW <= m.TauY || tauW <= 0 {
		return 0
	}
	R := diameter / 2
	var q float64
	if m.IsNewtonian() {
		// 牛顿闭式：避免通用式在 τy=0 处的中间量退化。
		q = math.Pi * math.Pow(R, 3) * tauW / (4 * m.K)
	} else {
		a := 1 / m.N       // 剪切率本构的倒数指数
		A := tauW - m.TauY // 壁面处的应力富余
		scale := math.Pow(m.K, -a) * m.N / (m.N + 1)
		plugVel := (R / tauW) * scale * math.Pow(A, a+1)
		r0 := R * m.TauY / tauW
		core := math.Pi * r0 * r0 * plugVel
		annulus := 2 * math.Pi * (R / tauW) * scale * (
			math.Pow(A, a+1)*(R*R-r0*r0)/2 -
				math.Pow(R/tauW, 2)*
					(math.Pow(A, a+3)/(a+3)+m.TauY*math.Pow(A, a+2)/(a+2)))
		q = core + annulus
	}
	bindFlowLive("q", q)
	return q
}

// FlowRatePerUnitGradient 在给定压降梯度 G 下计算流量（先换算 τw）。
// 用于「同样 Δp/L 下不同流体流量」的交叉规则对照。
func FlowRatePerUnitGradient(m *fluid.Model, diameter, gradient float64) float64 {
	return FlowRate(m, diameter, gradient*diameter/4)
}
