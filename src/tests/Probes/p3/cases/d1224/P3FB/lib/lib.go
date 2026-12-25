package lib

type Key struct {
	Code  int
	Cells [3]int
	Grid  [2][2]int
}

type Press Key

type Release Key

func (r Release) Mut() [3]int {
	r.Cells[0] = 99
	return r.Cells
}

func (r *Release) Set(v int) { r.Cells[1] = v }

type Long Release

func Mutate(r Release) int {
	r.Cells[2] = 77
	r.Grid[0][0] = 77
	return r.Cells[2]
}

func MutateLong(l Long) int {
	l.Cells[2] = 66
	return l.Cells[2]
}

type Other struct {
	Code  int
	Cells [3]int
	Grid  [2][2]int
}

type Event Other

func MutateEvent(e Event) int {
	e.Cells[2] = 55
	return e.Cells[2]
}

func Make(n int) Press {
	return Press{Code: n, Cells: [3]int{n, n, n}, Grid: [2][2]int{{n, n}, {n, n}}}
}
