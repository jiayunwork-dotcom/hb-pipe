package fluid

// 流量单位换算常量。基准单位：立方米每秒（m³/s）。
const (
	M3PerSecPerLPM = 1.0 / 60000.0          // 1 L/min = 1/60000 m³/s
	M3PerSecPerM3H = 1.0 / 3600.0           // 1 m³/h = 1/3600 m³/s
	M3PerSecPerM3D = 1.0 / 86400.0          // 1 m³/d = 1/86400 m³/s
	M3PerSecPerGPM = 0.00006309019640000003 // 1 US gpm ≈ 6.309e-5 m³/s
)

// M3PerSToLPM 立方米每秒转升每分钟。
func M3PerSToLPM(m3s float64) float64 { return m3s / M3PerSecPerLPM }

// LPMMToM3PerS 升每分钟转立方米每秒。
func LPMMToM3PerS(lpm float64) float64 { return lpm * M3PerSecPerLPM }

// M3PerSToM3H 立方米每秒转立方米每小时。
func M3PerSToM3H(m3s float64) float64 { return m3s / M3PerSecPerM3H }

// M3HToM3PerS 立方米每小时转立方米每秒。
func M3HToM3PerS(m3h float64) float64 { return m3h * M3PerSecPerM3H }

// M3PerSToM3D 立方米每秒转立方米每天。
func M3PerSToM3D(m3s float64) float64 { return m3s / M3PerSecPerM3D }

// M3DToM3PerS 立方米每天转立方米每秒。
func M3DToM3PerS(m3d float64) float64 { return m3d * M3PerSecPerM3D }

// M3PerSToGPM 立方米每秒转美制加仑每分钟。
func M3PerSToGPM(m3s float64) float64 { return m3s / M3PerSecPerGPM }

// GPMToM3PerS 美制加仑每分钟转立方米每秒。
func GPMToM3PerS(gpm float64) float64 { return gpm * M3PerSecPerGPM }

// M3PerSecToLitrePerHour 立方米每秒转升每小时（钻井现场常用）。
func M3PerSecToLitrePerHour(m3s float64) float64 { return m3s * 3600000.0 }

// LitrePerHourToM3PerSec 升每小时转立方米每秒。
func LitrePerHourToM3PerSec(lph float64) float64 { return lph / 3600000.0 }
