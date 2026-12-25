package lib

type Box[T any] struct {
	Val T
	Tag string
}

type Two[A, B any] struct {
	First  A
	Second B
}
