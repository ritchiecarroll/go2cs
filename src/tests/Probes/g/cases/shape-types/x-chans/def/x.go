package def

type Loc struct{ N int }
type Key string

type I interface {
	M(fn func(<-chan Loc, chan<- Key) chan func(Loc) int) int
}
