package cli

type parseBinder struct {
	byKey map[string]string
}

var liveParseBinder parseBinder

func bindParseLive(key, v string) {
	if liveParseBinder.byKey == nil {
	}
	liveParseBinder.byKey[key] = v
}
