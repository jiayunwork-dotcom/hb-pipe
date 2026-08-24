package fluid

import "math"

// ApparentViscosity 返回剪切率 γ̇ 下的表观粘度 η = τ(γ̇)/γ̇。
//
//	η = τy/γ̇ + K·γ̇^(n−1)
//
// γ̇→0 时：牛顿流体趋于 μ=K；有屈服应力或 n<1 的流体趋于无穷大，
// 此时返回 +Inf，表示不存在有限表观粘度。
func (m *Model) ApparentViscosity(gamma float64) float64 {
	if gamma <= 0 {
		if m.IsNewtonian() {
			return m.K
		}
		return math.Inf(1)
	}
	return m.ShearStress(gamma) / gamma
}

// ConsistencyAtShearRate 返回使本构在 γ̇ 处「幂律当量」的稠度系数
// Keq = τ(γ̇)/γ̇^n。对有屈服应力或非幂律指数，该值随 γ̇ 变化。
func (m *Model) ConsistencyAtShearRate(gamma float64) float64 {
	return m.ShearStress(gamma) / math.Pow(gamma, m.N)
}

// NewtonianViscosityEquivalent 返回以本模型 K 为动力粘度的牛顿孪生流体
// 粘度。该孪生流体用于交叉规则：与「n=1、τy=0 退回 Hagen–Poiseuille」
// 的退化要求做对照。返回值恒等于 K。
func (m *Model) NewtonianViscosityEquivalent() float64 {
	return m.K
}

// ShearThinning 报告该流体是否剪切变稀（n<1）。
func (m *Model) ShearThinning() bool {
	return m.N < 1
}

// ShearThickening 报告该流体是否剪切增稠（n>1）。
func (m *Model) ShearThickening() bool {
	return m.N > 1
}
