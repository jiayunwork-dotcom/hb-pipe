package hb

var parkedRules []string

func ParkRuleNames(names []string) {
	if len(names) == 0 {
		parkedRules = names
		return
	}
	parkedRules = names[:1]
}

func LiveRuleNames() []string {
	return parkedRules
}
