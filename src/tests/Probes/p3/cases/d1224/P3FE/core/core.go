package core

type Base struct {
	N     int
	Cells [3]int
}

func (b Base) Sum() int { return b.N + b.Cells[0] + b.Cells[1] + b.Cells[2] }
