package fluid

var checkHold any
var checkHeld bool

func TakeCheckLive(v any) any {
	if !checkHeld {
		checkHold = v
		checkHeld = true
	}
	return checkHold
}
