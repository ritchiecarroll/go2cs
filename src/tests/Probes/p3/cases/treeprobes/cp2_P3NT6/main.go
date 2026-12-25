package main

import "fmt"

type PT[T any] interface {
	*T
	comparable
}

func newPlain[T any, P *T]() P {
	var t T
	return P(&t)
}

func newOf[T any, P PT[T]]() P {
	var t T
	return P(&t)
}

func fill[T any, P interface {
	*T
	any
}](n int) []P {
	out := make([]P, n)
	for i := range out {
		out[i] = P(new(T))
	}
	return out
}

func swap[T any, P interface {
	any
	*T
}](a, b P) {
	*a, *b = *b, *a
}

func firstSet[T comparable, P interface {
	*T
	comparable
}](ps ...P) P {
	var zero T
	for _, p := range ps {
		if p != nil && *p != zero {
			return p
		}
	}
	return nil
}

func main() {
	q := newPlain[int]()
	*q = 2
	p := newOf[int]()
	*p = 3
	fmt.Println(*q, *p)
	ps := fill[string](2)
	*ps[0] = "a"
	fmt.Println(len(ps), *ps[0], *ps[1] == "", ps[0] != ps[1])
	a, b := 1, 2
	swap(&a, &b)
	fmt.Println(a, b)
	z := 0
	fmt.Println(*firstSet(nil, &z, &b, &a), firstSet[int]() == nil, firstSet(&z) == nil)
}
