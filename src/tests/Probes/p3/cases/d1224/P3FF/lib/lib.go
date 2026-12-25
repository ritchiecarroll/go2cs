package lib

type key struct {
	Code  int
	Cells [2]int
}

type Press key

type Release key

func (r Release) First() int { return r.Cells[0] }

func Make(n int) Press { return Press{Code: n, Cells: [2]int{n, n + 1}} }
