package def

type Loc struct{ N int }
type Key string
type Box[T any] struct{ V T }

type I interface {
	M(fn func(Box[Loc]) Box[map[Key]int]) int
}
