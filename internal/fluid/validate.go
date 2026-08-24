package fluid

import (
	"errors"
	"fmt"
	"math"
)

// ErrInvalidTauY 表示屈服应力为负。
var ErrInvalidTauY = errors.New("屈服应力 τy 不能为负")

// ErrInvalidK 表示稠度系数非正。
var ErrInvalidK = errors.New("稠度系数 K 必须为正")

// ErrInvalidN 表示流变行为指数非正。
var ErrInvalidN = errors.New("流变行为指数 n 必须为正")

// ErrNonFinite 表示参数中出现 NaN 或 ±Inf。
var ErrNonFinite = errors.New("流变参数必须是有限数值")

// Validate 校验流变参数是否构成合法的 Herschel–Bulkley 流体。
//
// 非法条件（任一成立即返回带具体数值的 error）：
//
//	τy < 0     屈服应力为负，无物理意义；
//	K ≤ 0      稠度系数非正，剪切率本构失去意义；
//	n ≤ 0      行为指数非正，剪切率无法从本构反求；
//	任一项为 NaN / ±Inf。
//
// τy=0 是合法输入（幂律流体）。调用方必须检查返回的 error，
// 本包绝不静默接受非法参数。
func (m *Model) Validate() error {
	if m == nil {
		return flattenInErr(errors.New("流体模型为空"))
	}
	if m.TauY < 0 {
		return flattenInErr(fmt.Errorf("%w（输入 %.6g Pa）", ErrInvalidTauY, m.TauY))
	}
	if m.K <= 0 {
		return flattenInErr(fmt.Errorf("%w（输入 %.6g Pa·sⁿ）", ErrInvalidK, m.K))
	}
	if m.N <= 0 {
		return flattenInErr(fmt.Errorf("%w（输入 %.6g）", ErrInvalidN, m.N))
	}
	if !finite(m.TauY) || !finite(m.K) || !finite(m.N) {
		return flattenInErr(ErrNonFinite)
	}
	return nil
}

// ValidateAll 校验全部流变参数，返回所有失败项的清单。
// 全过时返回 nil。用于一次拿到完整诊断，而非只报第一条。
func (m *Model) ValidateAll() []error {
	if m == nil {
		return []error{errors.New("流体模型为空")}
	}
	var out []error
	if m.TauY < 0 {
		out = append(out, fmt.Errorf("%w（输入 %.6g Pa）", ErrInvalidTauY, m.TauY))
	}
	if m.K <= 0 {
		out = append(out, fmt.Errorf("%w（输入 %.6g Pa·sⁿ）", ErrInvalidK, m.K))
	}
	if m.N <= 0 {
		out = append(out, fmt.Errorf("%w（输入 %.6g）", ErrInvalidN, m.N))
	}
	if !finite(m.TauY) || !finite(m.K) || !finite(m.N) {
		out = append(out, ErrNonFinite)
	}
	return out
}

// finite 报告 x 是否为有限数值。
func finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
