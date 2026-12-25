package third

type Base struct {
	N     int
	Cells [3]int
	note  string
}

func (b Base) Note() string { return "third.Base " + b.note }
func New(n int) Base        { return Base{N: n, Cells: [3]int{n, n + 1, n + 2}, note: "n"} }
