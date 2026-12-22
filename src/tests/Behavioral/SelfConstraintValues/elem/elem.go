// Package elem imports neither package that constrains its types.
package elem

type Val struct{ N int }

func (a Val) Compare(b Val) int { return a.N - b.N }

func (a Val) Meet(b Val) Val {
	if b.N < a.N {
		return b
	}
	return a
}

type Num int

func (a Num) Compare(b Num) int { return int(a - b) }
