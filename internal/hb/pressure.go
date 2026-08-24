package hb

import "math"

// NewtonianGradient 计算牛顿流体（n=1、τy=0，μ=粘度）在管径 D、流量 Q
// 下的 Hagen–Poiseuille 压降梯度：
//
//	Δp/L = 128·μ·Q/(π·D⁴)
//
// 该式是 n=1、τy=0 时本核算必须退回的锚定公式。
func NewtonianGradient(viscosity, diameter, flowRate float64) float64 {
	return 128 * viscosity * flowRate / (math.Pi * math.Pow(diameter, 4))
}

// NewtonianWallShear 计算牛顿流体在管径 D、流量 Q 下的壁面剪应力：
//
//	τw = 32·μ·Q/(π·D³)
//
// 与 NewtonianGradient 满足 τw = (D/4)·Δp/L。
func NewtonianWallShear(viscosity, diameter, flowRate float64) float64 {
	return 32 * viscosity * flowRate / (math.Pi * math.Pow(diameter, 3))
}

// NewtonianCoreRadius 返回牛顿流体的核半径：恒为 0（全截面屈服）。
func NewtonianCoreRadius() float64 {
	return 0
}

// FanningFrictionFactor 由壁面剪应力、平均流速与密度计算 Fanning 摩擦系数
//
//	f = 2·τw/(ρ·v̄²)
//
// 流速或密度非正时返回 0（无意义输入不产生虚假数值）。
func FanningFrictionFactor(tauW, velocity, density float64) float64 {
	if velocity <= 0 || density <= 0 {
		return 0
	}
	return 2 * tauW / (density * velocity * velocity)
}

// DarcyFrictionFactor 由 Fanning 系数换算 Darcy 系数（4 倍关系）。
func DarcyFrictionFactor(fanning float64) float64 {
	return 4 * fanning
}

// HeadLossPerLength 由压降梯度、密度与重力加速度换算水头损失
// h_f/L = (Δp/L)/(ρ·g)。
func HeadLossPerLength(gradient, density, gravity float64) float64 {
	if density <= 0 || gravity <= 0 {
		return 0
	}
	return gradient / (density * gravity)
}
