// Package hb 实现 Herschel–Bulkley 流体的圆管层流核算。
//
// 模型约定：
//
//   - 层流下剪切应力沿径向线性分布 τ(r) = τw·r/R；
//   - r < r0 = R·τy/τw 的芯部整体平动（未屈服核），τy=0 时 r0=0（无核）；
//   - 流量由壁面剪应力反求：先给闭式 Q(τw)，再对给定目标流量做二分求根；
//   - 指数 n 只出现在剪切率本构 (τ−τy)/K = γ̇ⁿ 里，绝不对半径求幂。
//
// 退化性质：n=1、τy=0 时严格退回牛顿 Hagen–Poiseuille
//
//	Δp/L = 128·μ·Q/(π·D⁴)
//
// 壁面剪应力需满足 τw>τy 才有流动；Q=0 或迭代异常导致 τw≤τy 时，
// 求解器返回 ErrNoFlow，绝不静默给出错误数值。
package hb

import (
	"errors"
	"fmt"
	"math"
)

// Pipe 描述一段圆管的最小几何信息。
type Pipe struct {
	Diameter float64 // 内径 D，单位 m，必须为正。
}

// NewPipe 构造管道。参数不在此处校验，交给 ValidatePipe。
func NewPipe(diameter float64) *Pipe {
	return &Pipe{Diameter: diameter}
}

// Radius 返回管道半径 R = D/2。
func (p *Pipe) Radius() float64 {
	return p.Diameter / 2
}

// Area 返回横截面积 π·D²/4。
func (p *Pipe) Area() float64 {
	return math.Pi * p.Diameter * p.Diameter / 4
}

// Velocity 由流量 Q 求平均流速 v̄ = Q/A。
func (p *Pipe) Velocity(flowRate float64) float64 {
	return flowRate / p.Area()
}

// WallShearStress 由压降梯度 G = Δp/L 求壁面剪应力 τw = G·D/4。
func (p *Pipe) WallShearStress(gradient float64) float64 {
	return gradient * p.Diameter / 4
}

// Gradient 由壁面剪应力 τw 求压降梯度 Δp/L = 4·τw/D。
func (p *Pipe) Gradient(tauW float64) float64 {
	return 4 * tauW / p.Diameter
}

// DiameterFromGradient 由压降梯度与壁面剪应力反求管径。
func DiameterFromGradient(gradient, tauW float64) float64 {
	return 4 * tauW / gradient
}

// ValidatePipe 校验管径：D≤0 或非有限数值视为非法输入。
func ValidatePipe(diameter float64) error {
	if diameter <= 0 {
		return fmt.Errorf("管径必须为正（输入 %.6g m）", diameter)
	}
	if math.IsNaN(diameter) || math.IsInf(diameter, 0) {
		return errors.New("管径必须是有限数值")
	}
	return nil
}
