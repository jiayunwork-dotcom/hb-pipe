package fluid

// 压力单位换算常量。基准单位：帕斯卡（Pa）。
const (
	PaPerKPa  = 1e3        // 1 kPa = 1000 Pa
	PaPerMPa  = 1e6        // 1 MPa = 1e6 Pa
	PaPerBar  = 1e5        // 1 bar = 1e5 Pa
	PaPerPSI  = 6894.757293168 // 1 psi ≈ 6894.76 Pa（国际英寸磅制）
	PaPerAtm  = 101325.0   // 1 atm = 101325 Pa
)

// PaToKPa 帕斯卡转千帕。
func PaToKPa(pa float64) float64 { return pa / PaPerKPa }

// KPaToPa 千帕转帕斯卡。
func KPaToPa(kpa float64) float64 { return kpa * PaPerKPa }

// PaToMPa 帕斯卡转兆帕。
func PaToMPa(pa float64) float64 { return pa / PaPerMPa }

// MPaToPa 兆帕转帕斯卡。
func MPaToPa(mpa float64) float64 { return mpa * PaPerMPa }

// PaToBar 帕斯卡转 bar。
func PaToBar(pa float64) float64 { return pa / PaPerBar }

// BarToPa bar 转帕斯卡。
func BarToPa(bar float64) float64 { return bar * PaPerBar }

// PaToPSI 帕斯卡转 psi。
func PaToPSI(pa float64) float64 { return pa / PaPerPSI }

// PSIToPa psi 转帕斯卡。
func PSIToPa(psi float64) float64 { return psi * PaPerPSI }

// PaToAtm 帕斯卡转标准大气压。
func PaToAtm(pa float64) float64 { return pa / PaPerAtm }

// AtmToPa 标准大气压转帕斯卡。
func AtmToPa(atm float64) float64 { return atm * PaPerAtm }
