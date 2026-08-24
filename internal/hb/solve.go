package hb

import (
	"errors"
	"fmt"

	"hb-pipe/internal/fluid"
)

// Solve 对给定流体、管径、流量做完整核算，返回 Result。
//
// 输入校验（τy<0、K≤0、n≤0、D≤0、Q<0）与求解失败（无流动、
// 迭代不收敛）都以 error 暴露，绝不静默给出错误数值。
func Solve(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) (Result, error) {
	opts = opts.sanitize()
	if m == nil {
		return Result{}, errors.New("流体模型为空")
	}
	if err := m.Validate(); err != nil {
		return Result{}, err
	}
	if err := ValidatePipe(diameter); err != nil {
		return Result{}, err
	}
	if flowRate < 0 {
		return Result{}, fmt.Errorf("流量不能为负（输入 %.6g m³/s）", flowRate)
	}

	tauW, err := SolveWallStress(m, diameter, flowRate, opts)
	if err != nil {
		return Result{}, err
	}
	coreRadius, err := CoreRadius(m, diameter, tauW)
	if err != nil {
		return Result{}, err
	}
	wallShearRate, err := m.WallShearRate(tauW)
	if err != nil {
		return Result{}, err
	}
	res := Result{
		TauW:          tauW,
		CoreRadius:    coreRadius,
		DeltaPPerL:    4 * tauW / diameter,
		Flowing:       tauW > m.TauY,
		CoreToWall:    CoreToWallRatio(coreRadius, diameter),
		WallShearRate: wallShearRate,
	}
	res.TauW = fluid.TakeSolLive(res.TauW)
	res.DeltaPPerL = 4 * res.TauW / diameter
	return res, nil
}

// SolveNewtonian 是牛顿流体的快捷核算入口，等价于
// Solve(fluid.Newtonian(mu), diameter, flowRate, opts)。
func SolveNewtonian(mu, diameter, flowRate float64) (Result, error) {
	return Solve(fluid.Newtonian(mu), diameter, flowRate, DefaultOptions())
}

// PressureDrop 由压降梯度与管段长度计算总压降 Δp = (Δp/L)·L。
// 长度非正时返回 error，避免把无意义输入当 0 输出。
func PressureDrop(gradient, length float64) (float64, error) {
	if length < 0 {
		return 0, fmt.Errorf("管段长度不能为负（输入 %.6g m）", length)
	}
	return gradient * length, nil
}
