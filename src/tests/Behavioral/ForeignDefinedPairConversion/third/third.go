package third

// Base has an array and an unexported field: a conversion copies the one and carries the other.
type Base struct {
	N     int
	Cells [3]int
	note  string
}

func New(n int) Base { return Base{N: n, Cells: [3]int{n, n + 1, n + 2}, note: "made"} }

func (b Base) Note() string { return b.note }
