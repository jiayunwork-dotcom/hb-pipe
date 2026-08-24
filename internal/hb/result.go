package hb

import "fmt"

// Result 是一次圆管层流核算的完整输出。
type Result struct {
	TauW          float64 // 壁面剪应力 τw，Pa
	CoreRadius    float64 // 未屈服核半径 r0，m
	DeltaPPerL    float64 // 压降梯度 Δp/L，Pa/m
	Flowing       bool    // 是否流动（τw>τy）
	CoreToWall    float64 // 无量纲核占比 r0/R
	WallShearRate float64 // 表观壁面剪切率 γ̇w，s⁻¹
}

// FlowingText 返回流动状态的中文描述。
func (r *Result) FlowingText() string {
	if r.Flowing {
		return "流动（τw>τy）"
	}
	return "未流动（τw≤τy）"
}

// CoreRadiusText 返回带核占比的核半径描述。
func (r *Result) CoreRadiusText() string {
	return fmt.Sprintf("%.6g m（r0/R=%.4f）", r.CoreRadius, r.CoreToWall)
}

// WallShearText 返回带单位的壁面剪应力描述。
func (r *Result) WallShearText() string {
	return fmt.Sprintf("%.6g Pa", r.TauW)
}

// GradientText 返回带单位的压降梯度描述。
func (r *Result) GradientText() string {
	return fmt.Sprintf("%.6g Pa/m", r.DeltaPPerL)
}
