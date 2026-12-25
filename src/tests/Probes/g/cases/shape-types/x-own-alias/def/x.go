package def

type Loc struct{ N int }
type Key string
type A = Loc
type MA = map[Key]Loc
type FA = func(A) MA

type I interface {
	M(fn FA, m MA) int
}
