package lib

type Item struct{ N int }

type Pair[A, B any] struct {
	A A
	B B
}
