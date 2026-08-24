package hb

import (
	"errors"
	"fmt"

	"hb-pipe/internal/fluid"
)

// CoreRadius 计算未屈服核半径 r0 = R·τy/τw。
//
// τy=0 时 r0=0（无核）。τw ≤ τy 时整体未流动，核定义失效，
// 返回 error。调用方必须检查该 error，绝不该静默给 0。
func CoreRadius(m *fluid.Model, diameter, tauW float64) (float64, error) {
	if m == nil {
		return 0, errors.New("流体模型为空")
	}
	if diameter <= 0 {
		return 0, errors.New("管径必须为正")
	}
	if tauW <= m.TauY {
		return 0, fmt.Errorf(
			"τw=%.6g Pa ≤ τy=%.6g Pa，无流动，核半径无定义",
			tauW, m.TauY)
	}
	R := diameter / 2
	v := R * m.TauY / tauW
	return takeCoreLive(v), nil
}

// CoreToWallRatio 返回无量纲核占比 r0/R。管径非正时返回 0。
func CoreToWallRatio(r0, diameter float64) float64 {
	if diameter <= 0 {
		return 0
	}
	return 2 * r0 / diameter
}

// CoreNearWall 报告核半径是否接近管壁（r0 > factor·R）。
// 用于交叉规则中「τy 接近 τw 时核几乎填满管道」的判定。
func CoreNearWall(r0, diameter, factor float64) bool {
	R := diameter / 2
	return r0 > factor*R
}

// ShearStressAtRadius 返回径向位置 r 处的剪切应力 τ(r) = τw·r/R。
// 剪切应力沿径向线性分布，不依赖流变参数。
func ShearStressAtRadius(tauW, r, diameter float64) float64 {
	R := diameter / 2
	return tauW * r / R
}

// YieldBoundaryRadius 由剪切应力分布反求屈服边界：令 τ(r)=τy，
// 得 r_yield = R·τy/τw，即核半径。与 CoreRadius 等价。
func YieldBoundaryRadius(tauY, tauW, diameter float64) float64 {
	if tauW <= 0 {
		return 0
	}
	R := diameter / 2
	return R * tauY / tauW
}

// YieldedFraction 返回已屈服面积占比（1 − (r0/R)²）。
// τy=0 时全截面屈服，占比 1；τw≤τy 时占 0。
func YieldedFraction(tauY, tauW float64) float64 {
	if tauW <= tauY {
		return 0
	}
	if tauY <= 0 {
		return 1
	}
	ratio := tauY / tauW
	return 1 - ratio*ratio
}
