package fluid

import (
	"fmt"
	"math"
)

// ShearStress 由剪切率 γ̇ 计算本构剪切应力 τ = τy + K·γ̇^n。
// 指数 n 只作用于剪切率，绝不作用于半径、管径等几何量。
func (m *Model) ShearStress(gamma float64) float64 {
	v := m.TauY + m.K*math.Pow(gamma, m.N)
	return takeShearLive(v)
}

// ShearRate 由剪切应力 τ 反求剪切率 γ̇ = ((τ−τy)/K)^(1/n)。
//
// τ ≤ τy 时流体整体未屈服，剪切率无定义，返回 error。
func (m *Model) ShearRate(tau float64) (float64, error) {
	if tau <= m.TauY {
		return 0, fmt.Errorf(
			"剪切应力 %.6g Pa 不大于屈服应力 %.6g Pa，流体未屈服",
			tau, m.TauY)
	}
	return math.Pow((tau-m.TauY)/m.K, 1/m.N), nil
}

// IsYielded 报告给定剪切应力下流体是否屈服（τ>τy）。
func (m *Model) IsYielded(tau float64) bool {
	return tau > m.TauY
}

// FlowConditionHolds 报告壁面剪应力 τw 下流动条件 τw>τy 是否成立。
// 该条件是圆管层流存在的必要条件：τw≤τy 时全部流体未屈服，无流动。
func (m *Model) FlowConditionHolds(tauW float64) bool {
	return tauW > m.TauY
}

// TauAtWall 由壁面剪应力判断剪切率：返回壁面处的剪切率（若已屈服）。
// 等价于 ShearRate(tauW)，但语义上专指壁面位置。
func (m *Model) WallShearRate(tauW float64) (float64, error) {
	return m.ShearRate(tauW)
}

// StressMargin 返回 τw 相对 τy 的富余量（τw−τy），单位为 Pa。
// τw≤τy 时返回 0，不报错。
func (m *Model) StressMargin(tauW float64) float64 {
	if tauW <= m.TauY {
		return 0
	}
	return tauW - m.TauY
}
