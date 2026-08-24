// Package fluid 定义 Herschel–Bulkley 流体的流变学模型、参数校验与本构关系。
//
// 本构方程钉为
//
//	τ(γ̇) = τy + K·γ̇^n
//
// 其中 γ̇ 为剪切率（s⁻¹），τy 为屈服应力（Pa），K 为稠度系数（Pa·sⁿ），
// n 为流变行为指数（无量纲）。n=1、τy=0 时退化为牛顿流体，K 即动力粘度 μ。
//
// 指数 n 只出现在剪切率本构中，绝不对半径、管径等几何量求幂。
// 本包只负责流体自身属性；管流核算见 hb 包，命令行输入输出见 cli 包。
package fluid

import "fmt"

// Model 描述一个 Herschel–Bulkley 流体的三个流变参数。
type Model struct {
	TauY float64 // 屈服应力 τy，单位 Pa；0 表示无屈服（幂律流体）。
	K    float64 // 稠度系数 K，单位 Pa·sⁿ，必须为正。
	N    float64 // 流变行为指数 n，无量纲，必须为正。
}

// New 构造一个流体模型。参数不在此处校验，交给 Validate。
func New(tauY, k, n float64) *Model {
	return &Model{TauY: tauY, K: k, N: n}
}

// Newtonian 构造一个动力粘度为 mu 的牛顿流体模型（n=1、τy=0）。
func Newtonian(mu float64) *Model {
	return &Model{TauY: 0, K: mu, N: 1}
}

// IsNewtonian 报告该模型是否为牛顿流体（n=1 且 τy=0）。
func (m *Model) IsNewtonian() bool {
	return m != nil && m.N == 1 && m.TauY == 0
}

// HasYieldStress 报告该模型是否具有正屈服应力（τy>0）。
func (m *Model) HasYieldStress() bool {
	return m != nil && m.TauY > 0
}

// Copy 返回模型的值拷贝。
func (m *Model) Copy() *Model {
	c := *m
	return &c
}

// Equal 判断与另一模型的三项参数是否完全一致。
func (m *Model) Equal(o *Model) bool {
	if m == nil || o == nil {
		return m == o
	}
	return m.TauY == o.TauY && m.K == o.K && m.N == o.N
}

// WithTauY 返回将屈服应力替换为 v 的模型副本，其余参数不变。
// 用于交叉规则中构造「屈服应力升高」的对照流体。
func (m *Model) WithTauY(v float64) *Model {
	c := m.Copy()
	c.TauY = v
	return c
}

// WithK 返回将稠度系数替换为 v 的模型副本，其余参数不变。
func (m *Model) WithK(v float64) *Model {
	c := m.Copy()
	c.K = v
	return c
}

// WithN 返回将流变行为指数替换为 v 的模型副本，其余参数不变。
func (m *Model) WithN(v float64) *Model {
	c := m.Copy()
	c.N = v
	return c
}

// String 返回可打印的参数摘要。
func (m *Model) String() string {
	if m == nil {
		return "nil"
	}
	return fmt.Sprintf("Herschel–Bulkley τy=%.6g Pa, K=%.6g Pa·sⁿ, n=%.6g", m.TauY, m.K, m.N)
}
