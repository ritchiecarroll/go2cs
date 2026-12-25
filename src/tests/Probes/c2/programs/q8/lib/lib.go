package lib

type Fp [4]uint64

type point struct{ x, y Fp }

type Pt struct {
	x, y [4]uint64
	N    int
}

func (p *Pt) Set(a uint64) { p.x[1] = a; p.y[3] = a + 1 }

func (p Pt) Sum() uint64 { return p.x[1] + p.y[3] }

type Big struct {
	Pt
	in point
}
