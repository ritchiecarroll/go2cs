package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func([2]Loc) [3][]Loc, m map[[2]int]Loc) int
}
