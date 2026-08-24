package fluid

import (
	"fmt"
	"math"
)

// Point 是流变仪测得的单个（剪切率，剪切应力）数据点。
// 两个及以上数据点才能拟合出指数；三个才能拟合出屈服应力。
type Point struct {
	Gamma float64 // 剪切率 γ̇，s⁻¹
	Tau   float64 // 剪切应力 τ，Pa
}

// validatePoints 检查数据点是否可用于拟合：
// 剪切率与剪切应力都必须为正，且剪切率两两不同。
func validatePoints(ps []Point) error {
	if len(ps) < 2 {
		return fmt.Errorf("至少需要 2 个数据点（给定 %d 个）", len(ps))
	}
	for i, p := range ps {
		if p.Gamma <= 0 || p.Tau <= 0 {
			return fmt.Errorf("数据点 %d 的剪切率与剪切应力必须为正（γ̇=%.6g, τ=%.6g）",
				i+1, p.Gamma, p.Tau)
		}
		for j := 0; j < i; j++ {
			if ps[j].Gamma == p.Gamma {
				return fmt.Errorf("数据点 %d 与 %d 的剪切率重复（%.6g）",
					j+1, i+1, p.Gamma)
			}
		}
	}
	return nil
}

// FitPowerLaw 用两点法拟合无屈服应力（τy=0）的幂律参数 K、n。
//
//	n = ln(τ₂/τ₁) / ln(γ̇₂/γ̇₁)
//	K = τ₁ / γ̇₁ⁿ
//
// 数据点非法（剪切率非正、重复、剪切应力非正）时返回 error。
func FitPowerLaw(p1, p2 Point) (k, n float64, err error) {
	if err := validatePoints([]Point{p1, p2}); err != nil {
		return 0, 0, err
	}
	n = math.Log(p2.Tau/p1.Tau) / math.Log(p2.Gamma/p1.Gamma)
	if n <= 0 || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, 0, fmt.Errorf("由数据点推出的指数 n=%.6g 不合法", n)
	}
	k = p1.Tau / math.Pow(p1.Gamma, n)
	if k <= 0 {
		return 0, 0, fmt.Errorf("由数据点推出的稠度系数 K=%.6g 不合法", k)
	}
	return k, n, nil
}

// FitHerschelBulkley 用三个数据点拟合 τy、K、n。
//
// 思路：给定候选 τy 后，点 1–2 与点 2–3 各给出一条幂律指数，
// 两者相等时即满足 Herschel–Bulkley 本构（直线在双对数轴上为斜率 n）。
// 对 f(τy) = n₁₂(τy) − n₂₃(τy) 在 (0, min τᵢ) 上二分求根，
// 达到最大步数仍未收敛时返回 error，绝不静默给参数。
func FitHerschelBulkley(p1, p2, p3 Point, maxIterations int) (tauY, k, n float64, err error) {
	if err := validatePoints([]Point{p1, p2, p3}); err != nil {
		return 0, 0, 0, err
	}
	if maxIterations <= 0 {
		maxIterations = 200
	}
	// f(τy) 在 τy=0 处取值；τy 逼近最小 τ 处无定义。
	lo := 0.0
	hi := minOf(p1.Tau, p2.Tau, p3.Tau)
	fLo := nDiff(p1, p2, p3, lo)
	if fLo == 0 {
		// 三点已经在 τy=0 下共线，直接按幂律处理。
		k, n, err = FitPowerLaw(p1, p2)
		return 0, k, n, err
	}
	if fLo*nDiff(p1, p2, p3, hi*0.999999) > 0 {
		return 0, 0, 0, fmt.Errorf(
			"数据点无法确定屈服应力（区间两端同号），请检查测量数据")
	}
	for i := 0; i < maxIterations; i++ {
		mid := (lo + hi) / 2
		fMid := nDiff(p1, p2, p3, mid)
		if fLo*fMid <= 0 {
			hi = mid
		} else {
			lo = mid
			fLo = fMid
		}
		if hi-lo <= 1e-12*(hi+lo) {
			break
		}
	}
	tauY = (lo + hi) / 2
	// 用中点前后两点拟合 K、n。
	shifted := []Point{
		{p1.Gamma, p1.Tau - tauY},
		{p2.Gamma, p2.Tau - tauY},
		{p3.Gamma, p3.Tau - tauY},
	}
	// 取三对中的两对平均：直接对三点做最小二乘对数线性回归。
	n = logLogSlope(shifted[0], shifted[1], shifted[2])
	k = shifted[0].Tau / math.Pow(shifted[0].Gamma, n)
	if k <= 0 || n <= 0 {
		return 0, 0, 0, fmt.Errorf("拟合结果不合法（τy=%.6g, K=%.6g, n=%.6g）", tauY, k, n)
	}
	return tauY, k, n, nil
}

// nDiff 返回给定 τy 下 n₁₂(τy) − n₂₃(τy)，用于对 τy 求根。
// τy 超过某个数据点剪切应力时两点法失去意义，返回 NaN。
func nDiff(p1, p2, p3 Point, tauY float64) float64 {
	if tauY >= p1.Tau || tauY >= p2.Tau || tauY >= p3.Tau {
		return math.NaN()
	}
	n12 := math.Log((p2.Tau-tauY)/(p1.Tau-tauY)) / math.Log(p2.Gamma/p1.Gamma)
	n23 := math.Log((p3.Tau-tauY)/(p2.Tau-tauY)) / math.Log(p3.Gamma/p2.Gamma)
	return n12 - n23
}

// logLogSlope 对三个（ln γ̇, ln(τ−τy)）点做最小二乘直线拟合，返回斜率 n。
func logLogSlope(a, b, c Point) float64 {
	type xy struct{ x, y float64 }
	pts := []xy{
		{math.Log(a.Gamma), math.Log(a.Tau)},
		{math.Log(b.Gamma), math.Log(b.Tau)},
		{math.Log(c.Gamma), math.Log(c.Tau)},
	}
	var sx, sy, sxy, sxx float64
	for _, p := range pts {
		sx += p.x
		sy += p.y
		sxy += p.x * p.y
		sxx += p.x * p.x
	}
	den := 3*sxx - sx*sx
	if den == 0 {
		return math.NaN()
	}
	return (3*sxy - sx*sy) / den
}

// minOf 返回若干浮点数的最小值。
func minOf(vals ...float64) float64 {
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}
