package lib

type Item struct{ S string }

type Pair[A, B any] struct {
	A A
	B B
}
