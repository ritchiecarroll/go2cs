package main

import (
	"cmp"
	"fmt"
	"math"
)

func maxOf[T cmp.Ordered](xs ...T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func lt[T cmp.Ordered](a, b T) bool { return a < b }
func ne[T comparable](a, b T) bool  { return a != b }

type Pair[K comparable, V any] struct {
	K K
	V V
}

type Wrapped[T any] struct {
	Pair[string, T]
	Extra T
}

func main() {
	nan := math.NaN()
	fmt.Println(maxOf(1.0, nan, 3.0), maxOf(nan, 1.0), maxOf("b", "a", "c"), maxOf[int8](-1, 5, 3))
	fmt.Println(lt(nan, 1.0), lt(1.0, nan), lt("a", "b"), lt(uint8(200), uint8(100)))
	fmt.Println(ne(nan, nan), ne(float32(nan), float32(nan)), ne(1, 1))
	w := Wrapped[[2]int]{Pair[string, [2]int]{"k", [2]int{1, 2}}, [2]int{3, 4}}
	fmt.Println(w.K, w.V, w.Extra)
	fmt.Printf("%+v %T\n", w, w.Pair)
	f := maxOf[float64]
	fmt.Println(f(2, 1))
}
