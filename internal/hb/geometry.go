package hb

import (
	"math"

	"hb-pipe/internal/fluid"
)

// DimensionlessGradient 返回无量纲压降梯度。
//
// τy>0 时取 Π_G = (Δp/L)·D/τy（以屈服应力归一化壁面剪应力）；
// τy=0 时以稠度系数与管径构造参考应力 ref = K·D^(−n)，返回
// (Δp/L)·D/ref。跨管径、跨量级对照时可优先使用。
func DimensionlessGradient(m *fluid.Model, diameter, gradient float64) float64 {
	if m == nil || diameter <= 0 || gradient <= 0 {
		return 0
	}
	if m.TauY > 0 {
		return gradient * diameter / m.TauY
	}
	ref := m.K * math.Pow(diameter, -m.N)
	if ref <= 0 || math.IsInf(ref, 0) {
		return 0
	}
	return gradient * diameter / ref
}

// AspectRatio 返回管长与管径之比 L/D。层流核算通常要求长管（L≫D），
// 出口效应可忽略。
func AspectRatio(length, diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return length / diameter
}

// LaminarTimescale 返回层流扩散时间 D²/ν（ν 为运动粘度，m²/s）。
// 数值量级用于估计速度剖面充分发展所需时间。
func LaminarTimescale(diameter, kinematicViscosity float64) float64 {
	if kinematicViscosity <= 0 {
		return math.Inf(1)
	}
	return diameter * diameter / kinematicViscosity
}

// LaminarEntryLength 返回层流入口发展长度 Le = 0.06·Re·D。
// 对广义雷诺数 Re_MR 同样适用（非牛顿当量）。
func LaminarEntryLength(reynolds, diameter float64) float64 {
	return 0.06 * reynolds * diameter
}
