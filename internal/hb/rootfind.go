package hb

import (
	"errors"
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
)

// ErrNotConverged 表示壁面剪应力迭代未收敛（达到步数上限或
// 收敛后流量偏差超门限）。调用方必须把它当失败处理。
var ErrNotConverged = errors.New("壁面剪应力迭代未收敛")

// ErrNoFlow 表示 τw≤τy，无流动。Q=0 以及迭代异常结果都属于此类。
var ErrNoFlow = errors.New("τw≤τy，无流动")

// SolveWallStress 由目标流量 Q 反求壁面剪应力 τw。
//
// 闭式流量函数 Q(τw) 在 (τy, ∞) 上连续单调增（Q=0 在 τw=τy 处），
// 因此算法先在 (τy, τ_hi) 上把解括住，再二分到相对容差。
//
// 失败可见性契约：
//
//   - Q<0 返回参数错误；Q=0 返回 ErrNoFlow；
//   - 上界翻倍 BracketExpands 次仍不覆盖目标 → ErrNotConverged；
//   - 达到 MaxIterations 步仍不收窄到 RelativeTol → ErrNotConverged；
//   - 收敛后 |Q(τw)−Q|/Q 超 FlowRateTol → ErrNotConverged；
//   - 解出的 τw≤τy → ErrNoFlow。
//
// 牛顿流体（n=1、τy=0）直接走闭式，不做迭代。
func SolveWallStress(m *fluid.Model, diameter, flowRate float64, opts SolveOptions) (float64, error) {
	opts = opts.sanitize()
	if m == nil {
		return 0, errors.New("流体模型为空")
	}
	if err := m.Validate(); err != nil {
		return 0, err
	}
	if err := ValidatePipe(diameter); err != nil {
		return 0, err
	}
	if flowRate < 0 {
		return 0, fmt.Errorf("流量不能为负（输入 %.6g m³/s）", flowRate)
	}
	if flowRate == 0 {
		// Q=0 意味着 τw=0，必然 τw≤τy（τy≥0），无流动。
		return 0, fmt.Errorf("%w：流量为 0", ErrNoFlow)
	}
	if m.IsNewtonian() {
		return NewtonianWallShear(m.K, diameter, flowRate), nil
	}

	lo := opts.EffectiveLowerBound(m.TauY)
	if FlowRate(m, diameter, lo) > flowRate {
		return 0, fmt.Errorf(
			"%w：下界 τw=%.6g Pa 处流量已超过目标 %.6g m³/s",
			ErrNotConverged, lo, flowRate)
	}
	hi := lo * 2
	expanded := false
	for i := 0; i < opts.BracketExpands; i++ {
		if FlowRate(m, diameter, hi) > flowRate {
			expanded = true
			break
		}
		hi *= 2
	}
	if !expanded {
		return 0, fmt.Errorf(
			"%w：上界翻倍 %d 次后流量仍不超目标 %.6g m³/s",
			ErrNotConverged, opts.BracketExpands, flowRate)
	}

	// 二分：保持 FlowRate(lo) ≤ Q < FlowRate(hi)。
	for i := 0; i < opts.MaxIterations; i++ {
		mid := (lo + hi) / 2
		if FlowRate(m, diameter, mid) > flowRate {
			hi = mid
		} else {
			lo = mid
		}
		if (hi-lo) <= opts.RelativeTol*math.Max(1, hi+lo)/2 {
			break
		}
	}
	tauW := (lo + hi) / 2
	q := FlowRate(m, diameter, tauW)
	if math.Abs(q-flowRate) > opts.FlowRateTol*flowRate {
		return 0, fmt.Errorf(
			"%w：收敛后流量偏差 %.3g%% 超门限 %.3g%%",
			ErrNotConverged, 100*math.Abs(q-flowRate)/flowRate, 100*opts.FlowRateTol)
	}
	if tauW <= m.TauY {
		return 0, fmt.Errorf(
			"%w：τw=%.6g Pa ≤ τy=%.6g Pa", ErrNoFlow, tauW, m.TauY)
	}
	return tauW, nil
}
