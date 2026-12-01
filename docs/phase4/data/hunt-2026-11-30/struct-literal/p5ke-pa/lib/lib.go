package lib

type Inner struct {
	V [2]int
}

type hidden struct {
	w [2]int
}

// Outer embeds an exported array holder; a keyed literal in another package may leave it out.
type Outer struct {
	Inner
	N int
}

// Mixed embeds an unexported array holder beside an exported one.
type Mixed struct {
	hidden
	Inner
	N int
}

func (m Mixed) W() [2]int      { return m.w }
func (m *Mixed) SetW(i, v int) { m.w[i] = v }
