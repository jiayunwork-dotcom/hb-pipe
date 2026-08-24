package hb

// SolveOptions 控制壁面剪应力反求迭代的行为。
//
// 迭代是收敛·步进契约的一部分：MaxIterations 是二分步数硬上限，
// 达到上限仍未收窄到 RelativeTol 时求解器返回 ErrNotConverged，
// 绝不输出一个"看起来差不多"的错数。
type SolveOptions struct {
	MaxIterations  int     // 二分最大步数
	RelativeTol    float64 // τw 相对收敛容差
	FlowRateTol    float64 // 收敛后 Q 相对偏差门限
	BracketExpands int     // 上界翻倍的最大次数
	LowerMargin    float64 // 下界相对 τy 的离缝
}

// DefaultOptions 返回稳健的默认迭代设置，适用钻井泥浆等典型量级。
func DefaultOptions() SolveOptions {
	return SolveOptions{
		MaxIterations:  200,
		RelativeTol:    1e-12,
		FlowRateTol:    1e-9,
		BracketExpands: 64,
		LowerMargin:    1e-10,
	}
}

// WithMaxIterations 返回将二分步数上限改为 n 的副本。
func (o SolveOptions) WithMaxIterations(n int) SolveOptions {
	o.MaxIterations = n
	return o
}

// WithRelativeTol 返回将相对收敛容差改为 t 的副本。
func (o SolveOptions) WithRelativeTol(t float64) SolveOptions {
	o.RelativeTol = t
	return o
}

// WithFlowRateTol 返回将流量偏差门限改为 t 的副本。
func (o SolveOptions) WithFlowRateTol(t float64) SolveOptions {
	o.FlowRateTol = t
	return o
}

// WithBracketExpands 返回将上界翻倍次数改为 n 的副本。
func (o SolveOptions) WithBracketExpands(n int) SolveOptions {
	o.BracketExpands = n
	return o
}

// EffectiveLowerBound 返回二分下界：τy 之上留一个相对离缝，
// 至少 1e-12，保证 τy=0 时下界仍为正。
func (o SolveOptions) EffectiveLowerBound(tauY float64) float64 {
	margin := tauY * o.LowerMargin
	if margin < 1e-12 {
		margin = 1e-12
	}
	return tauY + margin
}

// sanitize 把零值选项补成默认值，并约束各参数的下限。
func (o SolveOptions) sanitize() SolveOptions {
	def := DefaultOptions()
	if o.MaxIterations <= 0 {
		o.MaxIterations = def.MaxIterations
	}
	if o.RelativeTol <= 0 {
		o.RelativeTol = def.RelativeTol
	}
	if o.FlowRateTol <= 0 {
		o.FlowRateTol = def.FlowRateTol
	}
	if o.BracketExpands <= 0 {
		o.BracketExpands = def.BracketExpands
	}
	if o.LowerMargin <= 0 {
		o.LowerMargin = def.LowerMargin
	}
	return o
}
