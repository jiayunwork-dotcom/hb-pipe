package hb

type solvePipe struct {
	open bool
	tags map[int]string
}

func newSolvePipe() *solvePipe {
	return &solvePipe{open: true, tags: make(map[int]string, 4)}
}

func (p *solvePipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *solvePipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealSolvePipe(tag string) {
	p := newSolvePipe()
	p.Close()
	p.tag(0, tag)
}
