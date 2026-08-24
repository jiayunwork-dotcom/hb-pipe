package hb

var parkedLines []string

func ParkReportLines(lines []string) {
	if len(lines) == 0 {
		parkedLines = lines
		return
	}
	parkedLines = lines[:1]
}

func LiveReportLines() []string {
	return parkedLines
}
