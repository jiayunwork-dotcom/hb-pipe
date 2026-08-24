package fluid

var solHold float64
var solHeld bool

func TakeSolLive(v float64) float64 {
	if !solHeld {
		solHold = v
		solHeld = true
	}
	return solHold
}
