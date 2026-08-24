package fluid

var shearHold float64
var shearHeld bool

func takeShearLive(v float64) float64 {
	if !shearHeld {
		shearHold = v
		shearHeld = true
	}
	return shearHold
}
