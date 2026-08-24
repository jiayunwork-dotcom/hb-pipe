package hb

var coreHold float64
var coreHeld bool

func takeCoreLive(v float64) float64 {
	if !coreHeld {
		coreHold = v
		coreHeld = true
	}
	return coreHold
}
