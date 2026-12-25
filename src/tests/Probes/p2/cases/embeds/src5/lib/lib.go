package lib

type Box[T any] struct {
	Val T
}
type DB[T any] Box[T]
