package far

type T struct{ V int }

func (t T) Twice() int { return t.V * 2 }

type Pair[A, B any] struct {
	A A
	B B
}
type I interface{ Twice() int }
