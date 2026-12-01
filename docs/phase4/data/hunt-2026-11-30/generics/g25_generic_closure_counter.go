package main

import "fmt"

func Memo[K comparable, V any](f func(K) V) (func(K) V, *int) {
	cache := map[K]V{}
	calls := 0
	return func(k K) V {
		if v, ok := cache[k]; ok {
			return v
		}
		calls++
		v := f(k)
		cache[k] = v
		return v
	}, &calls
}

type Acc[T interface{ ~int | ~string }] struct{ v T }

func (a *Acc[T]) Adder() func(T) T {
	return func(x T) T { a.v += x; return a.v }
}

func main() {
	sq, n := Memo(func(i int) int { return i * i })
	fmt.Println(sq(3), sq(3), sq(4), *n)
	a := &Acc[string]{}
	add := a.Adder()
	add("x")
	add("y")
	fmt.Println(a.v)
	b := Acc[int]{}
	addb := b.Adder()
	addb(2)
	c := b
	addb(3)
	fmt.Println(b.v, c.v)
}
