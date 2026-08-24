package fluid

import "math"

// ConsistencyUnit 由指数 n 返回稠度系数的量纲描述（用于报表展示）。
func ConsistencyUnit(n float64) string {
	switch {
	case n == 1:
		return "Pa·s"
	case n == 0:
		return "Pa"
	default:
		return "Pa·sⁿ"
	}
}

// PowerLawPrefactor 返回幂律管流流量闭式中出现的前置系数 n/(3n+1)。
// 该系数出现在 Q = nπR³/(3n+1)·(τw/K)^(1/n) 中。
func PowerLawPrefactor(n float64) float64 {
	return n / (3*n + 1)
}

// PowerLawFlowRate 计算无屈服应力（τy=0）的幂律流体在壁面剪应力 τw
// 下的圆管层流流量闭式：
//
//	Q = nπR³/(3n+1)·(τw/K)^(1/n)
//
// 指数 n 只作用于剪切率 (τw/K)^(1/n)，不对半径求幂。
func PowerLawFlowRate(m *Model, diameter, tauW float64) float64 {
	if m == nil || m.TauY != 0 || diameter <= 0 || tauW <= 0 {
		return 0
	}
	R := diameter / 2
	return PowerLawPrefactor(m.N) * math.Pi * math.Pow(R, 3) *
		math.Pow(tauW/m.K, 1/m.N)
}

// GeneralizedReynoldsNumber 计算 Metzner–Reed 广义雷诺数 Re_MR。
// 输入平均流速与密度；表观粘度取 8·v̄/D 处剪切率的值。
func GeneralizedReynoldsNumber(m *Model, diameter, velocity, density float64) float64 {
	if diameter <= 0 || velocity <= 0 || density <= 0 {
		return 0
	}
	gamma := ShearRateAtPipeWall(velocity, diameter)
	app := m.ApparentViscosity(gamma)
	if math.IsInf(app, 0) || app <= 0 {
		return math.Inf(1)
	}
	return density * velocity * diameter / app
}

// ShearRateAtPipeWall 计算牛顿当量壁面剪切率 8·v̄/D。
// v̄ 为平均流速（Q 除以横截面积）。
func ShearRateAtPipeWall(velocity, diameter float64) float64 {
	return 8 * velocity / diameter
}

// NominalShearRateFromFlow 由流量与管径直接给出表观壁面剪切率
// 8·v̄/D = 32·Q/(π·D³)，避免先算截面积。
func NominalShearRateFromFlow(flowRate, diameter float64) float64 {
	return 32 * flowRate / (math.Pi * diameter * diameter * diameter)
}
