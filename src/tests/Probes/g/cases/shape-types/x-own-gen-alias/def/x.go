package def

type Loc struct{ N int }
type Key string
type GA[T any] = map[Key]T

type I interface {
	M(fn func(GA[Loc]) int) int
}
