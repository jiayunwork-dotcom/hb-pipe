package cli

import (
	"fmt"

	"hb-pipe/internal/fluid"
)

// FormatPressure 把帕斯卡格式化为带 SI 前缀的人类可读字符串。
// 自动选择 Pa / kPa / bar / MPa，保留三位有效数字。
func FormatPressure(pa float64) string {
	switch {
	case pa >= 1e6:
		return fmt.Sprintf("%.3g MPa", pa/fluid.PaPerMPa)
	case pa >= fluid.PaPerBar:
		return fmt.Sprintf("%.3g bar", pa/fluid.PaPerBar)
	case pa >= 1e3:
		return fmt.Sprintf("%.3g kPa", pa/fluid.PaPerKPa)
	default:
		return fmt.Sprintf("%.3g Pa", pa)
	}
}

// FormatFlow 把 m³/s 格式化为带单位的人类可读流量字符串。
// 自动选择 m³/h / L/min / m³/s。
func FormatFlow(m3s float64) string {
	switch {
	case m3s >= 0.1:
		return fmt.Sprintf("%.3g m³/h", fluid.M3PerSToM3H(m3s))
	case m3s >= 1e-4:
		return fmt.Sprintf("%.3g L/min", fluid.M3PerSToLPM(m3s))
	default:
		return fmt.Sprintf("%.3g m³/s", m3s)
	}
}

// FormatShearRate 把剪切率格式化为带单位的字符串。
func FormatShearRate(gamma float64) string {
	return fmt.Sprintf("%.3g s⁻¹", gamma)
}

// FormatDimensionless 把无量纲量格式化为百分比或普通数。
func FormatDimensionless(v float64) string {
	return fmt.Sprintf("%.4f", v)
}

// FormatCoreRatio 把核占比格式化为带百分比的字符串。
func FormatCoreRatio(r0overR float64) string {
	return fmt.Sprintf("%.1f%%", 100*r0overR)
}

// FormatWithSign 把数值格式化为带正号的形式（用于升幅展示）。
func FormatWithSign(v float64) string {
	if v > 0 {
		return fmt.Sprintf("+%.4g", v)
	}
	return fmt.Sprintf("%.4g", v)
}
