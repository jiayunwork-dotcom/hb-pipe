package hb

import (
	"fmt"

	"hb-pipe/internal/fluid"
)

// LaminarRegime 描述一次核算的流态判定结果。
type LaminarRegime struct {
	Reynolds   float64 // 广义雷诺数 Re_MR
	Laminar    bool    // 是否处于层流
	CriticalRe float64 // 采用的临界雷诺数（默认 2100）
}

// CriticalReynoldsLaminar 是层流判定的默认临界雷诺数。
const CriticalReynoldsLaminar = 2100.0

// ClassifyLaminar 用 Metzner–Reed 广义雷诺数判定流态是否处于层流。
// 密度、流量、管径任一非正时返回 error，不输出虚假判定。
func ClassifyLaminar(m *fluid.Model, diameter, flowRate, density float64) (LaminarRegime, error) {
	if m == nil {
		return LaminarRegime{}, fmt.Errorf("流体模型为空")
	}
	if err := m.Validate(); err != nil {
		return LaminarRegime{}, err
	}
	if err := ValidatePipe(diameter); err != nil {
		return LaminarRegime{}, err
	}
	if flowRate <= 0 || density <= 0 {
		return LaminarRegime{}, fmt.Errorf(
			"流量与密度都必须为正才能判定流态（Q=%.6g, ρ=%.6g）", flowRate, density)
	}
	pipe := NewPipe(diameter)
	velocity := pipe.Velocity(flowRate)
	re := fluid.GeneralizedReynoldsNumber(m, diameter, velocity, density)
	return LaminarRegime{
		Reynolds:   re,
		Laminar:    re < CriticalReynoldsLaminar,
		CriticalRe: CriticalReynoldsLaminar,
	}, nil
}

// LaminarStatusText 返回流态的中文描述。
func (r LaminarRegime) LaminarStatusText() string {
	if r.Laminar {
		return fmt.Sprintf("层流（Re_MR=%.6g < %.0f）", r.Reynolds, r.CriticalRe)
	}
	return fmt.Sprintf("非层流（Re_MR=%.6g ≥ %.0f，超出本核算适用范围）",
		r.Reynolds, r.CriticalRe)
}
